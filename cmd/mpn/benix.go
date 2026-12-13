package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"mpn/internal/benix"
	"mpn/internal/site"
)

func runBenix(args []string) {
	fs := flag.NewFlagSet("benix", flag.ExitOnError)
	db := fs.String("db", defaultDB, "database path")
	live := fs.Bool("progress", false, "write benchmark progress to stderr")
	name := fs.String("site", "", "publish to the named Benix site")
	fs.Parse(args)
	requireLinuxRoot()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
	defer cancel()
	if *name == "" {
		report, err := benix.Run(ctx, func(line string) {
			if *live {
				fmt.Fprintln(os.Stderr, line)
			}
		})
		fail(err)
		fmt.Print(string(report))
		return
	}
	st := openStore(*db)
	defer st.Close()
	target, err := st.GetSite(*name)
	fail(err)
	if target.Kind != site.Go || target.App != "benix" || !site.ValidAppPort(target.NodePort) || !target.TLS {
		fail(fmt.Errorf("site %q must be a Benix website with HTTPS enabled", *name))
	}
	raw, err := io.ReadAll(io.LimitReader(os.Stdin, benix.MaxReport+1))
	fail(err)
	id, err := benix.Publish(ctx, target.NodePort, raw)
	fail(err)
	fmt.Printf("https://%s/r/%s\n", target.Primary(), id)
}
