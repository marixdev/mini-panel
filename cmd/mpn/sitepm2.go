package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strconv"
	"time"

	"mpn/internal/pm2"
	"mpn/internal/site"
	"mpn/internal/unit"
)

func sitePM2(args []string) {
	fs := flag.NewFlagSet("site pm2", flag.ExitOnError)
	db := fs.String("db", defaultDB, "database path")
	name := fs.String("name", "", "website name")
	binary := fs.String("bin", "", "absolute path to the website owner's PM2 executable")
	pm2Home := fs.String("home", "", "absolute PM2_HOME path (default: owner's .pm2)")
	action := fs.String("action", "list", "list, start, stop or restart")
	id := fs.Int("id", -1, "PM2 process ID for start, stop or restart")
	apply := fs.Bool("apply", false, "perform a process action")
	_ = fs.Parse(args)
	requireLinuxRoot()
	st := openStore(*db)
	defer st.Close()
	s, err := st.GetSite(*name)
	fail(err)
	fail(s.Validate())
	if s.Kind != site.Node || !site.SafePath(*binary) {
		fail(errors.New("a Node.js website and absolute PM2 executable path are required"))
	}
	account, err := user.Lookup(s.User)
	fail(err)
	if account.Uid == "0" {
		fail(errors.New("cannot connect to a root-owned PM2 daemon"))
	}
	if *pm2Home == "" {
		*pm2Home = filepath.Join(account.HomeDir, ".pm2")
	}
	if !site.SafePath(*pm2Home) {
		fail(errors.New("invalid PM2_HOME path"))
	}
	info, err := os.Lstat(filepath.Join(*pm2Home, "rpc.sock"))
	fail(err)
	if info.Mode()&os.ModeSocket == 0 {
		fail(errors.New("no existing PM2 RPC socket"))
	}

	run := func(command ...string) ([]byte, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		environment := []string{"--user", s.User, "--", "/usr/bin/env", "-i",
			"HOME=" + account.HomeDir, "USER=" + s.User, "LOGNAME=" + s.User,
			"PATH=" + filepath.Join(unit.NodeRoot, s.NodeVersion, "bin") + ":/usr/bin:/bin",
			"PM2_HOME=" + *pm2Home, "PM2_DISABLE_INTERACTOR=1", *binary}
		cmd := exec.CommandContext(ctx, "/usr/sbin/runuser", append(environment, command...)...)
		cmd.Dir = "/"
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			return nil, err
		}
		if err := cmd.Start(); err != nil {
			return nil, err
		}
		const max = 4 << 20
		data, err := io.ReadAll(io.LimitReader(stdout, max+1))
		if len(data) > max || err != nil {
			cancel()
			_ = cmd.Wait()
			return nil, errors.New("PM2 command output could not be read within the limit")
		}
		if err := cmd.Wait(); err != nil {
			return nil, fmt.Errorf("PM2 command failed: %w", err)
		}
		return data, nil
	}
	data, err := run("jlist")
	fail(err)
	processes, err := pm2.Inventory(data, s.Root)
	fail(err)
	switch *action {
	case "list":
		printJSON(processes)
	case "start", "stop", "restart":
		for _, p := range processes {
			if p.ID == *id {
				if *apply {
					_, err := run(*action, strconv.Itoa(*id))
					fail(err)
				}
				fmt.Printf("%s PM2 process %d (%s)\n", *action, p.ID, p.Name)
				return
			}
		}
		fail(errors.New("PM2 process ID is not part of this site's inventory"))
	default:
		fail(errors.New("unsupported PM2 action"))
	}
}
