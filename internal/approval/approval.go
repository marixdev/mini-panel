// Package approval checks that a person approved one operation on one machine. The approval key of a person is an Ed25519 key
// pair made in the browser; its private half is kept by the hub only encrypted with the person's passphrase (Argon2id and
// AES-256-GCM), and is opened in the browser to sign. The machine knows only the public halves, in a trust file that belongs to
// root, and accepts an operation from the hub only when it carries a signature over exactly the request it is about to run, made
// for this machine, for a nonce the machine handed out a moment ago and has not seen used.
//
// The hub carries the request and the signature but cannot make one: a hub whose database was taken, or that was broken into
// while nobody typed a passphrase, can run nothing that needs an approval.
package approval

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"sync"
	"time"
)

// Domain starts every signed message, so a signature made for an approval can never be taken for a signature of anything else.
const Domain = "mpn-approval-v1"

var nodeRe = regexp.MustCompile(`^[A-Za-z0-9-]{8,64}$`)

// ValidNode accepts the id of a machine in the fleet.
func ValidNode(s string) error {
	if !nodeRe.MatchString(s) {
		return errors.New("invalid machine id")
	}
	return nil
}

// Message is what is signed: the domain, the machine, the nonce, the job and the SHA-256 of the exact bytes of the request. Every
// part but the hash is written with its length in front, so no two different sets of parts give the same message. The browser
// builds the same bytes (see docs/rfc/001-multi-vps-hybrid.md).
func Message(node, nonce, job string, request []byte) []byte {
	sum := sha256.Sum256(request)
	var b []byte
	for _, part := range []string{Domain, node, nonce, job} {
		b = binary.BigEndian.AppendUint16(b, uint16(len(part)))
		b = append(b, part...)
	}
	return append(b, sum[:]...)
}

// KeyID names a public key in the log: the first 16 hex digits of its SHA-256. It is worked out from the key, never read from a file
// or a request, so it cannot be made to name another key.
func KeyID(pub ed25519.PublicKey) string {
	h := sha256.Sum256(pub)
	return hex.EncodeToString(h[:8])
}

// Key roles. An owner key approves anything; a recovery key is kept offline and approves anything too, so a lost passphrase does not
// lock the owner out.
const (
	RoleOwner    = "owner"
	RoleRecovery = "recovery"
)

// Key is a public key in the trust file.
type Key struct {
	Role string `json:"role"`
	Pub  string `json:"pub"` // standard base64 of the 32 bytes
}

// TrustFile is /etc/mpn/fleet-trust.json: which machine this is and whose approvals it takes.
type TrustFile struct {
	Version int    `json:"version"`
	Node    string `json:"node"`
	Keys    []Key  `json:"keys"`
}

// Trust is a trust file that was read and checked.
type Trust struct {
	Node string
	keys map[string]trusted // by KeyID
}

type trusted struct {
	role string
	pub  ed25519.PublicKey
}

// DefaultTrustPath is where the trust file is.
const DefaultTrustPath = "/etc/mpn/fleet-trust.json"

const maxTrustFile = 64 << 10

// LoadTrust reads the trust file. The file must belong to root and nobody else may write to it (checked on Linux), since whoever
// can change it can approve anything.
func LoadTrust(path string) (*Trust, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if err := CheckRootFile(f); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	b, err := io.ReadAll(io.LimitReader(f, maxTrustFile+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxTrustFile {
		return nil, fmt.Errorf("%s is too large", path)
	}
	return ParseTrust(b)
}

// ParseTrust checks the content of a trust file.
func ParseTrust(b []byte) (*Trust, error) {
	var tf TrustFile
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&tf); err != nil {
		return nil, errors.New("the trust file is not valid")
	}
	if tf.Version != 1 {
		return nil, fmt.Errorf("unknown version %d of the trust file", tf.Version)
	}
	if err := ValidNode(tf.Node); err != nil {
		return nil, err
	}
	t := &Trust{Node: tf.Node, keys: map[string]trusted{}}
	for _, k := range tf.Keys {
		if k.Role != RoleOwner && k.Role != RoleRecovery {
			return nil, fmt.Errorf("unknown role %q in the trust file", k.Role)
		}
		raw, err := base64.StdEncoding.DecodeString(k.Pub)
		if err != nil || len(raw) != ed25519.PublicKeySize {
			return nil, errors.New("a key of the trust file is not an Ed25519 public key")
		}
		t.keys[KeyID(raw)] = trusted{role: k.Role, pub: raw}
	}
	if len(t.keys) == 0 {
		return nil, errors.New("the trust file holds no key")
	}
	return t, nil
}

// Approval is what the hub sends with a request that needs one.
type Approval struct {
	Key   string `json:"key"`   // KeyID of the signer
	Nonce string `json:"nonce"` // handed out by this machine
	Sig   string `json:"sig"`   // standard base64 of the Ed25519 signature over Message
}

// ErrDenied is every reason an approval is refused. The detail goes to the log of the machine, not to the hub.
var ErrDenied = errors.New("the approval is not valid")

// Verify checks a signature over the request for this machine and job, and returns the KeyID that made it. It does not use the
// nonce up: the caller takes it from Nonces first, so a nonce that was valid is gone whether or not the signature is.
func (t *Trust) Verify(a Approval, job string, request []byte) (string, error) {
	if t == nil {
		return "", fmt.Errorf("%w: no trust file", ErrDenied)
	}
	k, ok := t.keys[a.Key]
	if !ok {
		return "", fmt.Errorf("%w: key %q is not trusted", ErrDenied, a.Key)
	}
	sig, err := base64.StdEncoding.DecodeString(a.Sig)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return "", fmt.Errorf("%w: malformed signature", ErrDenied)
	}
	if !ed25519.Verify(k.pub, Message(t.Node, a.Nonce, job, request), sig) {
		return "", fmt.Errorf("%w: wrong signature", ErrDenied)
	}
	return a.Key, nil
}

// Nonces hands out random nonces that can be used once, within TTL. They live in memory only: a restart of the helper forgets them,
// which only means an approval being typed at that moment has to be made again.
type Nonces struct {
	TTL time.Duration // 5 minutes when 0
	Max int           // most outstanding nonces; 256 when 0
	Now func() time.Time

	mu   sync.Mutex
	open map[string]time.Time
}

func (n *Nonces) now() time.Time {
	if n.Now != nil {
		return n.Now()
	}
	return time.Now()
}

// New returns a fresh nonce.
func (n *Nonces) New() (string, error) {
	ttl, max := n.TTL, n.Max
	if ttl == 0 {
		ttl = 5 * time.Minute
	}
	if max == 0 {
		max = 256
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	s := base64.RawURLEncoding.EncodeToString(b)
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.open == nil {
		n.open = map[string]time.Time{}
	}
	now := n.now()
	for k, exp := range n.open {
		if !now.Before(exp) {
			delete(n.open, k)
		}
	}
	if len(n.open) >= max {
		return "", errors.New("too many approvals are waiting; try again in a few minutes")
	}
	n.open[s] = now.Add(ttl)
	return s, nil
}

// Take uses a nonce up. It says whether the nonce was handed out, is not expired and was not used before.
func (n *Nonces) Take(s string) bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	exp, ok := n.open[s]
	if !ok {
		return false
	}
	delete(n.open, s)
	return n.now().Before(exp)
}
