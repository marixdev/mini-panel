package cloudsync

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"

	"mpn/internal/backup"
)

// Verified says whether the copy of one backup in the storage is complete: the folder holds MANIFEST and every file that the
// local backup has, with matching sizes AND byte digests. A listing alone
// cannot establish recoverability; re-download one file at a time before local deletion.
func Verified(ctx context.Context, r Remote, siteName, stamp string, dirOf func(stamp string) string) (bool, error) {
	if !backup.ValidStamp(stamp) {
		return false, fmt.Errorf("invalid backup name %q", stamp)
	}
	names, err := filesOf(dirOf(stamp))
	if err != nil {
		return false, err
	}
	inside, err := r.List(ctx, siteName+"/"+stamp)
	if err != nil {
		return false, err
	}
	have := map[string]int64{}
	for _, e := range inside {
		if !e.Dir {
			have[e.Name] = e.Size
		}
	}
	for _, n := range names {
		fi, err := os.Stat(dirOf(stamp) + "/" + n)
		if err != nil {
			return false, err
		}
		size, ok := have[n]
		if !ok || size != fi.Size() {
			return false, nil
		}
	}
	// A provider may return the right size for corrupted content. Compare
	// every file, including the signed manifest, without buffering it in RAM.
	tmp, err := os.MkdirTemp(dirOf(stamp), ".verify-")
	if err != nil {
		return false, err
	}
	defer os.RemoveAll(tmp)
	for _, n := range names {
		p := filepath.Join(tmp, n)
		if err := r.Download(ctx, siteName+"/"+stamp+"/"+n, p); err != nil {
			return false, err
		}
		want, err := digest(filepath.Join(dirOf(stamp), n))
		if err != nil {
			return false, err
		}
		got, err := digest(p)
		if err != nil {
			return false, err
		}
		if want != got {
			return false, nil
		}
		if err := os.Remove(p); err != nil {
			return false, err
		}
	}
	return true, nil
}

func digest(path string) ([sha256.Size]byte, error) {
	var sum [sha256.Size]byte
	f, err := os.Open(path)
	if err != nil {
		return sum, err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return sum, err
	}
	copy(sum[:], h.Sum(nil))
	return sum, nil
}

// LocalExpired returns the local backups that may be deleted when only the newest `local` of them stay on the server. A backup
// beyond that number goes only if verified says its copy in the storage is complete, so the one copy that exists is never
// deleted. The newest `local` backups are never returned, and nothing is returned when local is not below the number kept.
func LocalExpired(complete []string, local, keep int, verified func(stamp string) bool) []string {
	if local < 0 || local >= keep {
		return nil
	}
	sorted := append([]string(nil), complete...)
	sort.Sort(sort.Reverse(sort.StringSlice(sorted)))
	if len(sorted) <= local {
		return nil
	}
	var out []string
	for _, stamp := range sorted[local:] {
		if verified(stamp) {
			out = append(out, stamp)
		}
	}
	sort.Strings(out)
	return out
}
