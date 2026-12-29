//go:build !darwin

package takeover

import "syscall"

// Become makes this process the program; it returns only when that failed.
func Become(program string, args, env []string) error { return syscall.Exec(program, args, env) }
