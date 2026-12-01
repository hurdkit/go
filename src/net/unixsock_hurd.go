// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build hurd

package net

// hurdUnixPathFromFileName extracts the socket path from the name of a
// file that carries a unix socket. Hurd's unix sockets do not report their
// bound path from getsockname, so the path has to come from the file name
// instead.
//
// The name is built by netFD.name as "<network>:<local>-><remote>"; only a
// listener has an empty remote part, and for a listener the local part is
// the path the socket is bound to.
func hurdUnixPathFromFileName(name string) string {
	const remoteSuffix = "->"
	if len(name) < len(remoteSuffix) || name[len(name)-len(remoteSuffix):] != remoteSuffix {
		return ""
	}
	local := name[:len(name)-len(remoteSuffix)]
	for i := 0; i < len(local); i++ {
		if local[i] == ':' {
			local = local[i+1:]
			break
		}
	}
	return local
}
