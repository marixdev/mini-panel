package web

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestPickMailAppAPK(t *testing.T) {
	for _, c := range []struct{ json, want string }{
		{`{"assets":[{"name":"SHA256SUMS","browser_download_url":"https://github.com/marixdev/mpn-mail-android/releases/download/v1.0.2/SHA256SUMS"},
			{"name":"mpn-mail-android-1.0.2.apk","browser_download_url":"https://github.com/marixdev/mpn-mail-android/releases/download/v1.0.2/mpn-mail-android-1.0.2.apk"}]}`,
			"https://github.com/marixdev/mpn-mail-android/releases/download/v1.0.2/mpn-mail-android-1.0.2.apk"},
		{`{"assets":[{"name":"mpn-mail-android.apk","browser_download_url":"https://github.com/marixdev/mpn-mail-android/releases/download/v1.0.1/mpn-mail-android.apk"}]}`,
			"https://github.com/marixdev/mpn-mail-android/releases/download/v1.0.1/mpn-mail-android.apk"},
		// Another host, another repository, a name that is not the app, or a URL that does not end in the name are refused.
		{`{"assets":[{"name":"mpn-mail-android-1.0.2.apk","browser_download_url":"https://evil.example/mpn-mail-android-1.0.2.apk"}]}`, ""},
		{`{"assets":[{"name":"mpn-mail-android-1.0.2.apk","browser_download_url":"https://github.com/other/repo/releases/download/v1/mpn-mail-android-1.0.2.apk"}]}`, ""},
		{`{"assets":[{"name":"app.apk","browser_download_url":"https://github.com/marixdev/mpn-mail-android/releases/download/v1/app.apk"}]}`, ""},
		{`{"assets":[{"name":"mpn-mail-android-1.apk","browser_download_url":"https://github.com/marixdev/mpn-mail-android/releases/download/v1/other.apk"}]}`, ""},
		{`not json`, ""},
	} {
		got, err := pickMailAppAPK(strings.NewReader(c.json))
		if got != c.want || (c.want == "") != (err != nil) {
			t.Errorf("%s: got %q, %v; want %q", c.json, got, err, c.want)
		}
	}
}

func TestMailAppLinkCaches(t *testing.T) {
	now := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	calls, answer, fail := 0, "https://github.com/marixdev/mpn-mail-android/releases/download/v1.0.2/mpn-mail-android-1.0.2.apk", false
	l := &mailAppLink{timeout: time.Second, clock: func() time.Time { return now }, fetch: func(context.Context) (string, error) {
		calls++
		if fail {
			return "", errors.New("offline")
		}
		return answer, nil
	}}
	ctx := context.Background()
	fail = true
	if u := l.URL(ctx); u != mailAppReleases || calls != 1 {
		t.Fatalf("offline at first: %q after %d calls", u, calls)
	}
	if l.URL(ctx); calls != 1 {
		t.Fatal("a failure is asked again within ten minutes")
	}
	now = now.Add(11 * time.Minute)
	fail = false
	if u := l.URL(ctx); u != answer || calls != 2 {
		t.Fatalf("got %q after %d calls", u, calls)
	}
	now = now.Add(5 * time.Hour)
	if l.URL(ctx); calls != 2 {
		t.Fatal("a found address is asked again within six hours")
	}
	now = now.Add(2 * time.Hour)
	fail = true
	if u := l.URL(ctx); u != answer || calls != 3 {
		t.Fatalf("a failure after a success should keep the old address: %q after %d calls", u, calls)
	}
}
