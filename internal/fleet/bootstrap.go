package fleet

import (
	"bytes"
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"io"
	"net"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"
)

// Adding a machine by its address and a root (or sudo) password: the hub logs in over SSH once, checks the machine, installs mpn
// when it is not there (the machine downloads and checks the signed release itself), and runs mpn fleet join with the join code on
// standard input. The SSH session is then closed; the password lives only in memory while it is open and is never written anywhere.

// Target is where and how to log in.
type Target struct {
	Host     string // address or name
	Port     int    // 22 when 0
	User     string
	Password string // or Key
	Key      []byte // a private key in OpenSSH or PEM form
	// HostKey is the SHA-256 fingerprint (as ssh-keygen prints it) the owner confirmed. The password is sent only to a server with
	// this host key.
	HostKey string
}

var userRe = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,31}$`)

func (t Target) addr() (string, error) {
	port := t.Port
	if port == 0 {
		port = 22
	}
	if port < 1 || port > 65535 {
		return "", errors.New("the SSH port is out of range")
	}
	h := strings.TrimSpace(t.Host)
	if h == "" || len(h) > 253 || strings.ContainsAny(h, " /\\@") {
		return "", errors.New("the address of the server is not valid")
	}
	if ip := net.ParseIP(strings.Trim(h, "[]")); ip == nil && !hostRe.MatchString(h) {
		return "", errors.New("the address of the server is not valid")
	}
	return net.JoinHostPort(strings.Trim(h, "[]"), strconv.Itoa(port)), nil
}

var hostRe = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9.-]{0,251}[A-Za-z0-9])?$`)

// hostKeyAlgorithms asks the server for its Ed25519 key first. Without an order, Go takes ECDSA when the server has both, and the
// owner, told to compare with ssh_host_ed25519_key.pub, would see another fingerprint.
var hostKeyAlgorithms = []string{ssh.KeyAlgoED25519, ssh.KeyAlgoECDSA256, ssh.KeyAlgoECDSA384, ssh.KeyAlgoECDSA521, ssh.KeyAlgoRSASHA512, ssh.KeyAlgoRSASHA256}

// ScanHostKey connects and returns the fingerprint of the server's host key, without logging in. The owner compares it with the
// server's own (ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub) before anything is sent.
func ScanHostKey(ctx context.Context, t Target) (string, error) {
	addr, err := t.addr()
	if err != nil {
		return "", err
	}
	var seen string
	cfg := &ssh.ClientConfig{
		User: "mpn-hostkey-scan",
		Auth: []ssh.AuthMethod{},
		HostKeyCallback: func(_ string, _ net.Addr, k ssh.PublicKey) error {
			seen = ssh.FingerprintSHA256(k)
			return errors.New("scan only")
		},
		// The same order as Login, so the key scanned is the key the login checks; Ed25519 first, which is the file the owner is told
		// to compare with.
		HostKeyAlgorithms: hostKeyAlgorithms,
		Timeout:           10 * time.Second,
	}
	c, err := dial(ctx, addr, cfg)
	if c != nil {
		c.Close()
	}
	if seen == "" {
		return "", fmt.Errorf("no host key from %s: %w", addr, err)
	}
	return seen, nil
}

func dial(ctx context.Context, addr string, cfg *ssh.ClientConfig) (*ssh.Client, error) {
	d := net.Dialer{Timeout: cfg.Timeout}
	nc, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, err
	}
	conn, chans, reqs, err := ssh.NewClientConn(nc, addr, cfg)
	if err != nil {
		nc.Close()
		return nil, err
	}
	return ssh.NewClient(conn, chans, reqs), nil
}

// Login opens the session, accepting only the confirmed host key.
func Login(ctx context.Context, t Target) (*ssh.Client, error) {
	addr, err := t.addr()
	if err != nil {
		return nil, err
	}
	if !userRe.MatchString(t.User) {
		return nil, errors.New("the user name is not valid")
	}
	if t.HostKey == "" {
		return nil, errors.New("the host key of the server must be confirmed first")
	}
	var auth []ssh.AuthMethod
	switch {
	case len(t.Key) > 0:
		signer, err := ssh.ParsePrivateKey(t.Key)
		if err != nil {
			return nil, fmt.Errorf("the SSH key: %w", err)
		}
		auth = append(auth, ssh.PublicKeys(signer))
	case t.Password != "":
		auth = append(auth, ssh.Password(t.Password), ssh.KeyboardInteractive(func(_, _ string, qs []string, _ []bool) ([]string, error) {
			ans := make([]string, len(qs))
			for i := range qs {
				ans[i] = t.Password
			}
			return ans, nil
		}))
	default:
		return nil, errors.New("a password or an SSH key is needed")
	}
	cfg := &ssh.ClientConfig{
		User: t.User,
		Auth: auth,
		HostKeyCallback: func(_ string, _ net.Addr, k ssh.PublicKey) error {
			if subtle.ConstantTimeCompare([]byte(ssh.FingerprintSHA256(k)), []byte(t.HostKey)) != 1 {
				return errors.New("the server shows another host key than the one confirmed; nothing was sent")
			}
			return nil
		},
		HostKeyAlgorithms: hostKeyAlgorithms,
		Timeout:           15 * time.Second,
	}
	return dial(ctx, addr, cfg)
}

