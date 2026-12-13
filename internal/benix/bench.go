// Package benix runs the Benix CLI locally and publishes explicitly selected reports.
package benix

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

const Version = "2.0.1"
const BenchmarkVersion = "2.0.3-preview"
const MaxReport = 48 << 10

var reportID = regexp.MustCompile(`^[a-f0-9]{32}$`)

type Metric struct {
	Group, Name, Unit, Method, Error string
	Value                            float64
}

type NetworkPoint struct {
	Server, Location, Method, Error string
	Download                        *float64 `json:"download_bps"`
	Upload                          *float64 `json:"upload_bps"`
	Latency                         *float64 `json:"latency_ms"`
}

type Report struct {
	Schema  int
	Version string
	System  struct {
		OS, Arch string
	}
	Metrics []Metric
	Network []NetworkPoint
}

func Parse(raw []byte) (Report, error) {
	var report Report
	if len(raw) > MaxReport || json.Unmarshal(raw, &report) != nil ||
		report.Schema != 2 || (len(report.Metrics) == 0 && len(report.Network) == 0) || len(report.Metrics) > 96 || len(report.Network) > 20 {
		return Report{}, errors.New("invalid Benix report")
	}
	return report, nil
}

// Run downloads a pinned release, then runs it in an ephemeral unprivileged
// service. Network measurements go to the benchmark endpoints. The report stays local.
func Run(ctx context.Context, progress func(string)) ([]byte, error) {
	if runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64" {
		return nil, errors.New("Benix requires Linux amd64 or arm64")
	}
	// Stage the CLI outside private /tmp and mounts such as /run that may be noexec.
	// The dynamic user
	// can traverse this directory and run the CLI, but cannot write into it.
	dir, err := os.MkdirTemp("/usr/local/lib", "mpn-benix-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	asset := "benix-linux-" + runtime.GOARCH
	bin := filepath.Join(dir, "benix")
	progress("Benix " + BenchmarkVersion + " · downloading and verifying CLI")
	if err := download(ctx, asset, bin); err != nil {
		return nil, err
	}
	if err := os.Chmod(dir, 0o755); err != nil {
		return nil, err
	}
	type phase struct {
		name  string
		flags []string
	}
	phases := []phase{
		{"CPU", []string{"--only", "cpu"}},
		{"Memory", []string{"--only", "memory"}},
		{"Disk · direct I/O (fio)", []string{"--only", "disk", "--fio"}},
		{"Network · HTTP", []string{"--only", "network", "--network-auto"}},
	}
	if _, err := exec.LookPath("iperf3"); err == nil {
		phases = append(phases, phase{"Network · TCP (iperf3)", []string{"--only", "network", "--iperf3", "speedtest.sin1.sg.leaseweb.net:5201"}})
	}
	var merged map[string]json.RawMessage
	metrics := make([]json.RawMessage, 0)
	var network []json.RawMessage
	for idx, phase := range phases {
		progress("▶ " + phase.name)
		out, err := runPhase(ctx, bin, fmt.Sprintf("%s-%d", filepath.Base(dir), idx), phase.flags)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", phase.name, err)
		}
		report, err := Parse(out)
		if err != nil {
			return nil, err
		}
		if report.Version != BenchmarkVersion {
			return nil, fmt.Errorf("expected Benix %s, got %s", BenchmarkVersion, report.Version)
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(out, &fields); err != nil {
			return nil, err
		}
		if merged == nil {
			merged = fields
		}
		var values []json.RawMessage
		if err := json.Unmarshal(fields["metrics"], &values); err != nil {
			return nil, err
		}
		metrics = append(metrics, values...)
		if raw := fields["network"]; len(raw) != 0 {
			var points []json.RawMessage
			if err := json.Unmarshal(raw, &points); err != nil {
				return nil, err
			}
			network = append(network, points...)
		}
		for _, m := range report.Metrics {
			if m.Error != "" {
				progress(fmt.Sprintf("  %s: %s", m.Name, m.Error))
				continue
			}
			if m.Unit == "B/s" {
				m.Value, m.Unit = m.Value/1e6, "MB/s"
			}
			progress(fmt.Sprintf("  %s: %.2f %s", m.Name, m.Value, m.Unit))
		}
		for _, point := range report.Network {
			progress(fmt.Sprintf("  %s %s · ↓ %s · ↑ %s %s", point.Server, point.Location, networkRate(point.Download), networkRate(point.Upload), point.Error))
		}
	}
	merged["metrics"], _ = json.Marshal(metrics)
	if len(network) > 0 {
		merged["network"], _ = json.Marshal(network)
	}
	out, err := json.Marshal(merged)
	if err != nil {
		return nil, err
	}
	if _, err := Parse(out); err != nil {
		return nil, err
	}
	progress("✓ Benix " + BenchmarkVersion)
	return out, nil
}

