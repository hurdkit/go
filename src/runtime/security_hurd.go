// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build hurd

package runtime

// Hurd glibc does not export issetugid (verified with nm on libc.so.0.3),
// and security_issetugid.go's build tag excludes this GOOS. Answer
// "not secure mode" for v1; refine if setuid semantics are ever needed
// (GOHURD.md status log).
func initSecureMode() {
}

func isSecureMode() bool {
	return false
}