// Facts are what the preflight finds on the server.
type Facts struct {
	Root       bool   // logged in as root
	Sudo       bool   // the user can sudo
	SudoNoPass bool   // ...without a password
	OSID       string // ID of os-release
	OSVersion  string
	Arch       string
	MemKiB     int
	DiskKiB    int // free on /
	Systemd    bool
	Installed  string // version of mpn, "" when absent
	Joined     bool   // the machine is in a fleet already
}

// preflightScript prints one line per fact. It changes nothing. It runs with sh, not bash, as on a fresh image.
const preflightScript = `set +e
echo "uid=$(id -u)"
. /etc/os-release 2>/dev/null; echo "os=${ID:-}"; echo "ver=${VERSION_ID:-}"
echo "arch=$(uname -m)"
echo "mem=$(awk '/^MemTotal:/ {print $2}' /proc/meminfo)"
echo "disk=$(df -Pk / | awk 'NR==2 {print $4}')"
command -v systemctl >/dev/null 2>&1 && echo "systemd=1"
[ -x /usr/local/bin/mpn ] && echo "mpn=$(/usr/local/bin/mpn version 2>/dev/null)"
[ -e /etc/mpn/fleet-trust.json ] && echo "joined=1"
`

// Runner runs commands on the server: root directly, or sudo with the password on standard input.
type Runner struct {
	Client   *ssh.Client
	Password string
	Root     bool
	NoPass   bool // sudo needs no password
}

// Run runs a shell script with input on its standard input. With sudo the password is the first line of the input, read by sudo -S,
// so it is never on a command line.
func (r Runner) Run(ctx context.Context, script string, input []byte) (string, error) {
	s, err := r.Client.NewSession()
	if err != nil {
		return "", err
	}
	defer s.Close()
	var out bytes.Buffer
	s.Stdout, s.Stderr = &capped{w: &out, max: 1 << 20}, &capped{w: &out, max: 1 << 20}
	cmd := "sh -c " + shellQuote(script)
	stdin := input
	switch {
	case r.Root:
	case r.NoPass:
		cmd = "sudo -n " + cmd
	default:
		cmd = "sudo -S -p '' -k " + cmd
		stdin = append([]byte(r.Password+"\n"), input...)
	}
	s.Stdin = bytes.NewReader(stdin)
	done := make(chan error, 1)
	go func() { done <- s.Run(cmd) }()
	select {
	case err := <-done:
		return out.String(), err
	case <-ctx.Done():
		_ = s.Signal(ssh.SIGTERM)
		return out.String(), ctx.Err()
	}
}

// Preflight reads the facts of the server.
func Preflight(ctx context.Context, c *ssh.Client, password string) (Facts, error) {
	plain := Runner{Client: c, Root: true} // the script needs no privilege; run it as the user
	out, err := plain.Run(ctx, preflightScript, nil)
	if err != nil && out == "" {
		return Facts{}, err
	}
	f := parseFacts(out)
	if !f.Root {
		// sudo without a password first: then the password must not be sent, or it would reach the command's standard input.
		if _, err := plain.Run(ctx, "sudo -n true", nil); err == nil {
			f.Sudo, f.SudoNoPass = true, true
		} else if password != "" {
			if _, err := (Runner{Client: c, Password: password}).Run(ctx, "true", nil); err == nil {
				f.Sudo = true
			}
		}
	}
	return f, nil
}

func parseFacts(out string) Facts {
	var f Facts
	for _, l := range strings.Split(out, "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(l), "=")
		if !ok {
			continue
		}
		switch k {
		case "uid":
			f.Root = v == "0"
		case "os":
			f.OSID = v
		case "ver":
			f.OSVersion = v
		case "arch":
			f.Arch = v
		case "mem":
			f.MemKiB, _ = strconv.Atoi(v)
		case "disk":
			f.DiskKiB, _ = strconv.Atoi(v)
		case "systemd":
			f.Systemd = true
		case "mpn":
			f.Installed = v
		case "joined":
			f.Joined = true
		}
	}
	return f
}

// Check says what keeps the server from joining.
func (f Facts) Check() error {
	var probs []string
	if !f.Root && !f.Sudo {
		probs = append(probs, "the user is not root and cannot sudo with this password")
	}
	if !supportedOS(f.OSID, f.OSVersion) {
		probs = append(probs, fmt.Sprintf("the system %s %s is not supported", f.OSID, f.OSVersion))
	}
	if f.Arch != "x86_64" && f.Arch != "aarch64" && f.Arch != "amd64" && f.Arch != "arm64" {
		probs = append(probs, "the CPU "+f.Arch+" is not supported")
	}
	if !f.Systemd {
		probs = append(probs, "systemd is required")
	}
	if f.DiskKiB > 0 && f.DiskKiB < 1<<20 {
		probs = append(probs, "less than 1 GB is free on /")
	}
	if f.Joined {
		probs = append(probs, "the server is in a fleet already; run mpn fleet leave on it first")
	}
	if len(probs) > 0 {
		return errors.New(strings.Join(probs, "; "))
	}
	return nil
}

