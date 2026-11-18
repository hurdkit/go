// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build hurd

package unix

import "syscall"

// GetRandomFlag is a flag supported by the getrandom libc call.
type GetRandomFlag uintptr

// GetRandom fills p with entropy from libc's getrandom (present in
// Hurd glibc, GOHURD.md E12), mirroring the Linux wrapper.
func GetRandom(p []byte, flags GetRandomFlag) (n int, err error) {
	return syscall.GetRandom(p, int(flags))
}
