// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build unix && !hurd

package syscall

// errnostr returns the message for errno e, or "" if e has no message.
// The generic form indexes the errors table by value, which only works
// while errno values are small enough to bound an array.
func errnostr(e Errno) string {
	if 0 <= int(e) && int(e) < len(errors) {
		return errors[e]
	}
	return ""
}
