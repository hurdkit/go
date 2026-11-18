// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build hurd

package os

import "syscall"

// executable returns the path of the running binary. Hurd glibc has no
// /proc/self/exe and no sysctl, so the path is not discoverable yet;
// report ENOSYS until a proc-server-backed lookup is wired in.
func executable() (string, error) {
	return "", syscall.ENOSYS
}
