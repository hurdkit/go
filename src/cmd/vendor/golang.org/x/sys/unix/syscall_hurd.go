// Copyright 2022 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build hurd

package unix

/*
#include <stdint.h>
#include <sys/random.h>
#include <sys/utsname.h>
int ioctl(int, unsigned long int, uintptr_t);
*/
import "C"
import "unsafe"

func ioctl(fd int, req uint, arg uintptr) (err error) {
	r0, er := C.ioctl(C.int(fd), C.ulong(req), C.uintptr_t(arg))
	if r0 == -1 && er != nil {
		err = er
	}
	return
}

func ioctlPtr(fd int, req uint, arg unsafe.Pointer) (err error) {
	r0, er := C.ioctl(C.int(fd), C.ulong(req), C.uintptr_t(uintptr(arg)))
	if r0 == -1 && er != nil {
		err = er
	}
	return
}

// GetRandom fills buf with entropy from libc's getrandom (present in
// Hurd glibc, GOHURD.md E12), mirroring the Linux x/sys wrapper.
func GetRandom(buf []byte, flags int) (n int, err error) {
	if len(buf) == 0 {
		return 0, nil
	}
	r0, er := C.getrandom(unsafe.Pointer(&buf[0]), C.size_t(len(buf)), C.uint(flags))
	if r0 == -1 && er != nil {
		return 0, er
	}
	return int(r0), nil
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
	r0, er := C.uname((*C.struct_utsname)(unsafe.Pointer(uname)))
	if r0 != 0 && er != nil {
		return er
	}
	return nil
}
