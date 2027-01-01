//go:build linux

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"
	"mpn/internal/distro"
	"mpn/internal/executor"
	"mpn/internal/installer"
	"mpn/internal/resourceprofile"
	"mpn/internal/security"
	"mpn/internal/store"
)

const (
	alpineWAFDir     = security.Dir + "/native"
	alpineWAFModule  = "ngx_http_modsecurity_module.so"
	alpineWAFHook    = "/etc/nginx/http.d/03-mpn-modsec.conf"
	alpineWAFMain    = "/etc/nginx/nginx.conf"
	alpineWAFPanel   = "/etc/nginx/http.d/01-mpn-panel-lab.conf"
	alpineWAFInclude = "include " + security.Dir + "/alpine-load.conf;"
	alpineWAFLoad    = security.Dir + "/alpine-load.conf"
	alpineWAFAudit   = "/var/log/mpn-modsec/audit.log"
	alpineCRSSum     = installer.AlpineWAFCRSSHA256
)

// Staging is root-only. No URL or local path can be chosen over the panel
// socket; the operator supplies a verified native artifact and its digest.
func copyWAFArtifact(source, dest, want string, max int64) error {
	sum, err := hex.DecodeString(want)
	if err != nil || len(sum) != sha256.Size || !filepath.IsAbs(source) {
		return errors.New("absolute artifact path and SHA-256 required")
	}
	fd, err := unix.Open(source, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_CLOEXEC|unix.O_NONBLOCK, 0)
	if err != nil {
		return err
	}
	in := os.NewFile(uintptr(fd), source)
	defer in.Close()
	st, err := in.Stat()
	if err != nil {
		return err
	}
	sys, ok := st.Sys().(*syscall.Stat_t)
	if !ok || sys.Uid != 0 || !st.Mode().IsRegular() || st.Mode().Perm()&0022 != 0 || st.Size() <= 0 || st.Size() > max {
		return errors.New("artifact must be a bounded, root-owned regular file, not writable by other users")
	}
	f, err := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(in, max+1))
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		return errors.Join(err, closeErr)
	}
	if n != st.Size() || !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), want) {
		return errors.New("artifact checksum mismatch")
	}
	return nil
}

func alpineWAFHost() error {
	raw, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return err
	}
	if !distro.ExperimentalAlpine(string(raw)) {
		return errors.New("native WAF requires Alpine 3.25")
	}
	v, err := exec.Command("nginx", "-v").CombinedOutput()
	if err != nil || installer.NginxVersionOf(string(v)) != installer.NginxVersion {
		return fmt.Errorf("native WAF requires nginx %s", installer.NginxVersion)
	}
	// apk info --exists accepts a versioned dependency and reports whether it is installed.
	if err := exec.Command("apk", "info", "-e", "nginx="+installer.NginxVersion+"-r0").Run(); err != nil {
		return errors.New("native WAF requires the pinned Alpine nginx APK revision")
	}
	return nil
}

func alpineWAFRules(dir, mode string, audit bool) string {
	engine := "DetectionOnly"
	if mode == security.ModeBlock {
		engine = "On"
	}
	s := installer.ModsecBaseline + "SecRuleEngine " + engine + "\n"
	if audit {
		s += "SecAuditEngine RelevantOnly\nSecAuditLogParts AHZ\nSecAuditLogType Serial\nSecAuditLog " + alpineWAFAudit + "\n"
	} else {
		s += "SecAuditEngine Off\n"
	}
	return s + "Include " + dir + "/crs/crs-setup.conf.example\nInclude " + dir + "/crs/rules/*.conf\n"
}

func alpineWAFReady() bool {
	dir, err := os.Lstat(alpineWAFDir)
	if err != nil || !dir.IsDir() || dir.Mode().Perm()&0022 != 0 {
		return false
	}
	if sys, ok := dir.Sys().(*syscall.Stat_t); !ok || sys.Uid != 0 {
		return false
	}
	for _, p := range []string{alpineWAFDir + "/" + alpineWAFModule, alpineWAFDir + "/module.sha256", alpineWAFDir + "/crs/crs-setup.conf.example"} {
		st, err := os.Lstat(p)
		if err != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0022 != 0 {
			return false
		}
		sys, ok := st.Sys().(*syscall.Stat_t)
		if !ok || sys.Uid != 0 {
			return false
		}
	}
	return true
}

func lockAlpineWAF() (*os.File, error) {
	fd, err := unix.Open("/run/mpn-alpine-waf.lock", unix.O_CREAT|unix.O_RDWR|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0600)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(fd), "waf lock")
	if err := unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB); err != nil {
		f.Close()
		return nil, fmt.Errorf("WAF operation already running: %w", err)
	}
	return f, nil
}

