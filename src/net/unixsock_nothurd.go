// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !hurd

package net

// hurdUnixPathFromFileName returns the socket path carried by a file name.
// Only Hurd needs this: its unix sockets do not report their bound path
// from getsockname.
func hurdUnixPathFromFileName(name string) string {
	return ""
}
