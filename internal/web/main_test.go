package web

import (
	"context"
	"os"
	"testing"
)

// The tests of this package look for the Vietnamese text, which was the default language when most of them were written. Text made
// outside a request is drawn in Vietnamese here, and do() asks for Vietnamese the way a browser does.
func TestMain(m *testing.M) {
	globalLanguage = "vi"
	// The Email page asks GitHub for the newest Android APK; tests never reach the network.
	mailApp.fetch = func(context.Context) (string, error) {
		return "https://github.com/marixdev/mpn-mail-android/releases/download/v9.9.9/mpn-mail-android-9.9.9.apk", nil
	}
	os.Exit(m.Run())
}
