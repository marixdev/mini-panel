package web

import (
	"strings"
	"testing"
)

func TestWhoisDialogRendersWithWebsiteHeader(t *testing.T) {
	h, _, c, _ := setupWith(t, sitePageAnswers(), nil)
	w := do(h, "GET", "/sites/blog", nil, cookie(c))
	body := w.Body.String()
	for _, want := range []string{`href="/sites/blog" aria-current="page"`, `data-dialog-open="website-whois"`, `data-whois-url="/sites/blog/whois"`} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q in website header", want)
		}
	}
	if strings.Contains(body, "tab.insights") {
		t.Error("insights label rendered as a translation key")
	}
}
