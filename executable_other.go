//go:build !linux && !darwin

package main

// Windows does not use POSIX execute bits.
func checkExecutable(string) error { return nil }
