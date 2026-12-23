package localdns

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"

	"mpn/internal/update"
)

var sshUser = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,31}$`)

// AgentTarget is a single VPS selected by an authenticated panel administrator.
type AgentTarget struct {
	Address, User string
}

func (t AgentTarget) Valid() bool {
	return validAddress(t.Address) && sshUser.MatchString(t.User)
}

func (t AgentTarget) connect(ctx context.Context, config *ssh.ClientConfig) (*ssh.Client, net.Conn, error) {
	if !t.Valid() {
		return nil, nil, errors.New("invalid SSH target")
	}
	addr := net.JoinHostPort(t.Address, "22")
	conn, err := (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, nil, err
	}
	if err := conn.SetDeadline(time.Now().Add(15 * time.Second)); err != nil {
		conn.Close()
		return nil, nil, err
	}
	sshConn, channels, requests, err := ssh.NewClientConn(conn, addr, config)
	if err != nil {
		conn.Close()
		return nil, nil, err
	}
	if err := conn.SetDeadline(time.Time{}); err != nil {
		sshConn.Close()
		return nil, nil, err
	}
	return ssh.NewClient(sshConn, channels, requests), conn, nil
}

// Fingerprint obtains the presented host key without sending any credentials.
func (t AgentTarget) Fingerprint(ctx context.Context) (string, error) {
	var fingerprint string
	_, _, err := t.connect(ctx, &ssh.ClientConfig{
		User: t.User,
		HostKeyCallback: func(_ string, _ net.Addr, key ssh.PublicKey) error {
			fingerprint = ssh.FingerprintSHA256(key)
			return errors.New("host key probe completed")
		},
	})
	if fingerprint == "" {
		return "", err
	}
	return fingerprint, nil
}

func (t AgentTarget) Open(ctx context.Context, fingerprint, password string) (*ssh.Client, string, error) {
	if fingerprint == "" || password == "" {
		return nil, "", errors.New("missing SSH credentials or host fingerprint")
	}
	client, conn, err := t.connect(ctx, &ssh.ClientConfig{
		User: t.User, Auth: []ssh.AuthMethod{ssh.Password(password)},
		HostKeyCallback: func(_ string, _ net.Addr, key ssh.PublicKey) error {
			if ssh.FingerprintSHA256(key) != fingerprint {
				return errors.New("SSH host key changed")
			}
			return nil
		},
	})
	if err != nil {
		return nil, "", err
	}
	go func() {
		<-ctx.Done()
		client.Close()
	}()
	local := conn.LocalAddr().(*net.TCPAddr).IP.String()
	return client, local, nil
}

func agentCommand(client *ssh.Client, command string, stdin io.Reader, out io.Writer) error {
	session, err := client.NewSession()
	if err != nil {
		return err
	}
	defer session.Close()
	session.Stdin = stdin
	session.Stdout = out
	session.Stderr = io.Discard
	return session.Run(command)
}

func AgentArchitecture(client *ssh.Client) (string, error) {
	session, err := client.NewSession()
	if err != nil {
		return "", err
	}
	defer session.Close()
	out, err := session.StdoutPipe()
	if err != nil {
		return "", err
	}
	session.Stderr = io.Discard
	if err := session.Start(`test "$(id -u)" = 0 && test "$(uname -s)" = Linux && uname -m`); err != nil {
		return "", err
	}
	data, err := io.ReadAll(io.LimitReader(out, 65))
	if err != nil || len(data) > 64 {
		return "", errors.New("invalid architecture response")
	}
	if err := session.Wait(); err != nil {
		return "", err
	}
	switch strings.TrimSpace(string(data)) {
	case "x86_64":
		return "amd64", nil
	case "aarch64", "arm64":
		return "arm64", nil
	}
	return "", errors.New("unsupported system architecture")
}

func SignedAgent(ctx context.Context, arch string) ([]byte, error) {
	if arch != "amd64" && arch != "arm64" {
		return nil, errors.New("unsupported system architecture")
	}
	httpClient := &http.Client{Timeout: 30 * time.Second}
	version, err := update.LatestTag(ctx, httpClient)
	if err != nil {
		return nil, err
	}
	base := fmt.Sprintf("https://github.com/%s/releases/download/v%s/", update.Repo, version)
	sums, err := update.Fetch(ctx, httpClient, base+"SHA256SUMS", 128<<10)
	if err != nil {
		return nil, err
	}
	signature, err := update.Fetch(ctx, httpClient, base+"SHA256SUMS.minisig", 8<<10)
	if err != nil {
		return nil, err
	}
	asset := "mpn-dns-agent_linux_" + arch
	bin, err := update.Fetch(ctx, httpClient, base+asset, 12<<20)
	if err != nil {
		return nil, err
	}
	signed, err := update.Check(update.ReleaseKey, sums, signature, bin, asset, version, false)
	if err != nil {
		return nil, err
	}
	if signed != version {
		return nil, errors.New("agent release version mismatch")
	}
	return bin, nil
}

func UploadAgent(client *ssh.Client, binary []byte) error {
	return agentCommand(client, `set -eu
umask 077
f=$(mktemp /usr/local/bin/.mpn-dns-agent.XXXXXXXX)
trap 'rm -f "$f"' EXIT
cat >"$f"
chmod 0755 "$f"
mv -f "$f" /usr/local/bin/mpn-dns-agent`, bytes.NewReader(binary), io.Discard)
}

func JoinAgent(client *ssh.Client, enrollment []byte) error {
	return agentCommand(client, "/usr/local/bin/mpn-dns-agent join && /usr/local/bin/mpn-dns-agent status", bytes.NewReader(enrollment), io.Discard)
}
