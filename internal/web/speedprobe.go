package web

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/netip"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

const probeLimit = 2 << 20

type speedProbe struct {
	Status, Bytes    int
	DNS, TTFB, Total float64
	Truncated        bool
}

type speedRegion struct {
	Location, Status string
	Milliseconds     float64
}

var excludedProbeNetworks = []netip.Prefix{
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("2001::/32"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"),
}

func publicProbeIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || (ip.Is6() && !netip.MustParsePrefix("2000::/3").Contains(ip)) {
		return false
	}
	for _, prefix := range excludedProbeNetworks {
		if prefix.Contains(ip) {
			return false
		}
	}
	return true
}

func resolveProbeIPs(ctx context.Context, host string) ([]netip.Addr, error) {
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return nil, err
	}
	if len(ips) == 0 {
		return nil, errors.New("no addresses")
	}
	for _, ip := range ips {
		if !publicProbeIP(ip) {
			return nil, errors.New("website does not resolve exclusively to public addresses")
		}
	}
	return ips, nil
}

func probeWebsite(ctx context.Context, target string) (speedProbe, error) {
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil || (req.URL.Scheme != "http" && req.URL.Scheme != "https") || req.URL.Port() != "" || req.URL.User != nil {
		return speedProbe{}, errors.New("invalid website URL")
	}
	ips, err := resolveProbeIPs(ctx, req.URL.Hostname())
	if err != nil {
		return speedProbe{}, err
	}
	dns := time.Since(start)
	var first atomic.Int64
	req = req.WithContext(httptrace.WithClientTrace(req.Context(), &httptrace.ClientTrace{
		GotFirstResponseByte: func() { first.CompareAndSwap(0, int64(time.Since(start))) },
	}))
	transport := &http.Transport{
		DisableKeepAlives: true,
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(address)
			if err != nil || !strings.EqualFold(host, req.URL.Hostname()) {
				return nil, errors.New("unexpected host")
			}
			dialer := net.Dialer{Timeout: 2 * time.Second}
			for _, ip := range ips {
				conn, dialErr := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
				if dialErr == nil {
					return conn, nil
				}
			}
			return nil, errors.New("unable to connect to the website")
		},
	}
	defer transport.CloseIdleConnections()
	client := http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	resp, err := client.Do(req)
	if err != nil {
		return speedProbe{}, err
	}
	defer resp.Body.Close()
	n, err := io.Copy(io.Discard, io.LimitReader(resp.Body, probeLimit+1))
	if err != nil {
		return speedProbe{}, err
	}
	return speedProbe{Status: resp.StatusCode, Bytes: int(min(n, probeLimit)), Truncated: n > probeLimit,
		DNS: float64(dns) / float64(time.Millisecond), TTFB: float64(first.Load()) / float64(time.Millisecond),
		Total: float64(time.Since(start)) / float64(time.Millisecond)}, nil
}

var checkRequestID = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)

func checkHostRegions(ctx context.Context, target string) ([]speedRegion, error) {
	ctx, cancel := context.WithTimeout(ctx, 18*time.Second)
	defer cancel()
	u, err := url.Parse(target)
	if err != nil {
		return nil, err
	}
	if _, err := resolveProbeIPs(ctx, u.Hostname()); err != nil {
		return nil, err
	}
	client := http.Client{Timeout: 6 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	get := func(path string, dst any) error {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://check-host.net"+path, nil)
		if err != nil {
			return err
		}
		req.Header.Set("Accept", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return errors.New("CheckHost request failed")
		}
		return json.NewDecoder(io.LimitReader(resp.Body, 512<<10)).Decode(dst)
	}
	var check struct {
		ID    string `json:"request_id"`
		Nodes map[string][]string
	}
	if err := get("/check-http?"+(url.Values{"host": {target}, "max_nodes": {"5"}}).Encode(), &check); err != nil {
		return nil, err
	}
	if !checkRequestID.MatchString(check.ID) || len(check.Nodes) == 0 {
		return nil, errors.New("CheckHost returned no nodes")
	}
	var results []speedRegion
	for attempt := 0; attempt < 6; attempt++ {
		select {
		case <-ctx.Done():
			return results, ctx.Err()
		case <-time.After(2 * time.Second):
		}
		var raw map[string][][]json.RawMessage
		if err := get("/check-result/"+check.ID, &raw); err != nil {
			return results, err
		}
		results = nil
		for node, location := range check.Nodes {
			rows := raw[node]
			if len(rows) == 0 || len(rows[0]) < 4 {
				continue
			}
			row := rows[0]
			place := node
			if len(location) >= 3 {
				place = location[2] + ", " + location[1]
			}
			var seconds float64
			_ = json.Unmarshal(row[1], &seconds)
			var status string
			_ = json.Unmarshal(row[3], &status)
			if status == "" {
				var code int
				if json.Unmarshal(row[3], &code) == nil && code > 0 {
					status = strconv.Itoa(code)
				}
			}
			if status == "" {
				_ = json.Unmarshal(row[2], &status)
			}
			results = append(results, speedRegion{place, status, seconds * 1000})
		}
		sort.Slice(results, func(i, j int) bool { return results[i].Location < results[j].Location })
		if len(results) >= len(check.Nodes) {
			break
		}
	}
	if len(results) == 0 {
		return nil, errors.New("CheckHost returned no results")
	}
	return results, nil
}
