package fleet

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"time"
)

// The hub has a certificate authority of its own, used for nothing but the certificates of its machines. A machine makes its key and
// sends a request; the certificate names the machine in its URI (mpn-node://<id>), and the hub takes the identity of a connection
// from there, never from what the machine says.

// CertValid is how long a machine certificate lasts; RenewBefore is when the agent asks for a new one.
const (
	CertValid   = 90 * 24 * time.Hour
	RenewBefore = 30 * 24 * time.Hour
	caValid     = 10 * 365 * 24 * time.Hour
	nodeScheme  = "mpn-node"
)

// CA is the authority of a hub.
type CA struct {
	Cert *x509.Certificate
	Key  *ecdsa.PrivateKey
}

// NewCA makes the authority of a new hub.
func NewCA(hubID string) (*CA, []byte, []byte, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, nil, err
	}
	tmpl := &x509.Certificate{
		SerialNumber:          serial(),
		Subject:               pkix.Name{CommonName: "Mini Panel hub CA " + hubID},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(caValid),
		IsCA:                  true,
		BasicConstraintsValid: true,
		MaxPathLenZero:        true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return nil, nil, nil, err
	}
	cert, _ := x509.ParseCertificate(der)
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return nil, nil, nil, err
	}
	return &CA{cert, key}, pemOf("CERTIFICATE", der), pemOf("EC PRIVATE KEY", keyDER), nil
}

// LoadCA reads the authority from its PEM files.
func LoadCA(certPEM, keyPEM []byte) (*CA, error) {
	cert, err := ParseCert(certPEM)
	if err != nil {
		return nil, err
	}
	blk, _ := pem.Decode(keyPEM)
	if blk == nil {
		return nil, errors.New("no key in the CA key file")
	}
	key, err := x509.ParseECPrivateKey(blk.Bytes)
	if err != nil {
		return nil, err
	}
	if !cert.IsCA {
		return nil, errors.New("the CA certificate is not an authority")
	}
	return &CA{cert, key}, nil
}

// NewNodeKey makes the key of a machine and its certificate request.
func NewNodeKey(node string) (keyPEM, csrPEM []byte, err error) {
	if !ValidNode(node) {
		return nil, nil, errors.New("invalid machine id")
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	csr, err := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{Subject: pkix.Name{CommonName: node}}, key)
	if err != nil {
		return nil, nil, err
	}
	der, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return nil, nil, err
	}
	return pemOf("EC PRIVATE KEY", der), pemOf("CERTIFICATE REQUEST", csr), nil
}

// Issue signs a machine's request. The machine id comes from the hub's own record (the enrollment), not from the request: a request
// that names another machine is refused.
func (ca *CA) Issue(csrPEM []byte, node string) ([]byte, *x509.Certificate, error) {
	if !ValidNode(node) {
		return nil, nil, errors.New("invalid machine id")
	}
	blk, _ := pem.Decode(csrPEM)
	if blk == nil || blk.Type != "CERTIFICATE REQUEST" {
		return nil, nil, errors.New("no certificate request")
	}
	csr, err := x509.ParseCertificateRequest(blk.Bytes)
	if err != nil {
		return nil, nil, err
	}
	if err := csr.CheckSignature(); err != nil {
		return nil, nil, err
	}
	if csr.Subject.CommonName != node {
		return nil, nil, fmt.Errorf("the request names %q, not %q", csr.Subject.CommonName, node)
	}
	if _, ok := csr.PublicKey.(*ecdsa.PublicKey); !ok {
		return nil, nil, errors.New("a machine key is ECDSA P-256")
	}
	now := time.Now()
	tmpl := &x509.Certificate{
		SerialNumber: serial(),
		Subject:      pkix.Name{CommonName: node},
		URIs:         []*url.URL{{Scheme: nodeScheme, Host: node}},
		NotBefore:    now.Add(-time.Hour),
		NotAfter:     now.Add(CertValid),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, ca.Cert, csr.PublicKey, ca.Key)
	if err != nil {
		return nil, nil, err
	}
	cert, _ := x509.ParseCertificate(der)
	return pemOf("CERTIFICATE", der), cert, nil
}

