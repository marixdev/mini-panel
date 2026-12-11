package acme

import (
	"context"
	"crypto/x509"
	"encoding/asn1"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// RenewalWindow asks the CA when the first certificate in chainPEM should be renewed (ACME Renewal Information, RFC 9773). The CA
// may move the window forward of the usual lifetime rule, for instance when it has to revoke certificates early. It returns an error
// when the CA offers no renewal information or does not answer; the caller then keeps to the number of days left.
func RenewalWindow(ctx context.Context, directory string, chainPEM []byte) (start, end time.Time, err error) {
	id, err := certID(chainPEM)
	if err != nil {
		return start, end, err
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	var dir struct {
		RenewalInfo string `json:"renewalInfo"`
	}
	if err = getJSON(ctx, directory, &dir); err != nil {
		return start, end, err
	}
	if dir.RenewalInfo == "" {
		return start, end, errors.New("the CA does not offer renewal information")
	}
	var info struct {
		SuggestedWindow struct {
			Start time.Time `json:"start"`
			End   time.Time `json:"end"`
		} `json:"suggestedWindow"`
	}
	if err = getJSON(ctx, strings.TrimRight(dir.RenewalInfo, "/")+"/"+id, &info); err != nil {
		return start, end, err
	}
	w := info.SuggestedWindow
	if w.Start.IsZero() || w.End.Before(w.Start) {
		return start, end, errors.New("the CA sent no usable renewal window")
	}
	return w.Start, w.End, nil
}

// ShouldRenew reports whether the certificate is due: it expires within the given days, or the CA's renewal window has begun. The
// second value says why when the answer is yes. A CA that gives no renewal information leaves the decision to the days.
func ShouldRenew(ctx context.Context, directory string, chainPEM []byte, now time.Time, within int) (bool, string) {
	if days, err := DaysLeft(chainPEM, now); err == nil && days <= within {
		return true, fmt.Sprintf("%d days left", days)
	}
	if start, _, err := RenewalWindow(ctx, directory, chainPEM); err == nil && !now.Before(start) {
		return true, "the CA's renewal window has begun"
	}
	return false, ""
}

// certID is the identifier of RFC 9773 section 4.1: the authority key identifier and the serial number, each in base64url
// without padding, joined by a dot.
func certID(chainPEM []byte) (string, error) {
	block, _ := pem.Decode(chainPEM)
	if block == nil || block.Type != "CERTIFICATE" {
		return "", errors.New("no certificate found")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return "", err
	}
	if len(cert.AuthorityKeyId) == 0 {
		return "", errors.New("the certificate has no authority key identifier")
	}
	serial, err := asn1.Marshal(cert.SerialNumber)
	if err != nil || len(serial) < 3 {
		return "", errors.New("cannot encode the serial number")
	}
	// asn1.Marshal gives tag, length and the INTEGER bytes; the identifier wants the bytes alone, length short enough for one byte.
	n := int(serial[1])
	if n >= 0x80 || len(serial) != 2+n {
		return "", errors.New("unexpected serial number length")
	}
	enc := base64.RawURLEncoding
	return enc.EncodeToString(cert.AuthorityKeyId) + "." + enc.EncodeToString(serial[2:]), nil
}

func getJSON(ctx context.Context, url string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "mpn")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", url, resp.Status)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(v)
}
