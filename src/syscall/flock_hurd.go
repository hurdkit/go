// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build hurd

package syscall

import "unsafe"

// FcntlFlock performs a fcntl syscall for the [F_GETLK], [F_SETLK] or
// [F_SETLKW] command.
func FcntlFlock(fd uintptr, cmd int, lk *Flock_t) error {
	if r := libcFcntlPtr(fd, uintptr(cmd), uintptr(unsafe.Pointer(lk))); r < 0 {
		return Errno(-r)
	}
	return nil
}