func supportedOS(id, ver string) bool {
	major, _, _ := strings.Cut(ver, ".")
	switch id {
	case "ubuntu":
		return ver == "22.04" || ver == "24.04" || ver == "26.04"
	case "debian":
		return ver == "12" || ver == "13"
	case "almalinux", "rocky", "centos":
		return major == "9" || major == "10"
	}
	return false
}

// Release is a release the hub checked: SHA256SUMS signed with the release key built into the hub (update.ReleaseKey), and the line
// of the program for the server's CPU.
type Release struct {
	Version string
	Asset   string // mpn_linux_amd64 or mpn_linux_arm64
	SHA256  string
}

var (
	versionRe = regexp.MustCompile(`^\d{1,4}\.\d{1,4}\.\d{1,4}$`)
	sumRe     = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// AssetFor is the program of a CPU as uname -m prints it.
func AssetFor(arch string) (string, error) {
	switch arch {
	case "x86_64", "amd64":
		return "mpn_linux_amd64", nil
	case "aarch64", "arm64":
		return "mpn_linux_arm64", nil
	}
	return "", fmt.Errorf("no program for the CPU %s", arch)
}

// InstallScript installs the agent on a server that has no Mini Panel: the server downloads the program of the release itself and
// installs it only when its SHA-256 is the one the hub read from the signed SHA256SUMS; then it installs what websites need
// (nginx and the renewal timer) without the web panel. The hub never sends a program of its own.
func InstallScript(r Release) (string, error) {
	if !versionRe.MatchString(r.Version) || !sumRe.MatchString(r.SHA256) || (r.Asset != "mpn_linux_amd64" && r.Asset != "mpn_linux_arm64") {
		return "", errors.New("the release is not valid")
	}
	return `set -eu
command -v curl >/dev/null 2>&1 || { if command -v apt-get >/dev/null 2>&1; then DEBIAN_FRONTEND=noninteractive apt-get update -qq && DEBIAN_FRONTEND=noninteractive apt-get install -y -qq curl ca-certificates; else dnf -y -q install curl ca-certificates; fi; }
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
curl -fsSL --proto '=https' --retry 3 -o "$t/mpn" https://github.com/marixdev/mini-panel/releases/download/v` + r.Version + `/` + r.Asset + `
[ "$(sha256sum "$t/mpn" | cut -d' ' -f1)" = ` + r.SHA256 + ` ] || { echo 'the downloaded program does not match the signed release; nothing was installed' >&2; exit 1; }
chmod 0755 "$t/mpn"
[ "$("$t/mpn" version)" = ` + r.Version + ` ] || { echo 'the program is not the version that was signed; nothing was installed' >&2; exit 1; }
"$t/mpn" plan -engine none -apply
`, nil
}

// JoinScript runs mpn fleet join with the join code on standard input.
const JoinScript = `/usr/local/bin/mpn fleet join`

// Joined is what mpn fleet join prints last: the fingerprint of the approval key it pinned.
var joinedRe = regexp.MustCompile(`(?m)^joined: node=([A-Za-z0-9-]{8,64}) key=([0-9a-f]{16})$`)

// ParseJoined reads the last line of mpn fleet join.
func ParseJoined(out string) (node, key string, err error) {
	m := joinedRe.FindAllStringSubmatch(out, -1)
	if len(m) == 0 {
		return "", "", errors.New("mpn fleet join did not finish")
	}
	last := m[len(m)-1]
	return last[1], last[2], nil
}

// LoginLimiter keeps the hub from guessing passwords and from getting its own address banned by fail2ban on the server: two failed
// logins per address in ten minutes.
type LoginLimiter struct {
	mu   sync.Mutex
	fail map[string][]time.Time
	Now  func() time.Time
}

const (
	loginTries  = 2
	loginWindow = 10 * time.Minute
)

func (l *LoginLimiter) now() time.Time {
	if l.Now != nil {
		return l.Now()
	}
	return time.Now()
}

// Allow says whether another login to host may be tried.
func (l *LoginLimiter) Allow(host string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	cut := l.now().Add(-loginWindow)
	var keep []time.Time
	for _, t := range l.fail[host] {
		if t.After(cut) {
			keep = append(keep, t)
		}
	}
	if l.fail == nil {
		l.fail = map[string][]time.Time{}
	}
	l.fail[host] = keep
	return len(keep) < loginTries
}

// Failed records a failed login.
func (l *LoginLimiter) Failed(host string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.fail == nil {
		l.fail = map[string][]time.Time{}
	}
	l.fail[host] = append(l.fail[host], l.now())
}

func shellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

type capped struct {
	w   io.Writer
	max int
	n   int
}

func (c *capped) Write(p []byte) (int, error) {
	if room := c.max - c.n; room > 0 {
		k := min(room, len(p))
		c.w.Write(p[:k])
		c.n += k
	}
	return len(p), nil
}
