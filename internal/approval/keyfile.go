package approval

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"
)

// A sealed key is how the private half of an approval key is kept: its 32-byte seed encrypted with AES-256-GCM under a key derived
// from the passphrase with Argon2id, the parameters stored beside it so the key opens on any machine. It is the scheme of the
// encrypted backups of Marix, with a 12-byte GCM nonce. The browser opens the same format (hash-wasm and WebCrypto); this file is the
// reference, and what the hub uses until its pages exist.

// SealedKey is the stored form.
type SealedKey struct {
	Version int    `json:"v"`
	KDF     string `json:"kdf"` // argon2id
	Memory  uint32 `json:"m"`   // KiB
	Time    uint32 `json:"t"`
	Threads uint8  `json:"p"`
	Salt    string `json:"salt"`  // base64, 32 bytes
	Nonce   string `json:"nonce"` // base64, 12 bytes
	Sealed  string `json:"ct"`    // base64, AES-256-GCM of the seed with its tag
	Pub     string `json:"pub"`   // base64 of the public key, bound to the ciphertext as additional data
}

// KDFParams are the cost of Argon2id.
type KDFParams struct {
	Memory  uint32 // KiB
	Time    uint32
	Threads uint8
}

// The floor is what Marix never goes below (64 MiB, two passes); the ceiling keeps a damaged or hostile file from tying up the machine.
const (
	minMemory = 64 << 10
	minTime   = 2
	maxMemory = 1 << 20
	maxTime   = 20
	maxThread = 16
)

// MinParams is the floor of the cost, used by the tests and as the start of Calibrate.
func MinParams() KDFParams {
	return KDFParams{Memory: minMemory, Time: minTime, Threads: uint8(min(4, max(1, runtime.NumCPU())))}
}

// Calibrate raises the number of passes, at 64 MiB, until one derivation takes about target on this machine. It never goes below
// MinParams.
func Calibrate(target time.Duration) KDFParams {
	p := MinParams()
	salt := make([]byte, 32)
	for p.Time < 10 {
		start := time.Now()
		argon2.IDKey([]byte("calibrate"), salt, p.Time, p.Memory, p.Threads, 32)
		if time.Since(start) >= target*8/10 {
			break
		}
		p.Time++
	}
	return p
}

func (p KDFParams) check() error {
	if p.Memory < minMemory || p.Time < minTime || p.Threads < 1 {
		return errors.New("the cost of the passphrase is below the floor (64 MiB, 2 passes)")
	}
	if p.Memory > maxMemory || p.Time > maxTime || p.Threads > maxThread {
		return errors.New("the cost of the passphrase is out of range")
	}
	return nil
}

func additional(pub []byte) []byte { return append([]byte("mpn-approval-key-v1"), pub...) }

// NewSealedKey makes a key pair and seals its private half with the passphrase.
func NewSealedKey(passphrase []byte, p KDFParams) (SealedKey, ed25519.PublicKey, error) {
	if len(passphrase) < 12 {
		return SealedKey{}, nil, errors.New("the approval passphrase needs at least 12 characters")
	}
	if err := p.check(); err != nil {
		return SealedKey{}, nil, err
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return SealedKey{}, nil, err
	}
	salt, nonce := make([]byte, 32), make([]byte, 12)
	if _, err := rand.Read(salt); err != nil {
		return SealedKey{}, nil, err
	}
	if _, err := rand.Read(nonce); err != nil {
		return SealedKey{}, nil, err
	}
	aead, err := gcmFor(passphrase, salt, p)
	if err != nil {
		return SealedKey{}, nil, err
	}
	ct := aead.Seal(nil, nonce, priv.Seed(), additional(pub))
	b := base64.StdEncoding.EncodeToString
	return SealedKey{Version: 1, KDF: "argon2id", Memory: p.Memory, Time: p.Time, Threads: p.Threads,
		Salt: b(salt), Nonce: b(nonce), Sealed: b(ct), Pub: b(pub)}, pub, nil
}

func gcmFor(passphrase, salt []byte, p KDFParams) (cipher.AEAD, error) {
	key := argon2.IDKey(passphrase, salt, p.Time, p.Memory, p.Threads, 32)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// ErrPassphrase is a wrong passphrase, or a sealed key that was changed.
var ErrPassphrase = errors.New("the approval passphrase is wrong")

// Open unseals the private key. The caller keeps it only as long as it signs.
func (k SealedKey) Open(passphrase []byte) (ed25519.PrivateKey, error) {
	if k.Version != 1 || k.KDF != "argon2id" {
		return nil, fmt.Errorf("unknown kind of sealed key (v%d %s)", k.Version, k.KDF)
	}
	p := KDFParams{Memory: k.Memory, Time: k.Time, Threads: k.Threads}
	if err := p.check(); err != nil {
		return nil, err
	}
	d := base64.StdEncoding.DecodeString
	salt, err1 := d(k.Salt)
	nonce, err2 := d(k.Nonce)
	ct, err3 := d(k.Sealed)
	pub, err4 := d(k.Pub)
	if err := errors.Join(err1, err2, err3, err4); err != nil || len(salt) != 32 || len(nonce) != 12 || len(pub) != ed25519.PublicKeySize {
		return nil, errors.New("the sealed key is damaged")
	}
	aead, err := gcmFor(passphrase, salt, p)
	if err != nil {
		return nil, err
	}
	seed, err := aead.Open(nil, nonce, ct, additional(pub))
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, ErrPassphrase
	}
	priv := ed25519.NewKeyFromSeed(seed)
	clear(seed)
	if !priv.Public().(ed25519.PublicKey).Equal(ed25519.PublicKey(pub)) {
		return nil, errors.New("the sealed key does not match its public key")
	}
	return priv, nil
}

// PublicKey is the public half the key was sealed with.
func (k SealedKey) PublicKey() (ed25519.PublicKey, error) {
	pub, err := base64.StdEncoding.DecodeString(k.Pub)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return nil, errors.New("the sealed key is damaged")
	}
	return pub, nil
}

// ParseSealedKey reads the stored form.
func ParseSealedKey(b []byte) (SealedKey, error) {
	var k SealedKey
	if err := json.Unmarshal(b, &k); err != nil {
		return SealedKey{}, errors.New("the sealed key is not valid")
	}
	return k, nil
}

// recoveryPrefix marks the private half of a recovery key written out for a person.
const recoveryPrefix = "mpn-recovery-1-"

// NewRecoveryKey makes the recovery key: the public half for the trust files, and the seed of the private half as text to write
// down. Nothing of the private half is kept.
func NewRecoveryKey() (ed25519.PublicKey, string, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, "", err
	}
	return pub, recoveryPrefix + base64.RawURLEncoding.EncodeToString(priv.Seed()), nil
}

// ReadRecoveryKey reads the text of a recovery key back into its private half.
func ReadRecoveryKey(s string) (ed25519.PrivateKey, error) {
	seed, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(strings.TrimSpace(s), recoveryPrefix))
	if err != nil || len(seed) != ed25519.SeedSize || !strings.HasPrefix(strings.TrimSpace(s), recoveryPrefix) {
		return nil, errors.New("this is not a recovery key of Mini Panel")
	}
	return ed25519.NewKeyFromSeed(seed), nil
}

// Sign makes the approval of one request for one machine and job.
func Sign(priv ed25519.PrivateKey, node, nonce, job string, request []byte) Approval {
	pub := priv.Public().(ed25519.PublicKey)
	return Approval{Key: KeyID(pub), Nonce: nonce, Sig: base64.StdEncoding.EncodeToString(ed25519.Sign(priv, Message(node, nonce, job, request)))}
}
