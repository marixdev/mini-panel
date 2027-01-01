package web

import (
	"net/http"
	"strings"

	"mpn/internal/notice"
)

// browserNotices upgrades only plain-text HTTP errors during document navigation. API clients, fetch/XHR, internal
// service endpoints, asset requests, WebSockets and event streams retain their original wire protocol.
func browserNotices(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		dest := r.Header.Get("Sec-Fetch-Dest")
		accept := strings.ToLower(r.Header.Get("Accept"))
		if r.Method == http.MethodHead || strings.HasPrefix(path, "/_") ||
			strings.HasPrefix(path, "/api/") || strings.HasPrefix(path, "/static/") ||
			r.Header.Get("Upgrade") != "" || strings.Contains(accept, "text/event-stream") ||
			(dest != "" && dest != "document" && dest != "iframe") ||
			(dest == "" && !strings.Contains(accept, "text/html")) {
			next.ServeHTTP(w, r)
			return
		}
		n := &noticeWriter{ResponseWriter: w, language: requestLanguage(r)}
		next.ServeHTTP(n, r)
		if n.pending {
			n.finish(http.StatusText(n.status))
		}
	})
}

// Only a plain-text error is delayed, until http.Error writes its message. Successful responses, redirects and
// existing HTML error pages are sent unchanged. No normal response body is buffered.
type noticeWriter struct {
	http.ResponseWriter
	language    string
	status      int
	pending     bool
	wroteNotice bool
	wroteHeader bool
}

func (w *noticeWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (w *noticeWriter) Flush() {
	if w.pending {
		w.finish(http.StatusText(w.status))
	}
	w.wroteHeader = true
	_ = http.NewResponseController(w.ResponseWriter).Flush()
}

func (w *noticeWriter) WriteHeader(status int) {
	if w.wroteHeader {
		return
	}
	if status >= 100 && status < 200 {
		w.ResponseWriter.WriteHeader(status)
		return
	}
	w.wroteHeader = true
	if status >= 400 && status <= 599 && strings.HasPrefix(w.Header().Get("Content-Type"), "text/plain") {
		w.status, w.pending = status, true
		return
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *noticeWriter) Write(p []byte) (int, error) {
	if w.pending {
		w.finish(strings.TrimSpace(string(p)))
		return len(p), nil
	}
	if w.wroteNotice {
		return len(p), nil
	}
	w.wroteHeader = true
	return w.ResponseWriter.Write(p)
}

func (w *noticeWriter) finish(message string) {
	w.pending, w.wroteNotice = false, true
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Content-Language", w.language)
	h.Add("Vary", "Accept")
	h.Add("Vary", "Sec-Fetch-Dest")
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Security-Policy", notice.Policy)
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Del("Content-Length")
	h.Del("Content-Disposition")
	// Never put a potentially verbose backend failure into this standalone document.
	if len(message) > 4096 {
		message = http.StatusText(w.status)
	}
	title, back := notice.Labels(w.language)
	w.ResponseWriter.WriteHeader(w.status)
	_, _ = w.ResponseWriter.Write([]byte(notice.Render(w.language, "", title, message, "/", back, w.status)))
}
