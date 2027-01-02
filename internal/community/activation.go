// Package community links an installation with a Mini Panel Community account.
// It never sends a local administrator password or the browser's session cookie.
package community

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"time"
)

// Origin is set at build time. Preview builds must never send device credentials to production.
var Origin = "https://mpanel.biz"

const previewOrigin = "https://preview.mpanel.biz"
const path = "/api/mpn/v1/activation/"

// PublicKey is injected at release build time, as unpadded base64url of the
// 32-byte Ed25519 public key. Empty disables the feature in development builds.
var PublicKey string

var hex32 = regexp.MustCompile(`^[a-f0-9]{32}$`)
var hex64 = regexp.MustCompile(`^[a-f0-9]{64}$`)
var cdKey = regexp.MustCompile(`^MPN-(?:[A-F0-9]{5}-){3}[A-F0-9]{5}$`)

var ErrUnavailable = errors.New("community activation unavailable")
var ErrExpired = errors.New("activation request expired")

type pending struct {
	Code   string `json:"code"`
	Masked string `json:"masked"`
	Expiry int64  `json:"expires"`
	Secret string `json:"secret"`
}

type receipt struct {
	Payload   string `json:"payload"`
	Signature string `json:"signature"`
	Token     string `json:"token"`
}

type license struct {
	Version int    `json:"version"`
	ID      string `json:"id"`
	UID     int64  `json:"uid"`
	CDKey   string `json:"cdKey"`
	Proof   string `json:"proof"`
}

type state struct {
	Required bool     `json:"required"`
	Pending  *pending `json:"pending,omitempty"`
	Receipt  *receipt `json:"receipt,omitempty"`

	// ReceiptPending retains the proof of a valid receipt during an explicit reconnect.
	ReceiptPending *pending `json:"receiptPending,omitempty"`
}

func (v state) receiptProof() *pending {
	if v.ReceiptPending != nil {
		return v.ReceiptPending
	}
	return v.Pending
}

type Status struct {
	Required, Active    bool
	Code, Masked, CDKey string
	Origin              string
}

type Client struct {
	file   string
	key    ed25519.PublicKey
	origin string
	http   *http.Client
	mu     sync.Mutex
}

func New(file string) *Client {
	key, err := base64.RawURLEncoding.DecodeString(PublicKey)
	if err != nil || len(key) != ed25519.PublicKeySize || (Origin != "https://mpanel.biz" && Origin != previewOrigin) {
		return nil
	}
	return &Client{file: file, key: key, origin: Origin, http: &http.Client{
		Timeout:       8 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func (c *Client) read() (state, error) {
	var v state
	f, err := os.Open(c.file)
	if errors.Is(err, os.ErrNotExist) {
		return v, nil
	}
	if err != nil {
		return v, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, 16<<10+1))
	if err != nil || len(raw) > 16<<10 {
		return v, ErrUnavailable
	}
	if err := json.Unmarshal(raw, &v); err != nil {
		return state{}, err
	}
	return v, nil
}

func (c *Client) write(v state) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(c.file), ".activation-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(raw); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), c.file)
}

func proof(secret string) string {
	h := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(h[:])
}

func (c *Client) verified(v *receipt, p *pending) (license, bool) {
	var l license
	if v == nil || p == nil || !hex64.MatchString(p.Secret) || !hex64.MatchString(v.Token) {
		return l, false
	}
	payload, err := base64.RawURLEncoding.DecodeString(v.Payload)
	if err != nil || len(payload) > 2048 {
		return l, false
	}
	signature, err := base64.RawURLEncoding.DecodeString(v.Signature)
	if err != nil || !ed25519.Verify(c.key, payload, signature) {
		return l, false
	}
	if json.Unmarshal(payload, &l) != nil || l.Version != 1 || l.UID <= 0 || !hex64.MatchString(l.ID) || !cdKey.MatchString(l.CDKey) || l.Proof != proof(p.Secret) {
		return license{}, false
	}
	return l, true
}

// Require marks only a new installation. An upgrade from an older version
// remains usable and can link voluntarily; outages cannot disable hosted sites.
func (c *Client) Require() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, err := c.read()
	if err != nil {
		return err
	}
	v.Required = true
	return c.write(v)
}

func (c *Client) Status() (Status, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, err := c.read()
	if err != nil {
		return Status{}, err
	}
	return c.status(v), nil
}

func (c *Client) status(v state) Status {
	out := Status{Required: v.Required, Origin: c.origin}
	if l, ok := c.verified(v.Receipt, v.receiptProof()); ok {
		out.Active = true
		out.CDKey = l.CDKey
	}
	if p := v.Pending; p != nil && p.Expiry > time.Now().UnixMilli() && (!out.Active || v.ReceiptPending != nil) {
		out.Code = p.Code
		out.Masked = p.Masked
	}
	return out
}

func (c *Client) post(ctx context.Context, action string, input, output any) error {
	body, err := json.Marshal(input)
	if err != nil {
		return ErrUnavailable
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.origin+path+action, bytes.NewReader(body))
	if err != nil {
		return ErrUnavailable
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return ErrUnavailable
	}
	defer res.Body.Close()
	if res.StatusCode == 404 && action == "poll" {
		return ErrExpired
	}
	if res.StatusCode != 200 {
		return ErrUnavailable
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, 16<<10+1))
	if err != nil || len(raw) > 16<<10 {
		return ErrUnavailable
	}
	if json.Unmarshal(raw, output) != nil {
		return ErrUnavailable
	}
	return nil
}

func (c *Client) Begin(ctx context.Context, osName string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, err := c.read()
	if err != nil {
		return err
	}
	active := c.status(v).Active
	secret := make([]byte, 32)
	if _, err = rand.Read(secret); err != nil {
		return err
	}
	p := pending{Secret: hex.EncodeToString(secret)}
	if err = c.post(ctx, "begin", map[string]string{"os": osName, "proof": proof(p.Secret)}, &p); err != nil {
		return err
	}
	// A response must never choose the local proof secret.
	p.Secret = hex.EncodeToString(secret)
	if !hex32.MatchString(p.Code) || p.Expiry <= time.Now().UnixMilli() || p.Expiry > time.Now().Add(16*time.Minute).UnixMilli() || len(p.Masked) > 80 {
		return ErrUnavailable
	}
	if active {
		v.ReceiptPending = v.receiptProof()
	} else {
		v.Receipt = nil
		v.ReceiptPending = nil
	}
	v.Pending = &p
	return c.write(v)
}

func (c *Client) Poll(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, err := c.read()
	if err != nil {
		return err
	}
	if c.status(v).Active && v.ReceiptPending == nil {
		return nil
	}
	if v.Pending == nil || v.Pending.Expiry <= time.Now().UnixMilli() {
		return ErrExpired
	}
	var response struct {
		Status string `json:"status"`
		receipt
	}
	if err = c.post(ctx, "poll", map[string]string{"code": v.Pending.Code, "secret": v.Pending.Secret}, &response); err != nil {
		return err
	}
	if response.Status == "pending" {
		return nil
	}
	if _, ok := c.verified(&response.receipt, v.Pending); response.Status != "active" || !ok {
		return ErrUnavailable
	}
	v.Receipt = &response.receipt
	v.ReceiptPending = nil
	return c.write(v)
}
