// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build hurd

package os

// Hurd stat has no st_dev; file identity is (st_fsid, st_ino, st_gen).
func sameFile(fs1, fs2 *fileStat) bool {
	return fs1.sys.Fsid == fs2.sys.Fsid && fs1.sys.Ino == fs2.sys.Ino && fs1.sys.Gen == fs2.sys.Gen
}
