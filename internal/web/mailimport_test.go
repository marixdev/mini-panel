package web

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"mpn/internal/mail"
)

func TestMailboxImportScopesTheEntireFileAndGeneratesPasswords(t *testing.T) {
	h, f, c, csrf := setupWith(t, siteMailAnswers(false), nil)
	body := do(h, "GET", "/sites/shop/email", nil, cookie(c)).Body.String()
	password := regexp.MustCompile(`id="box-pass-example.com"[^>]+value="([A-Z2-7]{26})"`).FindStringSubmatch(body)
	if len(password) != 2 {
		t.Fatal("mailbox form did not suggest a strong password")
	}
	submit := func(csv string) *httptest.ResponseRecorder {
		t.Helper()
		var buf bytes.Buffer
		form := multipart.NewWriter(&buf)
		if err := form.WriteField("csrf", csrf); err != nil {
			t.Fatal(err)
		}
		if err := form.WriteField("domain", "example.com"); err != nil {
			t.Fatal(err)
		}
		file, err := form.CreateFormFile("import", "mail.csv")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write([]byte(csv)); err != nil {
			t.Fatal(err)
		}
		if err := form.Close(); err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, "http://localhost/sites/shop/email/box/import", &buf)
		req.Header.Set("Content-Type", form.FormDataContentType())
		req.Header.Set("Origin", "http://localhost")
		req.AddCookie(c)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w
	}
	submit("alice\nother@unrelated.com\n")
	if _, ok := lastOp(f, "mail.boxadd"); ok {
		t.Fatal("a file with a foreign domain was partially imported")
	}
	w := submit("alice,,25\n")
	if w.Code != http.StatusSeeOther {
		t.Fatalf("import: HTTP %d", w.Code)
	}
	row, ok := lastOp(f, "mail.boxadd")
	if !ok || row.MailAddress != "alice@example.com" || row.MailQuota != 25 || mail.ValidPassword(row.MailPassword) != nil {
		t.Fatal("valid row did not provision the mailbox")
	}
}
