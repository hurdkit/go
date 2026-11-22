// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build hurd

package os

import "internal/stringslite"

// executable returns the path of the running binary.
//
// Hurd's proc server exposes the running executable as the /proc/self/exe
// symlink, so the Linux approach works. Unlike argv[0], the link cannot be
// forged by the caller, which os.Executable's callers rely on.
func executable() (string, error) {
	path, err := Readlink("/proc/self/exe")
	if err != nil {
		return "", err
	}
	// When the executable has been deleted then Readlink returns a
	// path appended with " (deleted)".
	return stringslite.TrimSuffix(path, " (deleted)"), nil
}
