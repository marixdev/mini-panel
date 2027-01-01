package web

import (
	"os"
	"strings"
	"testing"
)

func TestAlpineNoticesAreContextual(t *testing.T) {
	for path, key := range map[string]string{
		"templates/sitenew.html":  "alpine.site.local",
		"templates/overview.html": "alpine.ssh.local",
		"templates/site.html":     "alpine.backup.note",
		"templates/ssl.html":      "alpine.ssl.local",
	} {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), "Alpine preview:") || strings.Contains(string(b), "Experimental Alpine:") || !strings.Contains(string(b), key) {
			t.Errorf("%s: expected a contextual, translated limitation instead of a preview banner", path)
		}
	}
}