// NodeOf is the machine a verified certificate belongs to.
func NodeOf(c *x509.Certificate) (string, error) {
	if len(c.URIs) != 1 || c.URIs[0].Scheme != nodeScheme || !ValidNode(c.URIs[0].Host) || c.Subject.CommonName != c.URIs[0].Host {
		return "", errors.New("the certificate does not name a machine")
	}
	return c.URIs[0].Host, nil
}

// Serial is how a certificate is recorded and revoked.
func Serial(c *x509.Certificate) string { return c.SerialNumber.Text(16) }

// ServerTLS is the TLS of the hub's agent endpoint: its own certificate, and only clients with a certificate of its authority that
// is not revoked. revoked is asked on every handshake.
func (ca *CA) ServerTLS(serverCert tls.Certificate, revoked func(serial string) bool) *tls.Config {
	pool := x509.NewCertPool()
	pool.AddCert(ca.Cert)
	return &tls.Config{
		MinVersion:   tls.VersionTLS13,
		Certificates: []tls.Certificate{serverCert},
		ClientCAs:    pool,
		ClientAuth:   tls.VerifyClientCertIfGiven, // the enrollment request has no certificate yet; the WebSocket demands one
		VerifyConnection: func(cs tls.ConnectionState) error {
			if len(cs.PeerCertificates) == 0 {
				return nil
			}
			leaf := cs.PeerCertificates[0]
			if _, err := NodeOf(leaf); err != nil {
				return err
			}
			if revoked(Serial(leaf)) {
				return errors.New("the certificate of this machine was revoked")
			}
			return nil
		},
	}
}

// ClientTLS is the TLS of an agent: its own certificate (none while it enrolls), and the hub only when its key is the pinned one.
// No certificate authority is asked, so a certificate that is valid for the hub's name but not the hub's own is refused.
func ClientTLS(pin string, own *tls.Certificate) *tls.Config {
	cfg := &tls.Config{
		MinVersion:         tls.VersionTLS13,
		InsecureSkipVerify: true, // checked below against the pin, never against a CA
		VerifyConnection: func(cs tls.ConnectionState) error {
			if len(cs.PeerCertificates) == 0 || subtle.ConstantTimeCompare([]byte(PinOf(cs.PeerCertificates[0])), []byte(pin)) != 1 {
				return errors.New("the hub shows another key than the one this machine was given; join again if the hub was moved")
			}
			return nil
		},
	}
	if own != nil {
		cfg.Certificates = []tls.Certificate{*own}
	}
	return cfg
}

// PinOf is the SHA-256 of a certificate's public key, hex.
func PinOf(c *x509.Certificate) string {
	h := sha256.Sum256(c.RawSubjectPublicKeyInfo)
	return hex.EncodeToString(h[:])
}

// NewServerCert makes the self-signed certificate of the hub's agent endpoint. Agents trust its key by the pin, so it need not come
// from an authority.
func NewServerCert(names []string) (certPEM, keyPEM []byte, err error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	tmpl := &x509.Certificate{
		SerialNumber: serial(),
		Subject:      pkix.Name{CommonName: "Mini Panel hub"},
		DNSNames:     names,
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(caValid),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return nil, nil, err
	}
	kd, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return nil, nil, err
	}
	return pemOf("CERTIFICATE", der), pemOf("EC PRIVATE KEY", kd), nil
}

// ParseCert reads the first certificate of a PEM text.
func ParseCert(b []byte) (*x509.Certificate, error) {
	blk, _ := pem.Decode(b)
	if blk == nil || blk.Type != "CERTIFICATE" {
		return nil, errors.New("no certificate")
	}
	return x509.ParseCertificate(blk.Bytes)
}

func pemOf(kind string, der []byte) []byte {
	return pem.EncodeToMemory(&pem.Block{Type: kind, Bytes: der})
}

func serial() *big.Int {
	n, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 127))
	if err != nil {
		panic("no random numbers: " + err.Error())
	}
	return n
}
