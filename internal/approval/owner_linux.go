package approval

import (
	"errors"
	"os"
	"syscall"
)

// CheckRootFile refuses a file that does not belong to root or that a group or other users can write to.
func CheckRootFile(f *os.File) error {
	fi, err := f.Stat()
	if err != nil {
		return err
	}
	if !fi.Mode().IsRegular() {
		return errors.New("is not a regular file")
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok || st.Uid != 0 {
		return errors.New("must belong to root")
	}
	if fi.Mode().Perm()&0o022 != 0 {
		return errors.New("must not be writable by group or others")
	}
	return nil
}
