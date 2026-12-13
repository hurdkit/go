// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// GNU/Hurd runtime libc-call trampolines for the syscall package.
//
// Each TEXT block hands its uintptr-sized arguments to runtime·hurdCall6,
// which invokes the matching go_hurd_* helper in libc_hurd.c on the M's g0
// stack. That keeps Hurd RPC stubs and libc's internal stack usage away from
// the short reserved area below a goroutine stack. The helpers encode failure
// as a negative errno; the Go side turns that back into Errno.
//
// Blocking libc calls must bracket the C call with entersyscall and
// exitsyscall. Otherwise the runtime keeps the P attached to the blocked
// M, so another goroutine cannot drain a pipe or wait for a child while
// this goroutine is inside libc.

#include "textflag.h"

// func libcOpen(path, flags, mode uintptr) int64
TEXT ·libcOpen(SB), NOSPLIT, $0-32
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_open(SB), AX
	MOVQ	path+0(FP), BX
	MOVQ	flags+8(FP), CX
	MOVQ	mode+16(FP), DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+24(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcClose(fd uintptr) int64
TEXT ·libcClose(SB), NOSPLIT, $0-16
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_close(SB), AX
	MOVQ	fd+0(FP), BX
	XORL	CX, CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+8(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcRead(fd uintptr, buf unsafe.Pointer, n uintptr) int64
TEXT ·libcRead(SB), NOSPLIT, $0-32
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_read(SB), AX
	MOVQ	fd+0(FP), BX
	MOVQ	buf+8(FP), CX
	MOVQ	n+16(FP), DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+24(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcWrite(fd uintptr, buf unsafe.Pointer, n uintptr) int64
TEXT ·libcWrite(SB), NOSPLIT, $0-32
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_write(SB), AX
	MOVQ	fd+0(FP), BX
	MOVQ	buf+8(FP), CX
	MOVQ	n+16(FP), DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+24(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcPread(fd uintptr, buf unsafe.Pointer, n, off uintptr) int64
TEXT ·libcPread(SB), NOSPLIT, $0-40
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_pread(SB), AX
	MOVQ	fd+0(FP), BX
	MOVQ	buf+8(FP), CX
	MOVQ	n+16(FP), DI
	MOVQ	off+24(FP), SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+32(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcPwrite(fd uintptr, buf unsafe.Pointer, n, off uintptr) int64
TEXT ·libcPwrite(SB), NOSPLIT, $0-40
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_pwrite(SB), AX
	MOVQ	fd+0(FP), BX
	MOVQ	buf+8(FP), CX
	MOVQ	n+16(FP), DI
	MOVQ	off+24(FP), SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+32(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcLseek(fd uintptr, off, whence uintptr) int64
TEXT ·libcLseek(SB), NOSPLIT, $0-32
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_lseek(SB), AX
	MOVQ	fd+0(FP), BX
	MOVQ	off+8(FP), CX
	MOVQ	whence+16(FP), DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+24(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcPipe(fds unsafe.Pointer) int64
TEXT ·libcPipe(SB), NOSPLIT, $0-16
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_pipe(SB), AX
	MOVQ	fds+0(FP), BX
	XORL	CX, CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+8(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcPipe2(fds unsafe.Pointer, flags uintptr) int64
TEXT ·libcPipe2(SB), NOSPLIT, $0-24
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_pipe2(SB), AX
	MOVQ	fds+0(FP), BX
	MOVQ	flags+8(FP), CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+16(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcDup(fd uintptr) int64
TEXT ·libcDup(SB), NOSPLIT, $0-16
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_dup(SB), AX
	MOVQ	fd+0(FP), BX
	XORL	CX, CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+8(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcDup2(from, to uintptr) int64
TEXT ·libcDup2(SB), NOSPLIT, $0-24
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_dup2(SB), AX
	MOVQ	from+0(FP), BX
	MOVQ	to+8(FP), CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+16(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcDup3(from, to, flags uintptr) int64
TEXT ·libcDup3(SB), NOSPLIT, $0-32
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_dup3(SB), AX
	MOVQ	from+0(FP), BX
	MOVQ	to+8(FP), CX
	MOVQ	flags+16(FP), DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+24(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcFcntl(fd, cmd, arg uintptr) int64
TEXT ·libcFcntl(SB), NOSPLIT, $0-32
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_fcntl(SB), AX
	MOVQ	fd+0(FP), BX
	MOVQ	cmd+8(FP), CX
	MOVQ	arg+16(FP), DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+24(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcFcntlPtr(fd, cmd, arg uintptr) int64
TEXT ·libcFcntlPtr(SB), NOSPLIT, $0-32
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_fcntl_ptr(SB), AX
	MOVQ	fd+0(FP), BX
	MOVQ	cmd+8(FP), CX
	MOVQ	arg+16(FP), DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+24(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcFlock(fd, how uintptr) int64
TEXT ·libcFlock(SB), NOSPLIT, $0-24
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_flock(SB), AX
	MOVQ	fd+0(FP), BX
	MOVQ	how+8(FP), CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+16(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcIoctl(fd, req, arg uintptr) int64
TEXT ·libcIoctl(SB), NOSPLIT, $0-32
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_ioctl(SB), AX
	MOVQ	fd+0(FP), BX
	MOVQ	req+8(FP), CX
	MOVQ	arg+16(FP), DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+24(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcFsync(fd uintptr) int64
TEXT ·libcFsync(SB), NOSPLIT, $0-16
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_fsync(SB), AX
	MOVQ	fd+0(FP), BX
	XORL	CX, CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+8(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcFstat(fd uintptr, st unsafe.Pointer) int64
TEXT ·libcFstat(SB), NOSPLIT, $0-24
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_fstat(SB), AX
	MOVQ	fd+0(FP), BX
	MOVQ	st+8(FP), CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+16(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcStat(path uintptr, st unsafe.Pointer) int64
TEXT ·libcStat(SB), NOSPLIT, $0-24
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_stat(SB), AX
	MOVQ	path+0(FP), BX
	MOVQ	st+8(FP), CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+16(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcLstat(path uintptr, st unsafe.Pointer) int64
TEXT ·libcLstat(SB), NOSPLIT, $0-24
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_lstat(SB), AX
	MOVQ	path+0(FP), BX
	MOVQ	st+8(FP), CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+16(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcFstatat(fd uintptr, path uintptr, st unsafe.Pointer, flags uintptr) int64
TEXT ·libcFstatat(SB), NOSPLIT, $0-40
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_fstatat(SB), AX
	MOVQ	fd+0(FP), BX
	MOVQ	path+8(FP), CX
	MOVQ	st+16(FP), DI
	MOVQ	flags+24(FP), SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+32(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcRename(oldpath, newpath uintptr) int64
TEXT ·libcRename(SB), NOSPLIT, $0-24
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_rename(SB), AX
	MOVQ	oldpath+0(FP), BX
	MOVQ	newpath+8(FP), CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+16(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcMkdir(path uintptr, mode uintptr) int64
TEXT ·libcMkdir(SB), NOSPLIT, $0-24
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_mkdir(SB), AX
	MOVQ	path+0(FP), BX
	MOVQ	mode+8(FP), CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+16(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcMkfifo(path uintptr, mode uintptr) int64
TEXT ·libcMkfifo(SB), NOSPLIT, $0-24
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_mkfifo(SB), AX
	MOVQ	path+0(FP), BX
	MOVQ	mode+8(FP), CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+16(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcMknod(path uintptr, mode uintptr, dev uintptr) int64
TEXT ·libcMknod(SB), NOSPLIT, $0-32
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_mknod(SB), AX
	MOVQ	path+0(FP), BX
	MOVQ	mode+8(FP), CX
	MOVQ	dev+16(FP), DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+24(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcRmdir(path uintptr) int64
TEXT ·libcRmdir(SB), NOSPLIT, $0-16
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_rmdir(SB), AX
	MOVQ	path+0(FP), BX
	XORL	CX, CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+8(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcUnlink(path uintptr) int64
TEXT ·libcUnlink(SB), NOSPLIT, $0-16
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_unlink(SB), AX
	MOVQ	path+0(FP), BX
	XORL	CX, CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+8(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcLink(oldpath, newpath uintptr) int64
TEXT ·libcLink(SB), NOSPLIT, $0-24
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_link(SB), AX
	MOVQ	oldpath+0(FP), BX
	MOVQ	newpath+8(FP), CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+16(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcSymlink(target, link uintptr) int64
TEXT ·libcSymlink(SB), NOSPLIT, $0-24
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_symlink(SB), AX
	MOVQ	target+0(FP), BX
	MOVQ	link+8(FP), CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+16(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcReadlink(path uintptr, buf unsafe.Pointer, n uintptr) int64
TEXT ·libcReadlink(SB), NOSPLIT, $0-32
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_readlink(SB), AX
	MOVQ	path+0(FP), BX
	MOVQ	buf+8(FP), CX
	MOVQ	n+16(FP), DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+24(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcChdir(path uintptr) int64
TEXT ·libcChdir(SB), NOSPLIT, $0-16
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_chdir(SB), AX
	MOVQ	path+0(FP), BX
	XORL	CX, CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+8(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcFchdir(fd uintptr) int64
TEXT ·libcFchdir(SB), NOSPLIT, $0-16
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_fchdir(SB), AX
	MOVQ	fd+0(FP), BX
	XORL	CX, CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+8(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcGetcwd(buf unsafe.Pointer, n uintptr) int64
TEXT ·libcGetcwd(SB), NOSPLIT, $0-24
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_getcwd(SB), AX
	MOVQ	buf+0(FP), BX
	MOVQ	n+8(FP), CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+16(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcChmod(path uintptr, mode uintptr) int64
TEXT ·libcChmod(SB), NOSPLIT, $0-24
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_chmod(SB), AX
	MOVQ	path+0(FP), BX
	MOVQ	mode+8(FP), CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+16(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcFchmod(fd uintptr, mode uintptr) int64
TEXT ·libcFchmod(SB), NOSPLIT, $0-24
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_fchmod(SB), AX
	MOVQ	fd+0(FP), BX
	MOVQ	mode+8(FP), CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+16(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcChown(path uintptr, uid, gid uintptr) int64
TEXT ·libcChown(SB), NOSPLIT, $0-32
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_chown(SB), AX
	MOVQ	path+0(FP), BX
	MOVQ	uid+8(FP), CX
	MOVQ	gid+16(FP), DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+24(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcFchown(fd uintptr, uid, gid uintptr) int64
TEXT ·libcFchown(SB), NOSPLIT, $0-32
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_fchown(SB), AX
	MOVQ	fd+0(FP), BX
	MOVQ	uid+8(FP), CX
	MOVQ	gid+16(FP), DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+24(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcLchown(path uintptr, uid, gid uintptr) int64
TEXT ·libcLchown(SB), NOSPLIT, $0-32
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_lchown(SB), AX
	MOVQ	path+0(FP), BX
	MOVQ	uid+8(FP), CX
	MOVQ	gid+16(FP), DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+24(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcTruncate(path uintptr, length uintptr) int64
TEXT ·libcTruncate(SB), NOSPLIT, $0-24
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_truncate(SB), AX
	MOVQ	path+0(FP), BX
	MOVQ	length+8(FP), CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+16(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcFtruncate(fd uintptr, length uintptr) int64
TEXT ·libcFtruncate(SB), NOSPLIT, $0-24
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_ftruncate(SB), AX
	MOVQ	fd+0(FP), BX
	MOVQ	length+8(FP), CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+16(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcUmask(mode uintptr) int64
TEXT ·libcUmask(SB), NOSPLIT, $0-16
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_umask(SB), AX
	MOVQ	mode+0(FP), BX
	XORL	CX, CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+8(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcGetpid() int64
TEXT ·libcGetpid(SB), NOSPLIT, $0-8
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_getpid(SB), AX
	XORL	BX, BX
	XORL	CX, CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+0(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcGetppid() int64
TEXT ·libcGetppid(SB), NOSPLIT, $0-8
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_getppid(SB), AX
	XORL	BX, BX
	XORL	CX, CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+0(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcGetpgid(pid uintptr) int64
TEXT ·libcGetpgid(SB), NOSPLIT, $0-16
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_getpgid(SB), AX
	MOVQ	pid+0(FP), BX
	XORL	CX, CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+8(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcGetpgrp() int64
TEXT ·libcGetpgrp(SB), NOSPLIT, $0-8
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_getpgrp(SB), AX
	XORL	BX, BX
	XORL	CX, CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+0(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcTcgetpgrp(fd uintptr) int64
TEXT ·libcTcgetpgrp(SB), NOSPLIT, $0-16
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_tcgetpgrp(SB), AX
	MOVQ	fd+0(FP), BX
	XORL	CX, CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+8(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcTcsetpgrp(fd, pgid uintptr) int64
TEXT ·libcTcsetpgrp(SB), NOSPLIT, $0-24
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_tcsetpgrp(SB), AX
	MOVQ	fd+0(FP), BX
	MOVQ	pgid+8(FP), CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+16(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcGetuid() int64
TEXT ·libcGetuid(SB), NOSPLIT, $0-8
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_getuid(SB), AX
	XORL	BX, BX
	XORL	CX, CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+0(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcGeteuid() int64
TEXT ·libcGeteuid(SB), NOSPLIT, $0-8
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_geteuid(SB), AX
	XORL	BX, BX
	XORL	CX, CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+0(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcGetgid() int64
TEXT ·libcGetgid(SB), NOSPLIT, $0-8
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_getgid(SB), AX
	XORL	BX, BX
	XORL	CX, CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+0(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcGetegid() int64
TEXT ·libcGetegid(SB), NOSPLIT, $0-8
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_getegid(SB), AX
	XORL	BX, BX
	XORL	CX, CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+0(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcGetgroups(size uintptr, buf unsafe.Pointer) int64
TEXT ·libcGetgroups(SB), NOSPLIT, $0-24
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_getgroups(SB), AX
	MOVQ	size+0(FP), BX
	MOVQ	buf+8(FP), CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+16(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcSetgroups(n uintptr, buf unsafe.Pointer) int64
TEXT ·libcSetgroups(SB), NOSPLIT, $0-24
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_setgroups(SB), AX
	MOVQ	n+0(FP), BX
	MOVQ	buf+8(FP), CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+16(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcKill(pid, sig uintptr) int64
TEXT ·libcKill(SB), NOSPLIT, $0-24
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_kill(SB), AX
	MOVQ	pid+0(FP), BX
	MOVQ	sig+8(FP), CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+16(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcWait4(pid uintptr, status unsafe.Pointer, options, rusage uintptr) int64
TEXT ·libcWait4(SB), NOSPLIT, $0-40
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_wait4(SB), AX
	MOVQ	pid+0(FP), BX
	MOVQ	status+8(FP), CX
	MOVQ	options+16(FP), DI
	MOVQ	rusage+24(FP), SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+32(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcGettimeofday(tv unsafe.Pointer, tz uintptr) int64
TEXT ·libcGettimeofday(SB), NOSPLIT, $0-24
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_gettimeofday(SB), AX
	MOVQ	tv+0(FP), BX
	MOVQ	tz+8(FP), CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+16(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcGetpagesize() int64
TEXT ·libcGetpagesize(SB), NOSPLIT, $0-8
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_getpagesize(SB), AX
	XORL	BX, BX
	XORL	CX, CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+0(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcGetrandom(buf, n, flags uintptr) int64
TEXT ·libcGetrandom(SB), NOSPLIT, $0-32
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_getrandom(SB), AX
	MOVQ	buf+0(FP), BX
	MOVQ	n+8(FP), CX
	MOVQ	flags+16(FP), DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+24(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcGethostname(buf unsafe.Pointer, n uintptr) int64
TEXT ·libcGethostname(SB), NOSPLIT, $0-24
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_gethostname(SB), AX
	MOVQ	buf+0(FP), BX
	MOVQ	n+8(FP), CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+16(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcUname(buf unsafe.Pointer) int64
TEXT ·libcUname(SB), NOSPLIT, $0-16
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_uname(SB), AX
	MOVQ	buf+0(FP), BX
	XORL	CX, CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+8(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcUtimensat(dirfd uintptr, path uintptr, times unsafe.Pointer, flags uintptr) int64
TEXT ·libcUtimensat(SB), NOSPLIT, $0-40
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_utimensat(SB), AX
	MOVQ	dirfd+0(FP), BX
	MOVQ	path+8(FP), CX
	MOVQ	times+16(FP), DI
	MOVQ	flags+24(FP), SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+32(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcGetrusage(who, rusage uintptr) int64
TEXT ·libcGetrusage(SB), NOSPLIT, $0-24
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_getrusage(SB), AX
	MOVQ	who+0(FP), BX
	MOVQ	rusage+8(FP), CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+16(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcGetpriority(which, who, prio uintptr) int64
TEXT ·libcGetpriority(SB), NOSPLIT, $0-32
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_getpriority(SB), AX
	MOVQ	which+0(FP), BX
	MOVQ	who+8(FP), CX
	MOVQ	prio+16(FP), DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+24(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcSetpriority(which, who, prio uintptr) int64
TEXT ·libcSetpriority(SB), NOSPLIT, $0-32
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_setpriority(SB), AX
	MOVQ	which+0(FP), BX
	MOVQ	who+8(FP), CX
	MOVQ	prio+16(FP), DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+24(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcGetrlimit(resource uintptr, lim unsafe.Pointer) int64
TEXT ·libcGetrlimit(SB), NOSPLIT, $0-24
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_getrlimit(SB), AX
	MOVQ	resource+0(FP), BX
	MOVQ	lim+8(FP), CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+16(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcSetrlimit(resource uintptr, lim unsafe.Pointer) int64
TEXT ·libcSetrlimit(SB), NOSPLIT, $0-24
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_setrlimit(SB), AX
	MOVQ	resource+0(FP), BX
	MOVQ	lim+8(FP), CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+16(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcGetdirentries(fd uintptr, buf unsafe.Pointer, n, base uintptr) int64
TEXT ·libcGetdirentries(SB), NOSPLIT, $0-40
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_getdirentries(SB), AX
	MOVQ	fd+0(FP), BX
	MOVQ	buf+8(FP), CX
	MOVQ	n+16(FP), DI
	MOVQ	base+24(FP), SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+32(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcWritev(fd, iov, count uintptr) int64
TEXT ·libcWritev(SB), NOSPLIT, $0-32
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_writev(SB), AX
	MOVQ	fd+0(FP), BX
	MOVQ	iov+8(FP), CX
	MOVQ	count+16(FP), DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+24(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcSocket(domain, typ, proto uintptr) int64
TEXT ·libcSocket(SB), NOSPLIT, $0-32
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_socket(SB), AX
	MOVQ	domain+0(FP), BX
	MOVQ	typ+8(FP), CX
	MOVQ	proto+16(FP), DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+24(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcBind(fd uintptr, sa unsafe.Pointer, len uintptr) int64
TEXT ·libcBind(SB), NOSPLIT, $0-32
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_bind(SB), AX
	MOVQ	fd+0(FP), BX
	MOVQ	sa+8(FP), CX
	MOVQ	len+16(FP), DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+24(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcConnect(fd uintptr, sa unsafe.Pointer, len uintptr) int64
TEXT ·libcConnect(SB), NOSPLIT, $0-32
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_connect(SB), AX
	MOVQ	fd+0(FP), BX
	MOVQ	sa+8(FP), CX
	MOVQ	len+16(FP), DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+24(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcListen(fd uintptr, n uintptr) int64
TEXT ·libcListen(SB), NOSPLIT, $0-24
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_listen(SB), AX
	MOVQ	fd+0(FP), BX
	MOVQ	n+8(FP), CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+16(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcAccept(fd uintptr, sa unsafe.Pointer, len uintptr) int64
TEXT ·libcAccept(SB), NOSPLIT, $0-32
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_accept(SB), AX
	MOVQ	fd+0(FP), BX
	MOVQ	sa+8(FP), CX
	MOVQ	len+16(FP), DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+24(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcAccept4(fd uintptr, sa unsafe.Pointer, len uintptr, flags uintptr) int64
TEXT ·libcAccept4(SB), NOSPLIT, $0-40
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_accept4(SB), AX
	MOVQ	fd+0(FP), BX
	MOVQ	sa+8(FP), CX
	MOVQ	len+16(FP), DI
	MOVQ	flags+24(FP), SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+32(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcGetsockname(fd uintptr, sa unsafe.Pointer, len uintptr) int64
TEXT ·libcGetsockname(SB), NOSPLIT, $0-32
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_getsockname(SB), AX
	MOVQ	fd+0(FP), BX
	MOVQ	sa+8(FP), CX
	MOVQ	len+16(FP), DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+24(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcGetpeername(fd uintptr, sa unsafe.Pointer, len uintptr) int64
TEXT ·libcGetpeername(SB), NOSPLIT, $0-32
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_getpeername(SB), AX
	MOVQ	fd+0(FP), BX
	MOVQ	sa+8(FP), CX
	MOVQ	len+16(FP), DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+24(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcSetsockopt(fd, level, name uintptr, val unsafe.Pointer, len uintptr) int64
TEXT ·libcSetsockopt(SB), NOSPLIT, $0-48
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_setsockopt(SB), AX
	MOVQ	fd+0(FP), BX
	MOVQ	level+8(FP), CX
	MOVQ	name+16(FP), DI
	MOVQ	val+24(FP), SI
	MOVQ	len+32(FP), R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+40(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcGetsockopt(fd, level, name uintptr, val unsafe.Pointer, len uintptr) int64
TEXT ·libcGetsockopt(SB), NOSPLIT, $0-48
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_getsockopt(SB), AX
	MOVQ	fd+0(FP), BX
	MOVQ	level+8(FP), CX
	MOVQ	name+16(FP), DI
	MOVQ	val+24(FP), SI
	MOVQ	len+32(FP), R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+40(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcSendto(fd uintptr, buf unsafe.Pointer, n, flags, to, len uintptr) int64
TEXT ·libcSendto(SB), NOSPLIT, $0-56
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_sendto(SB), AX
	MOVQ	fd+0(FP), BX
	MOVQ	buf+8(FP), CX
	MOVQ	n+16(FP), DI
	MOVQ	flags+24(FP), SI
	MOVQ	to+32(FP), R8
	MOVQ	len+40(FP), R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+48(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcRecvfrom(fd uintptr, buf unsafe.Pointer, n, flags, from, len uintptr) int64
TEXT ·libcRecvfrom(SB), NOSPLIT, $0-56
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_recvfrom(SB), AX
	MOVQ	fd+0(FP), BX
	MOVQ	buf+8(FP), CX
	MOVQ	n+16(FP), DI
	MOVQ	flags+24(FP), SI
	MOVQ	from+32(FP), R8
	MOVQ	len+40(FP), R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+48(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcShutdown(fd, how uintptr) int64
TEXT ·libcShutdown(SB), NOSPLIT, $0-24
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_shutdown(SB), AX
	MOVQ	fd+0(FP), BX
	MOVQ	how+8(FP), CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+16(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcOpenat(dirfd uintptr, path uintptr, flags, mode uintptr) int64
TEXT ·libcOpenat(SB), NOSPLIT, $0-40
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_openat(SB), AX
	MOVQ	dirfd+0(FP), BX
	MOVQ	path+8(FP), CX
	MOVQ	flags+16(FP), DI
	MOVQ	mode+24(FP), SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+32(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcUnlinkat(dirfd, path, flags uintptr) int64
TEXT ·libcUnlinkat(SB), NOSPLIT, $0-32
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_unlinkat(SB), AX
	MOVQ	dirfd+0(FP), BX
	MOVQ	path+8(FP), CX
	MOVQ	flags+16(FP), DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+24(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcMkdirat(dirfd, path, mode uintptr) int64
TEXT ·libcMkdirat(SB), NOSPLIT, $0-32
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_mkdirat(SB), AX
	MOVQ	dirfd+0(FP), BX
	MOVQ	path+8(FP), CX
	MOVQ	mode+16(FP), DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+24(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcFchmodat(dirfd, path, mode, flags uintptr) int64
TEXT ·libcFchmodat(SB), NOSPLIT, $0-40
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_fchmodat(SB), AX
	MOVQ	dirfd+0(FP), BX
	MOVQ	path+8(FP), CX
	MOVQ	mode+16(FP), DI
	MOVQ	flags+24(FP), SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+32(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcFchownat(dirfd, path, uid, gid, flags uintptr) int64
TEXT ·libcFchownat(SB), NOSPLIT, $0-48
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_fchownat(SB), AX
	MOVQ	dirfd+0(FP), BX
	MOVQ	path+8(FP), CX
	MOVQ	uid+16(FP), DI
	MOVQ	gid+24(FP), SI
	MOVQ	flags+32(FP), R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+40(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcRenameat(olddirfd, oldpath, newdirfd, newpath uintptr) int64
TEXT ·libcRenameat(SB), NOSPLIT, $0-40
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_renameat(SB), AX
	MOVQ	olddirfd+0(FP), BX
	MOVQ	oldpath+8(FP), CX
	MOVQ	newdirfd+16(FP), DI
	MOVQ	newpath+24(FP), SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+32(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcLinkat(olddirfd, oldpath, newdirfd, newpath, flags uintptr) int64
TEXT ·libcLinkat(SB), NOSPLIT, $0-48
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_linkat(SB), AX
	MOVQ	olddirfd+0(FP), BX
	MOVQ	oldpath+8(FP), CX
	MOVQ	newdirfd+16(FP), DI
	MOVQ	newpath+24(FP), SI
	MOVQ	flags+32(FP), R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+40(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcSymlinkat(target, dirfd, linkpath uintptr) int64
TEXT ·libcSymlinkat(SB), NOSPLIT, $0-32
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_symlinkat(SB), AX
	MOVQ	target+0(FP), BX
	MOVQ	dirfd+8(FP), CX
	MOVQ	linkpath+16(FP), DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+24(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcReadlinkat(dirfd, path, buf, n uintptr) int64
TEXT ·libcReadlinkat(SB), NOSPLIT, $0-40
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_readlinkat(SB), AX
	MOVQ	dirfd+0(FP), BX
	MOVQ	path+8(FP), CX
	MOVQ	buf+16(FP), DI
	MOVQ	n+24(FP), SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+32(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcFaccessat(dirfd, path, mode, flags uintptr) int64
TEXT ·libcFaccessat(SB), NOSPLIT, $0-40
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_faccessat(SB), AX
	MOVQ	dirfd+0(FP), BX
	MOVQ	path+8(FP), CX
	MOVQ	mode+16(FP), DI
	MOVQ	flags+24(FP), SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+32(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcMmap(addr, length, prot, flag, fd, pos uintptr) int64
TEXT ·libcMmap(SB), NOSPLIT, $0-56
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_mmap(SB), AX
	MOVQ	addr+0(FP), BX
	MOVQ	length+8(FP), CX
	MOVQ	prot+16(FP), DI
	MOVQ	flag+24(FP), SI
	MOVQ	fd+32(FP), R8
	MOVQ	pos+40(FP), R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+48(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcMunmap(addr, length uintptr) int64
TEXT ·libcMunmap(SB), NOSPLIT, $0-24
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_munmap(SB), AX
	MOVQ	addr+0(FP), BX
	MOVQ	length+8(FP), CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+16(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcSocketpair(domain, typ, proto uintptr, fds unsafe.Pointer) int64
TEXT ·libcSocketpair(SB), NOSPLIT, $0-40
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_socketpair(SB), AX
	MOVQ	domain+0(FP), BX
	MOVQ	typ+8(FP), CX
	MOVQ	proto+16(FP), DI
	MOVQ	fds+24(FP), SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+32(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcSendfile(outfd, infd uintptr, offset unsafe.Pointer, count uintptr) int64
TEXT ·libcSendfile(SB), NOSPLIT, $0-40
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_sendfile(SB), AX
	MOVQ	outfd+0(FP), BX
	MOVQ	infd+8(FP), CX
	MOVQ	offset+16(FP), DI
	MOVQ	count+24(FP), SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+32(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcRecvmsg(fd uintptr, msg unsafe.Pointer, flags uintptr) int64
TEXT ·libcRecvmsg(SB), NOSPLIT, $0-32
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_recvmsg(SB), AX
	MOVQ	fd+0(FP), BX
	MOVQ	msg+8(FP), CX
	MOVQ	flags+16(FP), DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+24(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcSendmsg(fd uintptr, msg unsafe.Pointer, flags uintptr) int64
TEXT ·libcSendmsg(SB), NOSPLIT, $0-32
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_sendmsg(SB), AX
	MOVQ	fd+0(FP), BX
	MOVQ	msg+8(FP), CX
	MOVQ	flags+16(FP), DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+24(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcExecve(path uintptr, argv, envp unsafe.Pointer) int64
TEXT ·libcExecve(SB), NOSPLIT, $0-32
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_execve(SB), AX
	MOVQ	path+0(FP), BX
	MOVQ	argv+8(FP), CX
	MOVQ	envp+16(FP), DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+24(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcForkExec(request uintptr) int64
TEXT ·libcForkExec(SB), NOSPLIT, $0-16
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_fork_exec(SB), AX
	MOVQ	request+0(FP), BX
	XORL	CX, CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+8(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcForkExecCred(request uintptr) int64
// The helper forks; the child side never returns through here, so the
// exitsyscall below runs in the parent only.
TEXT ·libcForkExecCred(SB), NOSPLIT, $0-16
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ	$go_hurd_fork_exec_cred(SB), AX
	MOVQ	request+0(FP), BX
	XORL	CX, CX
	XORL	DI, DI
	XORL	SI, SI
	XORL	R8, R8
	XORL	R9, R9
	CALL	runtime·hurdCall6<ABIInternal>(SB)
	MOVQ	AX, ret+8(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET
