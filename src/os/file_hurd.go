// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build hurd

package os

import (
	"syscall"
)

const hurdMaxSymlinks = 40

func hurdHasTrailingSlash(path string) bool {
	return len(path) > 0 && path[len(path)-1] == '/'
}

func hurdTrimTrailingSlashes(path string) string {
	end := len(path)
	for end > 0 && path[end-1] == '/' {
		end--
	}
	if end == 0 && path != "" {
		return "/"
	}
	return path[:end]
}

// hurdResolveSymlinkTarget resolves target relative to the directory which
// contains path. The parent is deliberately not cleaned: resolving "link/.."
// must apply ".." to the link target's directory, not to the link's parent.
func hurdResolveSymlinkTarget(path, target string) string {
	if len(target) > 0 && target[0] == '/' {
		return target
	}
	slash := -1
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' {
			slash = i
			break
		}
	}
	if slash < 0 {
		return target
	}
	parent := path[:slash]
	if parent == "" {
		if path[0] == '/' {
			return "/" + target
		}
		return target
	}
	return parent + "/" + target
}

// hurdResolveTrailingSlash resolves a final symlink in a path which ends in
// slashes. Hurd's libc keeps those slashes in the final component, while
// POSIX path resolution requires the final target to be a directory.
func hurdResolveTrailingSlash(path string, allowMissing bool) (resolved string, fi FileInfo, followed bool, err error) {
	resolved = hurdTrimTrailingSlashes(path)
	for symlinks := 0; ; symlinks++ {
		if symlinks >= hurdMaxSymlinks {
			err = syscall.ELOOP
			return
		}

		fi, err = Lstat(resolved)
		if err != nil {
			if allowMissing && IsNotExist(err) {
				fi = nil
				err = nil
				return
			}
			err = underlyingError(err)
			return
		}
		if fi.Mode()&ModeSymlink == 0 {
			if !fi.IsDir() {
				err = syscall.ENOTDIR
			}
			return
		}

		followed = true
		var target string
		target, err = Readlink(resolved)
		if err != nil {
			err = underlyingError(err)
			return
		}
		if target == "" {
			err = syscall.ENOENT
			return
		}
		resolved = hurdTrimTrailingSlashes(hurdResolveSymlinkTarget(resolved, target))
	}
}

func hurdMkdirPath(name string) (resolved string, handled bool, err error) {
	if !hurdHasTrailingSlash(name) {
		return name, false, nil
	}
	resolved, _, _, err = hurdResolveTrailingSlash(name, true)
	if err != nil {
		return "", true, err
	}
	return resolved, true, nil
}

func hurdRemove(name string) (handled bool, err error) {
	if !hurdHasTrailingSlash(name) {
		return false, nil
	}
	resolved, _, _, err := hurdResolveTrailingSlash(name, false)
	if err != nil {
		return true, err
	}
	err = ignoringEINTR(func() error {
		return syscall.Rmdir(resolved)
	})
	return true, err
}

func hurdRename(oldname, newname string) (handled bool, err error) {
	oldSlash := hurdHasTrailingSlash(oldname)
	newSlash := hurdHasTrailingSlash(newname)
	if !oldSlash && !newSlash {
		return false, nil
	}

	oldPath := oldname
	newPath := newname
	if oldSlash {
		oldPath, _, _, err = hurdResolveTrailingSlash(oldname, false)
		if err != nil {
			return true, err
		}
	}

	if newSlash {
		newPath, _, _, err = hurdResolveTrailingSlash(newname, true)
		if err != nil {
			return true, err
		}

		ofi, statErr := Lstat(oldPath)
		if statErr != nil {
			return true, underlyingError(statErr)
		}
		if !ofi.IsDir() {
			return true, syscall.ENOTDIR
		}
	}

	// os.Rename refuses to replace an existing directory.  A trailing slash
	// in the destination resolves the final symlink, so the check must use
	// the resolved path rather than the link itself.
	fi, statErr := Lstat(newPath)
	if statErr == nil && fi.IsDir() {
		ofi, statErr := Lstat(oldPath)
		if statErr != nil {
			return true, underlyingError(statErr)
		}
		if newPath == oldPath || !SameFile(fi, ofi) {
			return true, syscall.EEXIST
		}
	}

	err = ignoringEINTR(func() error {
		return syscall.Rename(oldPath, newPath)
	})
	return true, err
}
