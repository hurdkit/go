// Copyright 2022 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build hurd

package unix

import (
	"syscall"
	"unsafe"
)

func ioctl(fd int, req uint, arg uintptr) (err error) {
	return syscall.Ioctl(fd, req, arg)
}

func ioctlPtr(fd int, req uint, arg unsafe.Pointer) (err error) {
	return syscall.Ioctl(fd, req, uintptr(arg))
}

// GetRandom fills buf with entropy from libc's getrandom (present in
// Hurd glibc, GOHURD.md E12), mirroring the Linux x/sys wrapper.
func GetRandom(buf []byte, flags int) (n int, err error) {
	return syscall.GetRandom(buf, flags)
}

// Utsname mirrors struct utsname from <sys/utsname.h>: five
// _UTSNAME_LENGTH (1024) character arrays. Hurd sets
// _UTSNAME_DOMAIN_LENGTH to 0, so there is no domainname field.
type Utsname struct {
	Sysname  [1024]byte
	Nodename [1024]byte
	Release  [1024]byte
	Version  [1024]byte
	Machine  [1024]byte
}

// Uname fills uname with the result of uname(2) over libc.
func Uname(uname *Utsname) error {
	return syscall.Uname((*syscall.Utsname)(unsafe.Pointer(uname)))
}
