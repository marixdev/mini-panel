package approval

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"testing"
	"time"
)

const testNode = "node-1234-abcd"

func newKey(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return pub, priv
}

func trustFor(t *testing.T, node string, keys ...Key) *Trust {
	t.Helper()
	b, _ := json.Marshal(TrustFile{Version: 1, Node: node, Keys: keys})
	tr, err := ParseTrust(b)
	if err != nil {
		t.Fatal(err)
	}
	return tr
}

func sign(priv ed25519.PrivateKey, node, nonce, job string, req []byte) Approval {
	pub := priv.Public().(ed25519.PublicKey)
	return Approval{Key: KeyID(pub), Nonce: nonce, Sig: base64.StdEncoding.EncodeToString(ed25519.Sign(priv, Message(node, nonce, job, req)))}
}

func TestAValidApprovalIsAccepted(t *testing.T) {
	pub, priv := newKey(t)
	tr := trustFor(t, testNode, Key{Role: RoleOwner, Pub: base64.StdEncoding.EncodeToString(pub)})
	req := []byte(`{"op":"site.remove","site":"shop"}`)
	id, err := tr.Verify(sign(priv, testNode, "n1", "job-00000001", req), "job-00000001", req)
	if err != nil || id != KeyID(pub) {
		t.Fatalf("id=%q err=%v", id, err)
	}
}

func TestAnApprovalIsRefusedWhenAnythingDiffers(t *testing.T) {
	pub, priv := newKey(t)
	other, otherPriv := newKey(t)
	_ = other
	tr := trustFor(t, testNode, Key{Role: RoleOwner, Pub: base64.StdEncoding.EncodeToString(pub)})
	req := []byte(`{"op":"site.remove","site":"shop"}`)
	good := sign(priv, testNode, "n1", "job-00000001", req)

	cases := map[string]struct {
		a   Approval
		job string
		req []byte
	}{
		"other request":     {good, "job-00000001", []byte(`{"op":"site.remove","site":"blog"}`)},
		"other job":         {good, "job-00000002", req},
		"other nonce":       {Approval{Key: good.Key, Nonce: "n2", Sig: good.Sig}, "job-00000001", req},
		"made for a node":   {sign(priv, "node-9999-zzzz", "n1", "job-00000001", req), "job-00000001", req},
		"untrusted key":     {sign(otherPriv, testNode, "n1", "job-00000001", req), "job-00000001", req},
		"key id swapped":    {Approval{Key: KeyID(other), Nonce: "n1", Sig: good.Sig}, "job-00000001", req},
		"malformed sig":     {Approval{Key: good.Key, Nonce: "n1", Sig: "!!"}, "job-00000001", req},
		"short sig":         {Approval{Key: good.Key, Nonce: "n1", Sig: base64.StdEncoding.EncodeToString([]byte("x"))}, "job-00000001", req},
		"request reordered": {good, "job-00000001", []byte(`{"site":"shop","op":"site.remove"}`)},
	}
	for name, c := range cases {
		if _, err := tr.Verify(c.a, c.job, c.req); !errors.Is(err, ErrDenied) {
			t.Errorf("%s: err=%v", name, err)
		}
	}
	var none *Trust
	if _, err := none.Verify(good, "job-00000001", req); !errors.Is(err, ErrDenied) {
		t.Errorf("no trust: %v", err)
	}
}

func TestTheMessageCannotBeShiftedBetweenParts(t *testing.T) {
	req := []byte("{}")
	if string(Message("ab", "c", "job", req)) == string(Message("a", "bc", "job", req)) {
		t.Error("two different sets of parts give the same message")
	}
}

func TestATrustFileIsChecked(t *testing.T) {
	pub, _ := newKey(t)
	k := base64.StdEncoding.EncodeToString(pub)
	for name, raw := range map[string]string{
		"not json":      `x`,
		"version":       `{"version":2,"node":"` + testNode + `","keys":[{"role":"owner","pub":"` + k + `"}]}`,
		"bad node":      `{"version":1,"node":"-x","keys":[{"role":"owner","pub":"` + k + `"}]}`,
		"no key":        `{"version":1,"node":"` + testNode + `","keys":[]}`,
		"unknown role":  `{"version":1,"node":"` + testNode + `","keys":[{"role":"operator","pub":"` + k + `"}]}`,
		"short key":     `{"version":1,"node":"` + testNode + `","keys":[{"role":"owner","pub":"AAAA"}]}`,
		"unknown field": `{"version":1,"node":"` + testNode + `","keys":[{"role":"owner","pub":"` + k + `"}],"allow_all":true}`,
	} {
		if _, err := ParseTrust([]byte(raw)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestANonceWorksOnceAndOnlyInTime(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	n := &Nonces{TTL: time.Minute, Now: func() time.Time { return now }}
	a, err := n.New()
	if err != nil {
		t.Fatal(err)
	}
	if !n.Take(a) {
		t.Fatal("a fresh nonce must be taken")
	}
	if n.Take(a) {
		t.Error("a nonce must work once")
	}
	b, _ := n.New()
	now = now.Add(time.Minute)
	if n.Take(b) {
		t.Error("an expired nonce must be refused")
	}
	if n.Take("never-handed-out") {
		t.Error("an unknown nonce must be refused")
	}
}

func TestNoncesAreBounded(t *testing.T) {
	n := &Nonces{Max: 3}
	for i := 0; i < 3; i++ {
		if _, err := n.New(); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := n.New(); err == nil {
		t.Error("more nonces than Max must be refused")
	}
}
