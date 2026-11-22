// GNU/Hurd runtime libc-call trampolines for the syscall package.
//
// Each TEXT block forwards its uintptr-sized arguments to the matching
// go_hurd_* helper in libc_hurd.c, which encodes failure as a negative
// errno. The helpers own all type conversion; these stubs only move
// words between the Go stack frame and the SysV argument registers.
//
// Blocking libc calls must bracket the C call with entersyscall and
// exitsyscall. Otherwise the runtime keeps the P attached to the blocked
// M, so another goroutine cannot drain a pipe or wait for a child while
// this goroutine is inside libc.

#include "textflag.h"

// func libcOpen(path, flags, mode uintptr) int64
TEXT ·libcOpen(SB), NOSPLIT, $0-32
	MOVQ path+0(FP), DI
	MOVQ flags+8(FP), SI
	MOVQ mode+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_open(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+24(FP)
	RET

// func libcClose(fd uintptr) int64
TEXT ·libcClose(SB), NOSPLIT, $0-16
	MOVQ fd+0(FP), DI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_close(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+8(FP)
	RET

// func libcRead(fd uintptr, buf unsafe.Pointer, n uintptr) int64
TEXT ·libcRead(SB), NOSPLIT, $0-32
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ fd+0(FP), DI
	MOVQ buf+8(FP), SI
	MOVQ n+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_read(SB)
	MOVQ	BX, SP
	MOVQ	AX, ret+24(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcWrite(fd uintptr, buf unsafe.Pointer, n uintptr) int64
TEXT ·libcWrite(SB), NOSPLIT, $0-32
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ fd+0(FP), DI
	MOVQ buf+8(FP), SI
	MOVQ n+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_write(SB)
	MOVQ	BX, SP
	MOVQ	AX, ret+24(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcPread(fd uintptr, buf unsafe.Pointer, n, off uintptr) int64
TEXT ·libcPread(SB), NOSPLIT, $0-40
	MOVQ fd+0(FP), DI
	MOVQ buf+8(FP), SI
	MOVQ n+16(FP), DX
	MOVQ off+24(FP), CX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_pread(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+32(FP)
	RET

// func libcPwrite(fd uintptr, buf unsafe.Pointer, n, off uintptr) int64
TEXT ·libcPwrite(SB), NOSPLIT, $0-40
	MOVQ fd+0(FP), DI
	MOVQ buf+8(FP), SI
	MOVQ n+16(FP), DX
	MOVQ off+24(FP), CX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_pwrite(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+32(FP)
	RET

// func libcLseek(fd uintptr, off, whence uintptr) int64
TEXT ·libcLseek(SB), NOSPLIT, $0-32
	MOVQ fd+0(FP), DI
	MOVQ off+8(FP), SI
	MOVQ whence+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_lseek(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+24(FP)
	RET

// func libcPipe(fds unsafe.Pointer) int64
TEXT ·libcPipe(SB), NOSPLIT, $0-16
	MOVQ fds+0(FP), DI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_pipe(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+8(FP)
	RET

// func libcDup(fd uintptr) int64
TEXT ·libcDup(SB), NOSPLIT, $0-16
	MOVQ fd+0(FP), DI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_dup(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+8(FP)
	RET

// func libcDup2(from, to uintptr) int64
TEXT ·libcDup2(SB), NOSPLIT, $0-24
	MOVQ from+0(FP), DI
	MOVQ to+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_dup2(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+16(FP)
	RET

// func libcDup3(from, to, flags uintptr) int64
TEXT ·libcDup3(SB), NOSPLIT, $0-32
	MOVQ from+0(FP), DI
	MOVQ to+8(FP), SI
	MOVQ flags+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_dup3(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+24(FP)
	RET

// func libcFcntl(fd, cmd, arg uintptr) int64
TEXT ·libcFcntl(SB), NOSPLIT, $0-32
	MOVQ fd+0(FP), DI
	MOVQ cmd+8(FP), SI
	MOVQ arg+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_fcntl(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+24(FP)
	RET

// func libcFcntlPtr(fd, cmd, arg uintptr) int64
TEXT ·libcFcntlPtr(SB), NOSPLIT, $0-32
	MOVQ fd+0(FP), DI
	MOVQ cmd+8(FP), SI
	MOVQ arg+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_fcntl_ptr(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+24(FP)
	RET

// func libcFlock(fd, how uintptr) int64
TEXT ·libcFlock(SB), NOSPLIT, $0-24
	MOVQ fd+0(FP), DI
	MOVQ how+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_flock(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+16(FP)
	RET

// func libcIoctl(fd, req, arg uintptr) int64
TEXT ·libcIoctl(SB), NOSPLIT, $0-32
	MOVQ fd+0(FP), DI
	MOVQ req+8(FP), SI
	MOVQ arg+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_ioctl(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+24(FP)
	RET

// func libcFsync(fd uintptr) int64
TEXT ·libcFsync(SB), NOSPLIT, $0-16
	MOVQ fd+0(FP), DI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_fsync(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+8(FP)
	RET

// func libcFstat(fd uintptr, st unsafe.Pointer) int64
TEXT ·libcFstat(SB), NOSPLIT, $0-24
	MOVQ fd+0(FP), DI
	MOVQ st+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_fstat(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+16(FP)
	RET

// func libcStat(path uintptr, st unsafe.Pointer) int64
TEXT ·libcStat(SB), NOSPLIT, $0-24
	MOVQ path+0(FP), DI
	MOVQ st+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_stat(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+16(FP)
	RET

// func libcLstat(path uintptr, st unsafe.Pointer) int64
TEXT ·libcLstat(SB), NOSPLIT, $0-24
	MOVQ path+0(FP), DI
	MOVQ st+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_lstat(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+16(FP)
	RET

// func libcFstatat(fd uintptr, path uintptr, st unsafe.Pointer, flags uintptr) int64
TEXT ·libcFstatat(SB), NOSPLIT, $0-40
	MOVQ fd+0(FP), DI
	MOVQ path+8(FP), SI
	MOVQ st+16(FP), DX
	MOVQ flags+24(FP), CX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_fstatat(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+32(FP)
	RET

// func libcRename(oldpath, newpath uintptr) int64
TEXT ·libcRename(SB), NOSPLIT, $0-24
	MOVQ oldpath+0(FP), DI
	MOVQ newpath+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_rename(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+16(FP)
	RET

// func libcMkdir(path uintptr, mode uintptr) int64
TEXT ·libcMkdir(SB), NOSPLIT, $0-24
	MOVQ path+0(FP), DI
	MOVQ mode+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_mkdir(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+16(FP)
	RET

// func libcRmdir(path uintptr) int64
TEXT ·libcRmdir(SB), NOSPLIT, $0-16
	MOVQ path+0(FP), DI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_rmdir(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+8(FP)
	RET

// func libcUnlink(path uintptr) int64
TEXT ·libcUnlink(SB), NOSPLIT, $0-16
	MOVQ path+0(FP), DI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_unlink(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+8(FP)
	RET

// func libcLink(oldpath, newpath uintptr) int64
TEXT ·libcLink(SB), NOSPLIT, $0-24
	MOVQ oldpath+0(FP), DI
	MOVQ newpath+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_link(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+16(FP)
	RET

// func libcSymlink(target, link uintptr) int64
TEXT ·libcSymlink(SB), NOSPLIT, $0-24
	MOVQ target+0(FP), DI
	MOVQ link+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_symlink(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+16(FP)
	RET

// func libcReadlink(path uintptr, buf unsafe.Pointer, n uintptr) int64
TEXT ·libcReadlink(SB), NOSPLIT, $0-32
	MOVQ path+0(FP), DI
	MOVQ buf+8(FP), SI
	MOVQ n+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_readlink(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+24(FP)
	RET

// func libcChdir(path uintptr) int64
TEXT ·libcChdir(SB), NOSPLIT, $0-16
	MOVQ path+0(FP), DI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_chdir(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+8(FP)
	RET

// func libcFchdir(fd uintptr) int64
TEXT ·libcFchdir(SB), NOSPLIT, $0-16
	MOVQ fd+0(FP), DI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_fchdir(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+8(FP)
	RET

// func libcGetcwd(buf unsafe.Pointer, n uintptr) int64
TEXT ·libcGetcwd(SB), NOSPLIT, $0-24
	MOVQ buf+0(FP), DI
	MOVQ n+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_getcwd(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+16(FP)
	RET

// func libcChmod(path uintptr, mode uintptr) int64
TEXT ·libcChmod(SB), NOSPLIT, $0-24
	MOVQ path+0(FP), DI
	MOVQ mode+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_chmod(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+16(FP)
	RET

// func libcFchmod(fd uintptr, mode uintptr) int64
TEXT ·libcFchmod(SB), NOSPLIT, $0-24
	MOVQ fd+0(FP), DI
	MOVQ mode+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_fchmod(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+16(FP)
	RET

// func libcChown(path uintptr, uid, gid uintptr) int64
TEXT ·libcChown(SB), NOSPLIT, $0-32
	MOVQ path+0(FP), DI
	MOVQ uid+8(FP), SI
	MOVQ gid+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_chown(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+24(FP)
	RET

// func libcFchown(fd uintptr, uid, gid uintptr) int64
TEXT ·libcFchown(SB), NOSPLIT, $0-32
	MOVQ fd+0(FP), DI
	MOVQ uid+8(FP), SI
	MOVQ gid+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_fchown(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+24(FP)
	RET

// func libcLchown(path uintptr, uid, gid uintptr) int64
TEXT ·libcLchown(SB), NOSPLIT, $0-32
	MOVQ path+0(FP), DI
	MOVQ uid+8(FP), SI
	MOVQ gid+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_lchown(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+24(FP)
	RET

// func libcTruncate(path uintptr, length uintptr) int64
TEXT ·libcTruncate(SB), NOSPLIT, $0-24
	MOVQ path+0(FP), DI
	MOVQ length+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_truncate(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+16(FP)
	RET

// func libcFtruncate(fd uintptr, length uintptr) int64
TEXT ·libcFtruncate(SB), NOSPLIT, $0-24
	MOVQ fd+0(FP), DI
	MOVQ length+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_ftruncate(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+16(FP)
	RET

// func libcUmask(mode uintptr) int64
TEXT ·libcUmask(SB), NOSPLIT, $0-16
	MOVQ mode+0(FP), DI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_umask(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+8(FP)
	RET

// func libcGetpid() int64
TEXT ·libcGetpid(SB), NOSPLIT, $0-8
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_getpid(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+0(FP)
	RET

// func libcGetppid() int64
TEXT ·libcGetppid(SB), NOSPLIT, $0-8
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_getppid(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+0(FP)
	RET

// func libcGetpgid(pid uintptr) int64
TEXT ·libcGetpgid(SB), NOSPLIT, $0-16
	MOVQ pid+0(FP), DI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_getpgid(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+8(FP)
	RET

// func libcGetpgrp() int64
TEXT ·libcGetpgrp(SB), NOSPLIT, $0-8
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_getpgrp(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+0(FP)
	RET

// func libcTcgetpgrp(fd uintptr) int64
TEXT ·libcTcgetpgrp(SB), NOSPLIT, $0-16
	MOVQ fd+0(FP), DI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_tcgetpgrp(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+8(FP)
	RET

// func libcTcsetpgrp(fd, pgid uintptr) int64
TEXT ·libcTcsetpgrp(SB), NOSPLIT, $0-24
	MOVQ fd+0(FP), DI
	MOVQ pgid+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_tcsetpgrp(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+16(FP)
	RET

// func libcGetuid() int64
TEXT ·libcGetuid(SB), NOSPLIT, $0-8
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_getuid(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+0(FP)
	RET

// func libcGeteuid() int64
TEXT ·libcGeteuid(SB), NOSPLIT, $0-8
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_geteuid(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+0(FP)
	RET

// func libcGetgid() int64
TEXT ·libcGetgid(SB), NOSPLIT, $0-8
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_getgid(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+0(FP)
	RET

// func libcGetegid() int64
TEXT ·libcGetegid(SB), NOSPLIT, $0-8
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_getegid(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+0(FP)
	RET

// func libcGetgroups(size uintptr, buf unsafe.Pointer) int64
TEXT ·libcGetgroups(SB), NOSPLIT, $0-24
	MOVQ size+0(FP), DI
	MOVQ buf+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_getgroups(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+16(FP)
	RET

// func libcSetgroups(n uintptr, buf unsafe.Pointer) int64
TEXT ·libcSetgroups(SB), NOSPLIT, $0-24
	MOVQ n+0(FP), DI
	MOVQ buf+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_setgroups(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+16(FP)
	RET

// func libcKill(pid, sig uintptr) int64
TEXT ·libcKill(SB), NOSPLIT, $0-24
	MOVQ pid+0(FP), DI
	MOVQ sig+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_kill(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+16(FP)
	RET

// func libcWait4(pid uintptr, status unsafe.Pointer, options, rusage uintptr) int64
TEXT ·libcWait4(SB), NOSPLIT, $0-40
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ pid+0(FP), DI
	MOVQ status+8(FP), SI
	MOVQ options+16(FP), DX
	MOVQ rusage+24(FP), CX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_wait4(SB)
	MOVQ	BX, SP
	MOVQ	AX, ret+32(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET

// func libcGettimeofday(tv unsafe.Pointer, tz uintptr) int64
TEXT ·libcGettimeofday(SB), NOSPLIT, $0-24
	MOVQ tv+0(FP), DI
	MOVQ tz+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_gettimeofday(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+16(FP)
	RET

// func libcGetpagesize() int64
TEXT ·libcGetpagesize(SB), NOSPLIT, $0-8
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_getpagesize(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+0(FP)
	RET

// func libcGetrandom(buf, n, flags uintptr) int64
TEXT ·libcGetrandom(SB), NOSPLIT, $0-32
	MOVQ buf+0(FP), DI
	MOVQ n+8(FP), SI
	MOVQ flags+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_getrandom(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+24(FP)
	RET

// func libcGethostname(buf unsafe.Pointer, n uintptr) int64
TEXT ·libcGethostname(SB), NOSPLIT, $0-24
	MOVQ buf+0(FP), DI
	MOVQ n+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_gethostname(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+16(FP)
	RET

// func libcUname(buf unsafe.Pointer) int64
TEXT ·libcUname(SB), NOSPLIT, $0-16
	MOVQ buf+0(FP), DI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_uname(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+8(FP)
	RET

// func libcUtimensat(dirfd uintptr, path uintptr, times unsafe.Pointer, flags uintptr) int64
TEXT ·libcUtimensat(SB), NOSPLIT, $0-40
	MOVQ dirfd+0(FP), DI
	MOVQ path+8(FP), SI
	MOVQ times+16(FP), DX
	MOVQ flags+24(FP), CX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_utimensat(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+32(FP)
	RET

// func libcGetrusage(who, rusage uintptr) int64
TEXT ·libcGetrusage(SB), NOSPLIT, $0-24
	MOVQ who+0(FP), DI
	MOVQ rusage+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_getrusage(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+16(FP)
	RET

// func libcGetpriority(which, who, prio uintptr) int64
TEXT ·libcGetpriority(SB), NOSPLIT, $0-32
	MOVQ which+0(FP), DI
	MOVQ who+8(FP), SI
	MOVQ prio+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_getpriority(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+24(FP)
	RET

// func libcSetpriority(which, who, prio uintptr) int64
TEXT ·libcSetpriority(SB), NOSPLIT, $0-32
	MOVQ which+0(FP), DI
	MOVQ who+8(FP), SI
	MOVQ prio+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_setpriority(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+24(FP)
	RET

// func libcGetrlimit(resource uintptr, lim unsafe.Pointer) int64
TEXT ·libcGetrlimit(SB), NOSPLIT, $0-24
	MOVQ resource+0(FP), DI
	MOVQ lim+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_getrlimit(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+16(FP)
	RET

// func libcSetrlimit(resource uintptr, lim unsafe.Pointer) int64
TEXT ·libcSetrlimit(SB), NOSPLIT, $0-24
	MOVQ resource+0(FP), DI
	MOVQ lim+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_setrlimit(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+16(FP)
	RET

// func libcGetdirentries(fd uintptr, buf unsafe.Pointer, n, base uintptr) int64
TEXT ·libcGetdirentries(SB), NOSPLIT, $0-40
	MOVQ fd+0(FP), DI
	MOVQ buf+8(FP), SI
	MOVQ n+16(FP), DX
	MOVQ base+24(FP), CX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_getdirentries(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+32(FP)
	RET

// func libcWritev(fd, iov, count uintptr) int64
TEXT ·libcWritev(SB), NOSPLIT, $0-32
	MOVQ fd+0(FP), DI
	MOVQ iov+8(FP), SI
	MOVQ count+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_writev(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+24(FP)
	RET

// func libcSocket(domain, typ, proto uintptr) int64
TEXT ·libcSocket(SB), NOSPLIT, $0-32
	MOVQ domain+0(FP), DI
	MOVQ typ+8(FP), SI
	MOVQ proto+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_socket(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+24(FP)
	RET

// func libcBind(fd uintptr, sa unsafe.Pointer, len uintptr) int64
TEXT ·libcBind(SB), NOSPLIT, $0-32
	MOVQ fd+0(FP), DI
	MOVQ sa+8(FP), SI
	MOVQ len+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_bind(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+24(FP)
	RET

// func libcConnect(fd uintptr, sa unsafe.Pointer, len uintptr) int64
TEXT ·libcConnect(SB), NOSPLIT, $0-32
	MOVQ fd+0(FP), DI
	MOVQ sa+8(FP), SI
	MOVQ len+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_connect(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+24(FP)
	RET

// func libcListen(fd uintptr, n uintptr) int64
TEXT ·libcListen(SB), NOSPLIT, $0-24
	MOVQ fd+0(FP), DI
	MOVQ n+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_listen(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+16(FP)
	RET

// func libcAccept(fd uintptr, sa unsafe.Pointer, len uintptr) int64
TEXT ·libcAccept(SB), NOSPLIT, $0-32
	MOVQ fd+0(FP), DI
	MOVQ sa+8(FP), SI
	MOVQ len+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_accept(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+24(FP)
	RET

// func libcGetsockname(fd uintptr, sa unsafe.Pointer, len uintptr) int64
TEXT ·libcGetsockname(SB), NOSPLIT, $0-32
	MOVQ fd+0(FP), DI
	MOVQ sa+8(FP), SI
	MOVQ len+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_getsockname(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+24(FP)
	RET

// func libcGetpeername(fd uintptr, sa unsafe.Pointer, len uintptr) int64
TEXT ·libcGetpeername(SB), NOSPLIT, $0-32
	MOVQ fd+0(FP), DI
	MOVQ sa+8(FP), SI
	MOVQ len+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_getpeername(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+24(FP)
	RET

// func libcSetsockopt(fd, level, name uintptr, val unsafe.Pointer, len uintptr) int64
TEXT ·libcSetsockopt(SB), NOSPLIT, $0-48
	MOVQ fd+0(FP), DI
	MOVQ level+8(FP), SI
	MOVQ name+16(FP), DX
	MOVQ val+24(FP), CX
	MOVQ len+32(FP), R8
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_setsockopt(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+40(FP)
	RET

// func libcGetsockopt(fd, level, name uintptr, val unsafe.Pointer, len uintptr) int64
TEXT ·libcGetsockopt(SB), NOSPLIT, $0-48
	MOVQ fd+0(FP), DI
	MOVQ level+8(FP), SI
	MOVQ name+16(FP), DX
	MOVQ val+24(FP), CX
	MOVQ len+32(FP), R8
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_getsockopt(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+40(FP)
	RET

// func libcSendto(fd uintptr, buf unsafe.Pointer, n, flags, to, len uintptr) int64
TEXT ·libcSendto(SB), NOSPLIT, $0-56
	MOVQ fd+0(FP), DI
	MOVQ buf+8(FP), SI
	MOVQ n+16(FP), DX
	MOVQ flags+24(FP), CX
	MOVQ to+32(FP), R8
	MOVQ len+40(FP), R9
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_sendto(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+48(FP)
	RET

// func libcRecvfrom(fd uintptr, buf unsafe.Pointer, n, flags, from, len uintptr) int64
TEXT ·libcRecvfrom(SB), NOSPLIT, $0-56
	MOVQ fd+0(FP), DI
	MOVQ buf+8(FP), SI
	MOVQ n+16(FP), DX
	MOVQ flags+24(FP), CX
	MOVQ from+32(FP), R8
	MOVQ len+40(FP), R9
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_recvfrom(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+48(FP)
	RET

// func libcShutdown(fd, how uintptr) int64
TEXT ·libcShutdown(SB), NOSPLIT, $0-24
	MOVQ fd+0(FP), DI
	MOVQ how+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_shutdown(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+16(FP)
	RET

// func libcOpenat(dirfd uintptr, path uintptr, flags, mode uintptr) int64
TEXT ·libcOpenat(SB), NOSPLIT, $0-40
	MOVQ dirfd+0(FP), DI
	MOVQ path+8(FP), SI
	MOVQ flags+16(FP), DX
	MOVQ mode+24(FP), CX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_openat(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+32(FP)
	RET

// func libcUnlinkat(dirfd, path, flags uintptr) int64
TEXT ·libcUnlinkat(SB), NOSPLIT, $0-32
	MOVQ dirfd+0(FP), DI
	MOVQ path+8(FP), SI
	MOVQ flags+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_unlinkat(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+24(FP)
	RET

// func libcMkdirat(dirfd, path, mode uintptr) int64
TEXT ·libcMkdirat(SB), NOSPLIT, $0-32
	MOVQ dirfd+0(FP), DI
	MOVQ path+8(FP), SI
	MOVQ mode+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_mkdirat(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+24(FP)
	RET

// func libcFchmodat(dirfd, path, mode, flags uintptr) int64
TEXT ·libcFchmodat(SB), NOSPLIT, $0-40
	MOVQ dirfd+0(FP), DI
	MOVQ path+8(FP), SI
	MOVQ mode+16(FP), DX
	MOVQ flags+24(FP), CX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_fchmodat(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+32(FP)
	RET

// func libcFchownat(dirfd, path, uid, gid, flags uintptr) int64
TEXT ·libcFchownat(SB), NOSPLIT, $0-48
	MOVQ dirfd+0(FP), DI
	MOVQ path+8(FP), SI
	MOVQ uid+16(FP), DX
	MOVQ gid+24(FP), CX
	MOVQ flags+32(FP), R8
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_fchownat(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+40(FP)
	RET

// func libcRenameat(olddirfd, oldpath, newdirfd, newpath uintptr) int64
TEXT ·libcRenameat(SB), NOSPLIT, $0-40
	MOVQ olddirfd+0(FP), DI
	MOVQ oldpath+8(FP), SI
	MOVQ newdirfd+16(FP), DX
	MOVQ newpath+24(FP), CX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_renameat(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+32(FP)
	RET

// func libcLinkat(olddirfd, oldpath, newdirfd, newpath, flags uintptr) int64
TEXT ·libcLinkat(SB), NOSPLIT, $0-48
	MOVQ olddirfd+0(FP), DI
	MOVQ oldpath+8(FP), SI
	MOVQ newdirfd+16(FP), DX
	MOVQ newpath+24(FP), CX
	MOVQ flags+32(FP), R8
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_linkat(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+40(FP)
	RET

// func libcSymlinkat(target, dirfd, linkpath uintptr) int64
TEXT ·libcSymlinkat(SB), NOSPLIT, $0-32
	MOVQ target+0(FP), DI
	MOVQ dirfd+8(FP), SI
	MOVQ linkpath+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_symlinkat(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+24(FP)
	RET

// func libcReadlinkat(dirfd, path, buf, n uintptr) int64
TEXT ·libcReadlinkat(SB), NOSPLIT, $0-40
	MOVQ dirfd+0(FP), DI
	MOVQ path+8(FP), SI
	MOVQ buf+16(FP), DX
	MOVQ n+24(FP), CX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_readlinkat(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+32(FP)
	RET

// func libcFaccessat(dirfd, path, mode, flags uintptr) int64
TEXT ·libcFaccessat(SB), NOSPLIT, $0-40
	MOVQ dirfd+0(FP), DI
	MOVQ path+8(FP), SI
	MOVQ mode+16(FP), DX
	MOVQ flags+24(FP), CX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_faccessat(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+32(FP)
	RET

// func libcMmap(addr, length, prot, flag, fd, pos uintptr) int64
TEXT ·libcMmap(SB), NOSPLIT, $0-56
	MOVQ addr+0(FP), DI
	MOVQ length+8(FP), SI
	MOVQ prot+16(FP), DX
	MOVQ flag+24(FP), CX
	MOVQ fd+32(FP), R8
	MOVQ pos+40(FP), R9
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_mmap(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+48(FP)
	RET

// func libcMunmap(addr, length uintptr) int64
TEXT ·libcMunmap(SB), NOSPLIT, $0-24
	MOVQ addr+0(FP), DI
	MOVQ length+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_munmap(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+16(FP)
	RET

// func libcSocketpair(domain, typ, proto uintptr, fds unsafe.Pointer) int64
TEXT ·libcSocketpair(SB), NOSPLIT, $0-40
	MOVQ domain+0(FP), DI
	MOVQ typ+8(FP), SI
	MOVQ proto+16(FP), DX
	MOVQ fds+24(FP), CX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_socketpair(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+32(FP)
	RET

// func libcSendfile(outfd, infd uintptr, offset unsafe.Pointer, count uintptr) int64
TEXT ·libcSendfile(SB), NOSPLIT, $0-40
	MOVQ outfd+0(FP), DI
	MOVQ infd+8(FP), SI
	MOVQ offset+16(FP), DX
	MOVQ count+24(FP), CX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_sendfile(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+32(FP)
	RET

// func libcRecvmsg(fd uintptr, msg unsafe.Pointer, flags uintptr) int64
TEXT ·libcRecvmsg(SB), NOSPLIT, $0-32
	MOVQ fd+0(FP), DI
	MOVQ msg+8(FP), SI
	MOVQ flags+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_recvmsg(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+24(FP)
	RET

// func libcSendmsg(fd uintptr, msg unsafe.Pointer, flags uintptr) int64
TEXT ·libcSendmsg(SB), NOSPLIT, $0-32
	MOVQ fd+0(FP), DI
	MOVQ msg+8(FP), SI
	MOVQ flags+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_sendmsg(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+24(FP)
	RET

// func libcExecve(path uintptr, argv, envp unsafe.Pointer) int64
TEXT ·libcExecve(SB), NOSPLIT, $0-32
	MOVQ path+0(FP), DI
	MOVQ argv+8(FP), SI
	MOVQ envp+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_execve(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+24(FP)
	RET

// func libcForkExec(request uintptr) int64
TEXT ·libcForkExec(SB), NOSPLIT, $0-16
	CALL	runtime·entersyscall<ABIInternal>(SB)
	MOVQ request+0(FP), DI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL go_hurd_fork_exec(SB)
	MOVQ	BX, SP
	MOVQ AX, ret+8(FP)
	CALL	runtime·exitsyscall<ABIInternal>(SB)
	RET
