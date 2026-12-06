// Package staticdeploy stages static builds before switching the served tree.
package staticdeploy

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Limits bound both compressed uploads and disk usage during extraction.
type Limits struct {
	UploadBytes, ExtractedBytes int64
	Files                       int
}

// Stage extracts a complete build into a fresh directory, and returns its
// verified digest. The caller owns staging and removes it on any error.
func Stage(upload io.Reader, staging, expected string, limits Limits) (string, error) {
	sum, err := hex.DecodeString(expected)
	if err != nil || len(sum) != sha256.Size || limits.UploadBytes <= 0 || limits.ExtractedBytes <= 0 || limits.Files <= 0 {
		return "", errors.New("invalid upload digest or limits")
	}
	f, err := os.CreateTemp(filepath.Dir(staging), ".upload-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	hash := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, hash), io.LimitReader(upload, limits.UploadBytes+1))
	if err != nil {
		return "", err
	}
	if n > limits.UploadBytes {
		return "", errors.New("upload exceeds size limit")
	}
	digest := hex.EncodeToString(hash.Sum(nil))
	if !strings.EqualFold(digest, expected) {
		return "", errors.New("upload digest mismatch")
	}
	z, err := zip.NewReader(f, n)
	if err != nil {
		return "", fmt.Errorf("open build archive: %w", err)
	}
	if len(z.File) > limits.Files {
		return "", errors.New("archive contains too many entries")
	}
	remaining := limits.ExtractedBytes
	seen := make(map[string]struct{}, len(z.File))
	for _, entry := range z.File {
		name := strings.TrimSuffix(entry.Name, "/")
		if !fs.ValidPath(name) || name == "." || path.Clean(name) != name || strings.ContainsAny(name, "\\:\x00") {
			return "", fmt.Errorf("invalid archive path %q", entry.Name)
		}
		if _, duplicate := seen[name]; duplicate {
			return "", fmt.Errorf("duplicate archive path %q", name)
		}
		seen[name] = struct{}{}
		dest := filepath.Join(staging, filepath.FromSlash(name))
		if entry.Mode().IsDir() {
			if err := os.MkdirAll(dest, 0o755); err != nil {
				return "", err
			}
			continue
		}
		if !entry.Mode().IsRegular() || entry.UncompressedSize64 > uint64(remaining) {
			return "", fmt.Errorf("unsupported or oversized archive file %q", name)
		}
		n, err := extract(entry, dest, remaining)
		if err != nil {
			return "", fmt.Errorf("extract %q: %w", name, err)
		}
		remaining -= n
	}
	info, err := os.Stat(filepath.Join(staging, "index.html"))
	if err != nil || !info.Mode().IsRegular() {
		return "", errors.New("build is missing a root index.html")
	}
	return digest, nil
}

func extract(entry *zip.File, dest string, limit int64) (int64, error) {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return 0, err
	}
	src, err := entry.Open()
	if err != nil {
		return 0, err
	}
	defer src.Close()
	out, err := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return 0, err
	}
	n, copyErr := io.Copy(out, io.LimitReader(src, limit+1))
	closeErr := out.Close()
	if n > limit {
		return n, errors.New("archive exceeds extraction limit")
	}
	return n, errors.Join(copyErr, closeErr)
}
