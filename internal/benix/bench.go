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
const MaxReport = 48 << 10

var reportID = regexp.MustCompile(`^[a-f0-9]{32}$`)

type Metric struct {
	Group, Name, Unit, Error string
	Value                    float64
}

type Report struct {
	Schema  int
	Version string
	System  struct {
		OS, Arch string
	}
	Metrics []Metric
}

func Parse(raw []byte) (Report, error) {
	var report Report
	if len(raw) > MaxReport || json.Unmarshal(raw, &report) != nil ||
		report.Schema != 2 || len(report.Metrics) == 0 || len(report.Metrics) > 96 {
		return Report{}, errors.New("invalid Benix report")
	}
	return report, nil
}

// Run downloads a pinned release, then runs it in an ephemeral unprivileged
// service with network access disabled. No site or public API is needed.
func Run(ctx context.Context) ([]byte, error) {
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
	if err := download(ctx, asset, bin); err != nil {
		return nil, err
	}
	if err := os.Chmod(dir, 0o755); err != nil {
		return nil, err
	}
	// Measure the filesystem backing /var/lib, even on hosts where /tmp is RAM.
	state := filepath.Base(dir)
	unit := state + ".service"
	defer os.RemoveAll(filepath.Join("/var/lib", state))
	defer os.RemoveAll(filepath.Join("/var/lib/private", state))
	cmd := exec.CommandContext(ctx, "systemd-run", "--quiet", "--pipe", "--wait", "--collect", "--unit="+unit,
		"--property=DynamicUser=yes", "--property=PrivateNetwork=yes", "--property=PrivateTmp=yes",
		"--property=NoNewPrivileges=yes", "--property=ProtectSystem=strict", "--property=ProtectHome=yes",
		"--property=StateDirectory="+state, "--property=StateDirectoryMode=0700",
		"--property=RuntimeMaxSec=45", bin, "--json", "--quiet", "--disk-dir="+filepath.Join("/var/lib", state))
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
	if _, err := Parse(out); err != nil {
		return nil, err
	}
	return out, nil
}

func download(ctx context.Context, asset, path string) error {
	const base = "https://github.com/marixdev/benix/releases/download/v" + Version + "/"
	client := &http.Client{Timeout: 45 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || len(via) >= 5 {
			return errors.New("invalid Benix release redirect")
		}
		return nil
	}}
	manifest, err := get(ctx, client, base+"SHA256SUMS")
	if err != nil {
		return err
	}
	sums, readErr := io.ReadAll(io.LimitReader(manifest, 64<<10))
	manifest.Close()
	if readErr != nil {
		return readErr
	}
	want, err := checksum(sums, asset)
	if err != nil {
		return err
	}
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
	if size > maxAsset || !bytes.Equal(hash.Sum(nil), want) {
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
