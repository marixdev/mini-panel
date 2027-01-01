package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBrowserNotices(t *testing.T) {
	handler := browserNotices(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/html" {
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(403)
			_, _ = w.Write([]byte("<p>Existing page</p>"))
			return
		}
		http.Error(w, "bad <script> @BACKURL@", 403)
	}))
	for _, tc := range []struct {
		path, accept, dest string
		themed             bool
	}{
		{"/sites/test", "text/html", "document", true},
		{"/sites/test", "text/html", "", true},
		{"/sites/test", "text/html", "empty", false},
		{"/sites/test", "application/json", "", false},
		{"/sites/test", "text/event-stream", "", false},
		{"/_pma/ticket", "text/html", "document", false},
		{"/_adminer/ticket", "text/html", "document", false},
		{"/_notify/report", "text/html", "document", false},
		{"/api/test", "text/html", "document", false},
		{"/static/test", "text/html", "document", false},
	} {
		r := httptest.NewRequest("GET", tc.path, nil)
		r.Header.Set("Accept", tc.accept)
		r.Header.Set("Sec-Fetch-Dest", tc.dest)
		r.Header.Set("Accept-Language", "vi")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != 403 {
			t.Fatalf("%+v: status = %d", tc, w.Code)
		}
		if tc.themed {
			if !strings.HasPrefix(w.Header().Get("Content-Type"), "text/html") ||
				!strings.Contains(w.Body.String(), "Không thể hoàn tất yêu cầu") ||
				!strings.Contains(w.Body.String(), "bad &lt;script&gt; @BACKURL@") ||
				!strings.Contains(w.Body.String(), "HTTP 403") ||
				w.Header().Get("Referrer-Policy") != "no-referrer" {
				t.Fatalf("%+v: unexpected notice", tc)
			}
		} else if w.Body.String() != "bad <script> @BACKURL@\n" {
			t.Fatalf("%+v: protocol changed", tc)
		}
	}
	r := httptest.NewRequest("GET", "/html", nil)
	r.Header.Set("Accept", "text/html")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != 403 || w.Body.String() != "<p>Existing page</p>" {
		t.Fatal("existing themed errors must not be replaced")
	}
}
