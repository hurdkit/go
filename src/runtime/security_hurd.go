// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build hurd

package runtime

// secureMode is only ever mutated in schedinit, so we don't need to worry
// about synchronization primitives.
var secureMode bool

// Hurd glibc does not export issetugid (verified with nm on libc.so.0.3),
// and security_issetugid.go's build tag excludes this GOOS, so detect the
// privileged-exec case the POSIX way, like security_aix.go: Hurd's exec
// server runs a setuid binary with a uid that differs from its euid.
func initSecureMode() {
	secureMode = !(getuid() == geteuid() && getgid() == getegid())
}

func isSecureMode() bool {
	return secureMode
}