func stageAlpineWAF(module, digest, crs string) error {
	lock, err := lockAlpineWAF()
	if err != nil {
		return err
	}
	defer lock.Close()
	return stageAlpineWAFLocked(module, digest, crs)
}

// Caller holds the same exclusive WAF lock throughout download, staging and activation.
func stageAlpineWAFLocked(module, digest, crs string) error {
	if resourceprofile.Detect().Limited() {
		return errors.New("WAF unavailable on the minimum resource profile")
	}
	if err := alpineWAFHost(); err != nil {
		return err
	}
	if _, err := os.Lstat(alpineWAFDir); !os.IsNotExist(err) {
		return errors.New("native WAF already staged; do not replace an active module")
	}
	if err := os.MkdirAll(security.Dir, 0755); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(security.Dir, ".native-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := copyWAFArtifact(module, tmp+"/"+alpineWAFModule, digest, 64<<20); err != nil {
		return err
	}
	if err := copyWAFArtifact(crs, tmp+"/crs.tgz", alpineCRSSum, 32<<20); err != nil {
		return err
	}
	// The CRS archive is authenticated by the pinned upstream digest before
	// extraction. Neither input is accepted from a delegated account.
	if err := os.Mkdir(tmp+"/crs", 0755); err != nil {
		return err
	}
	p := installer.Plan{{Name: "Alpine native ModSecurity dependencies", Actions: []installer.Action{
		installer.Run("apk", "add", "--no-cache", "libxml2", "libcurl", "libstdc++", "pcre2", "logrotate"),
		installer.Run("tar", "-xzf", tmp+"/crs.tgz", "-C", tmp+"/crs", "--strip-components=1"),
		installer.Run("chown", "-R", "root:root", tmp+"/crs"),
		installer.Run("chmod", "-R", "go-w", tmp+"/crs"),
	}}}
	if err := runPlanQuiet(p); err != nil {
		return err
	}
	if err := alpineWAFHost(); err != nil {
		return err
	}
	if err := os.Mkdir(tmp+"/logs", 0755); err != nil {
		return err
	}
	if err := os.Remove(tmp + "/crs.tgz"); err != nil {
		return err
	}
	if err := os.WriteFile(tmp+"/module.sha256", []byte(strings.ToLower(digest)+"\n"), 0644); err != nil {
		return err
	}
	if err := os.WriteFile(tmp+"/check-rules.conf", []byte(alpineWAFRules(tmp, security.ModeDetect, false)), 0644); err != nil {
		return err
	}
	conf := "load_module " + tmp + "/" + alpineWAFModule + ";\nerror_log stderr;\npid " + tmp + "/test.pid;\nevents {}\nhttp { access_log off; server { listen 127.0.0.1:18090; modsecurity on; modsecurity_rules_file " + tmp + "/check-rules.conf; return 200; } }\n"
	if err := os.WriteFile(tmp+"/check.conf", []byte(conf), 0644); err != nil {
		return err
	}
	if b, err := exec.Command("nginx", "-t", "-c", tmp+"/check.conf", "-p", tmp+"/").CombinedOutput(); err != nil {
		return fmt.Errorf("native module or CRS failed nginx validation: %s: %w", b, err)
	}
	if err := os.Remove(tmp + "/check.conf"); err != nil {
		return err
	}
	if err := os.Remove(tmp + "/check-rules.conf"); err != nil {
		return err
	}
	if err := os.Chmod(tmp, 0755); err != nil {
		return err
	}
	return os.Rename(tmp, alpineWAFDir)
}

func alpineWAFConfig(mode string, nginx, panel string) (installer.Plan, error) {
	if err := security.ValidMode(mode); err != nil {
		return nil, err
	}
	if !strings.Contains(nginx, "include /etc/nginx/http.d/*.conf;") {
		return nil, errors.New("unexpected Alpine nginx http.d configuration")
	}
	if !strings.Contains(nginx, alpineWAFInclude) {
		nginx = alpineWAFInclude + "\n" + nginx
	}
	if !strings.Contains(panel, security.OffInclude) {
		anchor := "    server_name localhost;\n"
		if strings.Count(panel, anchor) != 1 {
			return nil, errors.New("cannot safely exempt the Alpine panel vhost")
		}
		panel = strings.Replace(panel, anchor, anchor+"    "+security.OffInclude+"\n", 1)
	}
	load, hook, main, off := "", "", "", ""
	if mode != security.ModeOff {
		load = "load_module " + alpineWAFDir + "/" + alpineWAFModule + ";\n"
		hook = security.HookContent
		main = alpineWAFRules(alpineWAFDir, mode, true)
		off = security.OffContent
	}
	return installer.Plan{{Name: "Alpine WAF configuration (rollback on failed validation)", Actions: []installer.Action{
		installer.WriteFile(alpineWAFLoad, load, 0644),
		installer.WriteFile(security.OffFile, off, 0644),
		installer.WriteFile(security.MainConf, main, 0644),
		installer.WriteFile(alpineWAFHook, hook, 0644),
		installer.WriteFile(alpineWAFPanel, panel, 0644),
		installer.WriteFile(alpineWAFMain, nginx, 0644),
		installer.Run("nginx", "-t"),
		installer.Run("rc-service", "nginx", "reload"),
	}}}, nil
}

