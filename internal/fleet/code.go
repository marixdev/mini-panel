// Package fleet is the hub and the agent of RFC-001 (docs/rfc/001-multi-vps-hybrid.md): a hub on a machine of its own manages other
// machines through an agent on each, which keeps an outbound WebSocket over mutual TLS to the hub. The agent never runs anything
// itself; it hands the hub's requests to the root helper of its machine, which decides with its own policy and approvals
// (internal/ctl, internal/approval).
package fleet

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	"mpn/internal/notify"
)

// A join code carries what a machine needs to join a hub: the address of the hub, the key of the hub's certificate, a secret that
// works once, the id the hub gave the machine, and the public approval keys the machine will trust. The hub makes it; it reaches the
// machine either over the SSH session of the hub (the usual way) or pasted by a person (the fallback). The prefix differs from the
// pairing codes of the Telegram alerts (mpn1.) so neither is taken for the other.
const codePrefix = "mpn2."

// JoinCode is the content of a join code.
type JoinCode struct {
	URL    string   `json:"u"`
	Pin    string   `json:"p"` // SHA-256 of the hub's SubjectPublicKeyInfo, hex
	Secret string   `json:"s"`
	Node   string   `json:"n"`
	Keys   []string `json:"k"` // owner first, then recovery; base64 Ed25519 public keys
}

var pinRe = regexp.MustCompile(`^[0-9a-f]{64}$`)

// Encode writes the code.
func (c JoinCode) Encode() string {
	b, _ := json.Marshal(c)
	return codePrefix + base64.RawURLEncoding.EncodeToString(b)
}

// ReadCode reads and checks a join code.
func ReadCode(s string) (JoinCode, error) {
	s = strings.Join(strings.Fields(s), "")
	bad := errors.New("this is not a join code of a Mini Panel hub")
	if !strings.HasPrefix(s, codePrefix) || len(s) > 4000 {
		return JoinCode{}, bad
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(s, codePrefix))
	if err != nil {
		return JoinCode{}, bad
	}
	var c JoinCode
	if json.Unmarshal(raw, &c) != nil {
		return JoinCode{}, bad
	}
	if c.URL, err = notify.ValidHubURL(c.URL); err != nil {
		return JoinCode{}, err
	}
	if !pinRe.MatchString(c.Pin) || len(c.Secret) < 32 || len(c.Secret) > 128 {
		return JoinCode{}, bad
	}
	if !nodeRe.MatchString(c.Node) {
		return JoinCode{}, bad
	}
	if len(c.Keys) < 1 || len(c.Keys) > 2 {
		return JoinCode{}, errors.New("a join code carries an owner key and at most one recovery key")
	}
	for _, k := range c.Keys {
		if b, err := base64.StdEncoding.DecodeString(k); err != nil || len(b) != ed25519.PublicKeySize {
			return JoinCode{}, bad
		}
	}
	return c, nil
}

var nodeRe = regexp.MustCompile(`^[A-Za-z0-9-]{8,64}$`)

// ValidNode accepts the id of a machine.
func ValidNode(s string) bool { return nodeRe.MatchString(s) }
