package fleet

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"io"
	"regexp"
)

var idRe = regexp.MustCompile(`^[A-Za-z0-9-]{8,64}$`)

// NewID is a random id of 32 hex digits for machines, jobs and messages.
func NewID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic("no random numbers: " + err.Error())
	}
	return hex.EncodeToString(b)
}

func bytesReader(b []byte) io.Reader { return bytes.NewReader(b) }