func setAlpineWAF(st *store.Store, mode string) error {
	lock, err := lockAlpineWAF()
	if err != nil {
		return err
	}
	defer lock.Close()
	if mode != security.ModeOff && resourceprofile.Detect().Limited() {
		return errors.New("WAF unavailable on the minimum resource profile")
	}
	if err := alpineWAFHost(); err != nil {
		return err
	}
	if !alpineWAFReady() {
		if mode == security.ModeOff && !fileExists(alpineWAFHook) {
			return st.SetSetting(settingWAF, mode)
		}
		if mode != security.ModeOff {
			if _, err := os.Lstat(alpineWAFDir); !os.IsNotExist(err) {
				return errors.New("native WAF staging directory exists but is invalid")
			}
			tmp, err := os.MkdirTemp("", "mpn-alpine-waf-")
			if err != nil {
				return err
			}
			defer os.RemoveAll(tmp)
			plan, digest, err := installer.AlpineWAFDownloadPlan(runtime.GOARCH, tmp)
			if err != nil {
				return err
			}
			if err := runPlanQuiet(plan); err != nil {
				return err
			}
			if err := stageAlpineWAFLocked(tmp+"/module.so", digest, tmp+"/crs.tgz"); err != nil {
				return err
			}
		}
	}
	if mode != security.ModeOff {
		// Verify the staged module has not changed since ABI validation.
		digest, err := os.ReadFile(alpineWAFDir + "/module.sha256")
		if err != nil {
			return err
		}
		f, err := os.Open(alpineWAFDir + "/" + alpineWAFModule)
		if err != nil {
			return err
		}
		h := sha256.New()
		n, err := io.Copy(h, io.LimitReader(f, (64<<20)+1))
		f.Close()
		if err != nil || n > 64<<20 || hex.EncodeToString(h.Sum(nil)) != strings.TrimSpace(string(digest)) {
			return errors.New("staged ModSecurity checksum mismatch")
		}
		if err := runPlanQuiet(installer.Plan{{Name: "WAF audit log", Actions: []installer.Action{
			installer.Run("install", "-d", "-m", "0755", "-o", "root", "-g", "root", "/var/log/mpn-modsec"),
			installer.Run("sh", "-ec", "test ! -L "+alpineWAFAudit+"; [ -f "+alpineWAFAudit+" ] || install -m 0640 -o nginx -g nginx /dev/null "+alpineWAFAudit),
			installer.WriteFile(security.LogrotateFile, strings.ReplaceAll(security.LogrotateText, security.AuditLog, alpineWAFAudit), 0644),
			installer.Run("logrotate", "-d", security.LogrotateFile),
		}}}); err != nil {
			return err
		}
	}
	nginx, err := os.ReadFile(alpineWAFMain)
	if err != nil {
		return err
	}
	panel, err := os.ReadFile(alpineWAFPanel)
	if err != nil {
		return err
	}
	plan, err := alpineWAFConfig(mode, string(nginx), string(panel))
	if err != nil {
		return err
	}
	runner := &executor.OS{Out: os.Stdout}
	err = executor.Apply(plan, runner, os.Stdout)
	if err == nil {
		if err = st.SetSetting(settingWAF, mode); err == nil {
			return nil
		}
		err = errors.Join(err, runner.Rollback())
	}
	if err != nil {
		// File rollback is handled by the executor. Recheck and reload the
		// former valid configuration in case OpenRC failed after signalling.
		if b, e := exec.Command("nginx", "-t").CombinedOutput(); e != nil {
			return errors.Join(err, fmt.Errorf("rollback validation: %s: %w", b, e))
		}
		if b, e := exec.Command("rc-service", "nginx", "reload").CombinedOutput(); e != nil {
			return errors.Join(err, fmt.Errorf("rollback reload: %s: %w", b, e))
		}
		return err
	}
	return nil
}
