package fleet

import (
	"errors"
	"fmt"
	"strings"

	"mpn/internal/minisig"
)

// CheckRelease reads the line of asset from SHA256SUMS once its signature is checked with key. The trusted comment names the
// version ("mpn 1.2.0"), so an old signed release cannot be passed off as another.
func CheckRelease(key string, sums, sig []byte, asset string) (Release, error) {
	k, err := minisig.ParsePublicKey(key)
	if err != nil {
		return Release{}, err
	}
	s, err := minisig.ParseSignature(string(sig))
	if err != nil {
		return Release{}, err
	}
	if err := minisig.Verify(k, sums, s); err != nil {
		return Release{}, fmt.Errorf("SHA256SUMS is not signed with the release key: %w", err)
	}
	f := strings.Fields(s.TrustedComment)
	if len(f) != 2 || f[0] != "mpn" || !versionRe.MatchString(f[1]) {
		return Release{}, fmt.Errorf("the signature does not name a version of mpn (%q)", s.TrustedComment)
	}
	for _, line := range strings.Split(string(sums), "\n") {
		p := strings.Fields(line)
		if len(p) == 2 && strings.TrimPrefix(p[1], "*") == asset && sumRe.MatchString(strings.ToLower(p[0])) {
			return Release{Version: f[1], Asset: asset, SHA256: strings.ToLower(p[0])}, nil
		}
	}
	return Release{}, errors.New("SHA256SUMS has no line for " + asset)
}
