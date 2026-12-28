//go:build !linux

package main

import "errors"

func webOpenRC() error { return errors.New("OpenRC web launcher requires Linux") }