func networkRate(rate *float64) string {
	if rate == nil {
		return "—"
	}
	return fmt.Sprintf("%.2f Mbps", *rate*8/1e6)
}

func runPhase(ctx context.Context, bin, state string, flags []string) ([]byte, error) {
	unit := state + ".service"
	defer os.RemoveAll(filepath.Join("/var/lib", state))
	defer os.RemoveAll(filepath.Join("/var/lib/private", state))
	args := []string{"--quiet", "--pipe", "--wait", "--collect", "--unit=" + unit,
		"--property=DynamicUser=yes", "--property=PrivateTmp=yes",
		"--property=NoNewPrivileges=yes", "--property=ProtectSystem=strict", "--property=ProtectHome=yes",
		"--property=StateDirectory=" + state, "--property=StateDirectoryMode=0700",
		"--property=RuntimeMaxSec=420", bin, "--json", "--quiet", "--disk-dir=" + filepath.Join("/var/lib", state)}
	args = append(args, flags...)
	cmd := exec.CommandContext(ctx, "systemd-run", args...)
	out, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			stopCtx, stop := context.WithTimeout(context.Background(), 5*time.Second)
			_ = exec.CommandContext(stopCtx, "systemctl", "stop", unit).Run()
			stop()
		}
		var exit *exec.ExitError
		if errors.As(err, &exit) && len(exit.Stderr) > 0 {
			return nil, fmt.Errorf("Benix benchmark: %w: %.1024s", err, exit.Stderr)
		}
		return nil, fmt.Errorf("Benix benchmark: %w", err)
	}
	return out, nil
}

func download(ctx context.Context, asset, path string) error {
	const base = "https://preview.benix.app/downloads/"
	const amd64 = "25f850495e5e2393f333a5ea55492818618787c7dc36631e72181cdaccc7d896"
	const arm64 = "78b86172a2c339b95fe9f47ffc8c830e506f5d52441274877febcdf2a24fe948"
	expected, err := checksum([]byte(amd64+"  benix-linux-amd64\n"+arm64+"  benix-linux-arm64\n"), asset)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 45 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	res, err := get(ctx, client, base+asset)
	if err != nil {
		return err
	}
	defer res.Close()
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	hash := sha256.New()
	const maxAsset = 64 << 20
	size, copyErr := io.Copy(io.MultiWriter(f, hash), io.LimitReader(res, maxAsset+1))
	if err := errors.Join(copyErr, f.Close()); err != nil {
		return err
	}
	if size > maxAsset || !bytes.Equal(hash.Sum(nil), expected) {
		return errors.New("Benix CLI checksum mismatch")
	}
	return os.Chmod(path, 0o755)
}

func get(ctx context.Context, client *http.Client, url string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		return nil, fmt.Errorf("download Benix release: HTTP %d", res.StatusCode)
	}
	return res.Body, nil
}

func checksum(manifest []byte, asset string) ([]byte, error) {
	var sum []byte
	scan := bufio.NewScanner(bytes.NewReader(manifest))
	for scan.Scan() {
		fields := strings.Fields(scan.Text())
		if len(fields) != 2 || fields[1] != asset {
			continue
		}
		value, err := hex.DecodeString(fields[0])
		if sum != nil || err != nil || len(value) != sha256.Size {
			return nil, errors.New("invalid Benix release checksum")
		}
		sum = value
	}
	if sum == nil || scan.Err() != nil {
		return nil, errors.New("missing Benix release checksum")
	}
	return sum, nil
}

func Publish(ctx context.Context, port int, raw []byte) (string, error) {
	if _, err := Parse(raw); err != nil {
		return "", err
	}
	payload, err := json.Marshal(struct {
		Report json.RawMessage `json:"report"`
	}{raw})
	if err != nil {
		return "", err
	}
	url := fmt.Sprintf("http://127.0.0.1:%d/api/v2/reports", port)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{
		Timeout: 10 * time.Second, Transport: &http.Transport{},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	defer client.CloseIdleConnections()
	res, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("Benix rejected the report: HTTP %d", res.StatusCode)
	}
	var result struct{ ID string }
	if json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&result) != nil || !reportID.MatchString(result.ID) {
		return "", errors.New("Benix returned an invalid report ID")
	}
	return result.ID, nil
}
