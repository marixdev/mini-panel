//go:build !linux

package approval

import (
	"errors"
	"os"
)

// CheckRootFile only checks that the file is a regular file; ownership is checked on Linux, the only system the helper runs on.
func CheckRootFile(f *os.File) error {
	fi, err := f.Stat()
	if err != nil {
		return err
	}
	if !fi.Mode().IsRegular() {
		return errors.New("is not a regular file")
	}
	return nil
}
