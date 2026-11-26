// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !hurd

package os

func hurdMkdirPath(name string) (resolved string, handled bool, err error) {
	return name, false, nil
}

func hurdRemove(name string) (handled bool, err error) {
	return false, nil
}

func hurdRename(oldname, newname string) (handled bool, err error) {
	return false, nil
}
