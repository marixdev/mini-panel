package web

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

// The Android app is published at marixdev/mpn-mail-android. Each release names its APK after its version
// (mpn-mail-android-1.0.2.apk), so there is no fixed download address: the panel asks GitHub which file the newest release has.
const (
	mailAppRepo     = "marixdev/mpn-mail-android"
	mailAppReleases = "https://github.com/" + mailAppRepo + "/releases/latest"
	mailAppDownload = "https://github.com/" + mailAppRepo + "/releases/download/"
)

// mailAppAsset is the APK of a release: mpn-mail-android-<version>.apk, or mpn-mail-android.apk of the first releases.
var mailAppAsset = regexp.MustCompile(`^mpn-mail-android(-[0-9][0-9A-Za-z.+-]{0,40})?\.apk$`)

// mailAppLink remembers the download address of the newest APK. A found address is kept for six hours, a failure for ten
// minutes, so the Email page asks GitHub (60 unauthenticated calls an hour) at most a few times a day.
type mailAppLink struct {
	mu      sync.Mutex
	url     string
	until   time.Time
	fetch   func(ctx context.Context) (string, error) // nil asks GitHub; tests set it
	clock   func() time.Time
	timeout time.Duration
}

var mailApp = &mailAppLink{timeout: 3 * time.Second}

// URL is the direct download address of the newest APK, or the page of the newest release when it is not known.
func (l *mailAppLink) URL(ctx context.Context) string {
	now := time.Now
	if l.clock != nil {
		now = l.clock
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if now().Before(l.until) {
		if l.url != "" {
			return l.url
		}
		return mailAppReleases
	}
	fetch := l.fetch
	if fetch == nil {
		fetch = latestMailAppAPK
	}
	ctx, cancel := context.WithTimeout(ctx, l.timeout)
	defer cancel()
	if u, err := fetch(ctx); err == nil && u != "" {
		l.url, l.until = u, now().Add(6*time.Hour)
		return u
	}
	l.until = now().Add(10 * time.Minute) // the last good address, if any, stays in use
	if l.url != "" {
		return l.url
	}
	return mailAppReleases
}

// latestMailAppAPK reads the assets of the newest release from the GitHub API and returns the address of its APK. Only an
// address below the repository's own download path is accepted.
func latestMailAppAPK(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://api.github.com/repos/"+mailAppRepo+"/releases/latest", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", &mailAppError{resp.Status}
	}
	return pickMailAppAPK(io.LimitReader(resp.Body, 1<<20))
}

// pickMailAppAPK finds the APK among the assets of a release, as GitHub describes it in JSON.
func pickMailAppAPK(r io.Reader) (string, error) {
	var rel struct {
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(r).Decode(&rel); err != nil {
		return "", err
	}
	for _, a := range rel.Assets {
		if mailAppAsset.MatchString(a.Name) && strings.HasPrefix(a.URL, mailAppDownload) && strings.HasSuffix(a.URL, "/"+a.Name) &&
			!strings.ContainsAny(a.URL, "\"'<> ") {
			return a.URL, nil
		}
	}
	return "", &mailAppError{"no APK in the latest release"}
}

type mailAppError struct{ msg string }

func (e *mailAppError) Error() string { return "mpn-mail-android: " + e.msg }
