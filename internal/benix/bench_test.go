package benix

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func TestPublishSendsSelectedReportOnly(t *testing.T) {
	const raw = `{"schema":2,"metrics":[{"group":"cpu","value":42}]}`
	const id = "0123456789abcdef0123456789abcdef"
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/reports" ||
			err != nil || string(body) != `{"report":`+raw+`}` {
			t.Errorf("unexpected request: %s %s %s %v", r.Method, r.URL.Path, body, err)
		}
		w.WriteHeader(http.StatusCreated)
		io.WriteString(w, `{"id":"`+id+`"}`)
	}))
	defer s.Close()
	_, port, err := net.SplitHostPort(s.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	p, err := strconv.Atoi(port)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Publish(context.Background(), p, []byte(raw))
	if err != nil || got != id {
		t.Fatalf("result %q, error %v", got, err)
	}
}
