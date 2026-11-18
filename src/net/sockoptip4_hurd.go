// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build hurd

package net

import "syscall"

// Hurd glibc has no IPv4 multicast socket options wired up in the
// cross toolchain headers used here; report ENOPROTOOPT until the
// options are verified against the guest (GOHURD.md section 4.4).
func setIPv4MulticastInterface(fd *netFD, ifi *Interface) error {
	return syscall.ENOPROTOOPT
}

func setIPv4MulticastLoopback(fd *netFD, v bool) error {
	return syscall.ENOPROTOOPT
}
