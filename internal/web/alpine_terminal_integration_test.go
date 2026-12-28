package web

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/coder/websocket"
	"golang.org/x/crypto/ssh"
)

func TestAlpineLabTerminal(t *testing.T) {
	if os.Getenv("MPN_ALPINE_LAB") != "1" {
		t.Skip("requires disposable Alpine panel")
	}
	if _, err := os.Stat("/.dockerenv"); err != nil {
		t.Fatal("requires a disposable Docker container")
	}
	// The lab certificate has no SAN. Pin its exact DER, rather than trusting
	// arbitrary certificates or disabling verification without a replacement.
	raw, err := os.ReadFile("/etc/mpn/certs/_panel/fullchain.pem")
	if err != nil {
		t.Fatal(err)
	}
	block, _ := pem.Decode(raw)
	if block == nil {
		t.Fatal("missing panel certificate")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{
		InsecureSkipVerify: true,
		VerifyConnection: func(cs tls.ConnectionState) error {
			if len(cs.PeerCertificates) == 0 || !bytes.Equal(cs.PeerCertificates[0].Raw, cert.Raw) {
				return fmt.Errorf("unexpected lab certificate")
			}
			return nil
		},
	}}}
	defer client.CloseIdleConnections()

	// Exercise actual password SSH separately from the panel key and pin its host key.
	hostRaw, err := os.ReadFile("/etc/ssh/ssh_host_ed25519_key.pub")
	if err != nil {
		t.Fatal(err)
	}
	key, _, _, _, err := ssh.ParseAuthorizedKey(hostRaw)
	if err != nil {
		t.Fatal(err)
	}
	password := os.Getenv("MPN_ALPINE_SSH_PASSWORD")
	if password == "" {
		t.Fatal("missing disposable SSH password")
	}
	sshClient, err := ssh.Dial("tcp", "127.0.0.1:22022", &ssh.ClientConfig{
		User: "labstatic", Auth: []ssh.AuthMethod{ssh.Password(password)},
		HostKeyCallback: ssh.FixedHostKey(key), Timeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatal("password SSH:", err)
	}
	session, err := sshClient.NewSession()
	if err != nil {
		sshClient.Close()
		t.Fatal(err)
	}
	out, err := session.Output("id -un")
	session.Close()
	sshClient.Close()
	if err != nil || string(bytes.TrimSpace(out)) != "labstatic" {
		t.Fatal("SSH did not run as the website account")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	token := os.Getenv("MPN_ALPINE_CSRF")
	cookie := os.Getenv("MPN_ALPINE_COOKIE")
	if token == "" || cookie == "" {
		t.Fatal("missing authenticated lab session")
	}
	wsURL := "wss://127.0.0.1:2610/sites/static-example-test/terminal/ws?csrf=" + url.QueryEscape(token)
	opts := &websocket.DialOptions{
		HTTPClient: client,
		HTTPHeader: http.Header{"Cookie": {cookie}, "Origin": {"https://127.0.0.1:2610"}},
	}
	c, _, err := websocket.Dial(ctx, wsURL, opts)
	if err != nil {
		t.Fatal("terminal websocket:", err)
	}
	defer c.CloseNow()
	// The output marker is not present verbatim in the echoed input.
	if err := c.Write(ctx, websocket.MessageBinary, []byte("printf 'MPN-%s-%s\\n' LAB \"$(id -un)\"\r")); err != nil {
		t.Fatal(err)
	}
	var got []byte
	for !bytes.Contains(got, []byte("MPN-LAB-labstatic")) {
		typ, data, err := c.Read(ctx)
		if err != nil {
			t.Fatal("terminal did not return site identity:", err)
		}
		if typ == websocket.MessageText {
			t.Fatalf("terminal returned an error: %s", data)
		}
		got = append(got, data...)
		if len(got) > 64<<10 {
			t.Fatal("unexpected terminal output")
		}
	}
}
