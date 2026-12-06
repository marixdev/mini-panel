package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"mpn/internal/site"
	"mpn/internal/staticdeploy"
)

func siteDeploy(args []string) {
	fs := flag.NewFlagSet("site deploy", flag.ExitOnError)
	db := fs.String("db", defaultDB, "database path")
	name := fs.String("name", "", "static website name")
	action := fs.String("action", "info", "info, enable, serve, rotate-token or rollback")
	socket := fs.String("socket", "", "deployment service Unix socket")
	listen := fs.String("listen", "127.0.0.1:2671", "loopback address for the upload service")
	_ = fs.Parse(args)
	requireLinuxRoot()
	st := openStore(*db)
	defer st.Close()
	s, err := st.GetSite(*name)
	fail(err)
	if s.Kind != site.Static || !site.ValidName(s.Name) {
		fail(errors.New("deployment requires a static website"))
	}
	dir := filepath.Join("/var/lib/mpn-deploy", s.Name)
	releases, err := staticdeploy.Open(dir, staticdeploy.Limits{
		UploadBytes: 64 << 20, ExtractedBytes: 256 << 20, Files: 20000,
	})
	fail(err)
	tokenPath := filepath.Join(dir, "deploy-token.sha256")
	switch *action {
	case "info":
		current, previous, err := releases.Status()
		fail(err)
		_, err = os.Stat(tokenPath)
		printJSON(struct {
			Enabled                bool
			URL, Current, Previous string
		}{err == nil, "https://" + s.Primary() + "/.mpn-deploy", current, previous})
	case "enable", "rotate-token":
		if *action == "enable" {
			enableDeploy(s, *db)
		}
		key := make([]byte, 32)
		_, err := rand.Read(key)
		fail(err)
		token := hex.EncodeToString(key)
		hash := sha256.Sum256([]byte(token))
		f, err := os.CreateTemp(dir, ".token-*")
		fail(err)
		defer os.Remove(f.Name())
		_, err = fmt.Fprintf(f, "%x\n", hash)
		fail(err)
		fail(f.Close())
		fail(os.Rename(f.Name(), tokenPath))
		fmt.Println(token)
	case "rollback":
		digest, err := releases.Rollback()
		fail(err)
		fmt.Println(digest)
	case "serve":
		var listener net.Listener
		if *socket != "" {
			if *socket != deploySocket(s) {
				fail(errors.New("invalid deployment socket"))
			}
			listener, err = net.Listen("unix", *socket)
			fail(err)
			fail(os.Chmod(*socket, 0o660))
		} else {
			host, _, err := net.SplitHostPort(*listen)
			fail(err)
			if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
				fail(errors.New("deployment listener must use a loopback IP"))
			}
			listener, err = net.Listen("tcp", *listen)
			fail(err)
		}
		defer listener.Close()
		server := &http.Server{
			Addr: *listen, ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout: 3 * time.Minute, WriteTimeout: 3 * time.Minute,
			IdleTimeout: 30 * time.Second,
			Handler: http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				raw, err := os.ReadFile(tokenPath)
				if err != nil {
					http.Error(w, "deployment token unavailable", http.StatusServiceUnavailable)
					return
				}
				value, err := hex.DecodeString(strings.TrimSpace(string(raw)))
				if err != nil || len(value) != sha256.Size {
					http.Error(w, "deployment token unavailable", http.StatusServiceUnavailable)
					return
				}
				releases.Handler([sha256.Size]byte(value)).ServeHTTP(w, req)
			}),
		}
		// Do not open an additional database connection for the lifetime of the listener.
		_ = st.Close()
		fail(server.Serve(listener))
	default:
		fail(errors.New("unsupported deployment action"))
	}
}
