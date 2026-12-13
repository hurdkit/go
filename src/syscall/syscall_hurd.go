// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build hurd

package syscall

// GNU/Hurd syscall layer.
//
// The Hurd exposes no raw syscall interface to user space: POSIX is
// implemented by libc on top of Mach IPC, so these wrappers call libc,
// the same model the runtime uses (see src/runtime/os_hurd.go). cgo
// cannot be used here: the code cgo generates imports syscall, which
// would be an import cycle, so the libc calls live in libc_hurd.c with
// assembly trampolines in syscall_hurd_amd64.s. Every helper returns
// the plain result on success or -errno on failure; the wrappers below
// turn negative results into Errno.
//
// Mach IPC itself is deliberately not used from Go (D2 in
// stuff/GOHURD.md); Mach access belongs to the C/MIG collector shim.

import (
	"internal/strconv"
	"sync"
	"unsafe"
)

// anyToSockaddr converts a raw sockaddr into the portable form,
// modeled on the BSD implementation (Hurd has no AF_LINK).
func anyToSockaddr(rsa *RawSockaddrAny) (Sockaddr, error) {
	switch rsa.Addr.Family {
	case AF_UNIX:
		pp := (*RawSockaddrUnix)(unsafe.Pointer(rsa))
		if pp.Len < 2 || pp.Len > SizeofSockaddrUnix {
			return nil, EINVAL
		}
		sa := new(SockaddrUnix)
		n := int(pp.Len) - 2
		for i := 0; i < n; i++ {
			if pp.Path[i] == 0 {
				n = i
				break
			}
		}
		sa.Name = string(unsafe.Slice((*byte)(unsafe.Pointer(&pp.Path[0])), n))
		return sa, nil

	case AF_INET:
		pp := (*RawSockaddrInet4)(unsafe.Pointer(rsa))
		sa := new(SockaddrInet4)
		p := (*[2]byte)(unsafe.Pointer(&pp.Port))
		sa.Port = int(p[0])<<8 + int(p[1])
		sa.Addr = pp.Addr
		return sa, nil

	case AF_INET6:
		pp := (*RawSockaddrInet6)(unsafe.Pointer(rsa))
		sa := new(SockaddrInet6)
		p := (*[2]byte)(unsafe.Pointer(&pp.Port))
		sa.Port = int(p[0])<<8 + int(p[1])
		sa.ZoneId = pp.Scope_id
		sa.Addr = pp.Addr
		return sa, nil
	}
	return nil, EAFNOSUPPORT
}

// sockaddr implementations for the Sockaddr interface, modeled on the
// BSD versions (Hurd sockaddrs carry the leading Len byte).

func (sa *SockaddrInet4) sockaddr() (unsafe.Pointer, _Socklen, error) {
	if sa.Port < 0 || sa.Port > 0xFFFF {
		return nil, 0, EINVAL
	}
	sa.raw.Len = SizeofSockaddrInet4
	sa.raw.Family = AF_INET
	p := (*[2]byte)(unsafe.Pointer(&sa.raw.Port))
	p[0] = byte(sa.Port >> 8)
	p[1] = byte(sa.Port)
	sa.raw.Addr = sa.Addr
	return unsafe.Pointer(&sa.raw), _Socklen(sa.raw.Len), nil
}

func (sa *SockaddrInet6) sockaddr() (unsafe.Pointer, _Socklen, error) {
	if sa.Port < 0 || sa.Port > 0xFFFF {
		return nil, 0, EINVAL
	}
	sa.raw.Len = SizeofSockaddrInet6
	sa.raw.Family = AF_INET6
	p := (*[2]byte)(unsafe.Pointer(&sa.raw.Port))
	p[0] = byte(sa.Port >> 8)
	p[1] = byte(sa.Port)
	sa.raw.Scope_id = sa.ZoneId
	sa.raw.Addr = sa.Addr
	return unsafe.Pointer(&sa.raw), _Socklen(sa.raw.Len), nil
}

func (sa *SockaddrUnix) sockaddr() (unsafe.Pointer, _Socklen, error) {
	name := sa.Name
	n := len(name)
	if n >= len(sa.raw.Path) || n == 0 {
		return nil, 0, EINVAL
	}
	sa.raw.Len = byte(3 + n) // 2 for Family, Len; 1 for NUL
	sa.raw.Family = AF_UNIX
	for i := 0; i < n; i++ {
		sa.raw.Path[i] = int8(name[i])
	}
	return unsafe.Pointer(&sa.raw), _Socklen(sa.raw.Len), nil
}

// ImplementsGetwd indicates that Getwd is implemented natively (the
// generic os.Getwd fast path uses it), matching the other Unix ports.
const ImplementsGetwd = true

// errnostr maps a raw Hurd errno value to its message. Hurd errno
// values are Mach-style (0x40000000 | index), too large to index the
// errors array the other Unix ports use, so zerrors_hurd_amd64.go
// provides a map keyed by the raw value instead.
func errnostr(e Errno) string {
	return errors[e]
}

// WaitStatus is the standard POSIX wait status encoding; the macros in
// <sys/wait.h> use the same layout (__W_EXITCODE = ret<<8|sig).
type WaitStatus uint32

func (w WaitStatus) Exited() bool    { return w&0x7F == 0 }
func (w WaitStatus) Signaled() bool  { return w&0x7F != 0 && w&0x7F != 0x7F }
func (w WaitStatus) Stopped() bool   { return w&0xFF == 0x7F }
func (w WaitStatus) Continued() bool { return w == 0xFFFF }
func (w WaitStatus) CoreDump() bool  { return w&0x80 != 0 }
func (w WaitStatus) ExitStatus() int {
	// A process that did not exit normally has no exit code.  Reporting
	// zero for it would make a signalled process look like a successful
	// one to callers such as os.ProcessState.Success.
	if !w.Exited() {
		return -1
	}
	return int(w>>8) & 0xFF
}
func (w WaitStatus) Signal() Signal     { return Signal(w & 0x7F) }
func (w WaitStatus) StopSignal() Signal { return Signal(w>>8) & 0xFF }
func (w WaitStatus) TrapCause() int     { return -1 }

func (w WaitStatus) String() string {
	switch {
	case w.Exited():
		return "exit status " + strconv.Itoa(w.ExitStatus())
	case w.Signaled():
		return "signal " + strconv.Itoa(int(w.Signal()))
	case w.Stopped():
		return "stopped (signal " + strconv.Itoa(int(w.StopSignal())) + ")"
	}
	return "wait status " + strconv.Itoa(int(w))
}

// AT_FDCWD is -100 in glibc; the generated const block skips
// underscore-prefixed names, so it is stated here.
const AT_FDCWD = -100

// The raw trap interface does not exist on Hurd (there is no syscall
// instruction to trap to; libc is the interface), so the Syscall
// family is stubbed with ENOSYS for API parity with the other Unix
// ports. Nothing in the port calls them: exec_unix.go routes hurd to
// execveLibc, and every operation goes through the libc trampolines
// below. Code that needs a raw trap on Hurd must use the typed
// wrappers instead.
const SYS_EXECVE = 0

// The uintptrkeepalive annotations match the other Unix ports: without
// them these stubs inline at call sites, and the compiler test
// live_uintptrkeepalive.go (which expects a real Syscall call keeping
// converted pointers alive) fails on Hurd. They are inert here since
// the bodies touch no arguments, but they keep the API contract and
// test expectations identical across ports.
//go:uintptrkeepalive
//go:nosplit
func Syscall(trap, a1, a2, a3 uintptr) (r1, r2 uintptr, err Errno) {
	return 0, 0, ENOSYS
}

//go:uintptrkeepalive
//go:nosplit
func Syscall6(trap, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno) {
	return 0, 0, ENOSYS
}

func RawSyscall(trap, a1, a2, a3 uintptr) (r1, r2 uintptr, err Errno) {
	return 0, 0, ENOSYS
}

func RawSyscall6(trap, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno) {
	return 0, 0, ENOSYS
}

// libc trampolines, implemented in syscall_hurd_amd64.s.

func libcOpen(path, flags, mode uintptr) int64
func libcClose(fd uintptr) int64
func libcRead(fd, buf, n uintptr) int64
func libcWrite(fd, buf, n uintptr) int64
func libcPread(fd, buf, n, off uintptr) int64
func libcPwrite(fd, buf, n, off uintptr) int64
func libcLseek(fd, off, whence uintptr) int64
func libcPipe(fds uintptr) int64
func libcPipe2(fds, flags uintptr) int64
func libcDup(fd uintptr) int64
func libcDup2(from, to uintptr) int64
func libcDup3(from, to, flags uintptr) int64
func libcFcntl(fd, cmd, arg uintptr) int64
func libcFcntlPtr(fd, cmd, arg uintptr) int64
func libcIoctl(fd, req, arg uintptr) int64
func libcFsync(fd uintptr) int64
func libcFstat(fd, st uintptr) int64
func libcStat(path, st uintptr) int64
func libcLstat(path, st uintptr) int64
func libcFstatat(fd, path, st, flags uintptr) int64
func libcRename(oldpath, newpath uintptr) int64
func libcMkdir(path, mode uintptr) int64
func libcMkfifo(path, mode uintptr) int64
func libcMknod(path, mode, dev uintptr) int64
func libcRmdir(path uintptr) int64
func libcUnlink(path uintptr) int64
func libcLink(oldpath, newpath uintptr) int64
func libcSymlink(target, link uintptr) int64
func libcReadlink(path, buf, n uintptr) int64
func libcChdir(path uintptr) int64
func libcFchdir(fd uintptr) int64
func libcGetcwd(buf, n uintptr) int64
func libcChmod(path, mode uintptr) int64
func libcFchmod(fd, mode uintptr) int64
func libcChown(path, uid, gid uintptr) int64
func libcFchown(fd, uid, gid uintptr) int64
func libcLchown(path, uid, gid uintptr) int64
func libcTruncate(path, length uintptr) int64
func libcFtruncate(fd, length uintptr) int64
func libcUmask(mode uintptr) int64
func libcGetpid() int64
func libcGetppid() int64
func libcGetpgid(pid uintptr) int64
func libcGetpgrp() int64
func libcTcgetpgrp(fd uintptr) int64
func libcTcsetpgrp(fd, pgid uintptr) int64
func libcGetuid() int64
func libcGeteuid() int64
func libcGetgid() int64
func libcGetegid() int64
func libcGetgroups(size, buf uintptr) int64
func libcSetgroups(n, buf uintptr) int64
func libcKill(pid, sig uintptr) int64
func libcWait4(pid, status, options, rusage uintptr) int64
func libcGettimeofday(tv, tz uintptr) int64
func libcGetpagesize() int64
func libcGetrandom(buf, n, flags uintptr) int64
func libcGethostname(buf, n uintptr) int64
func libcUname(buf uintptr) int64
func libcUtimensat(dirfd, path, times, flags uintptr) int64
func libcGetrusage(who, rusage uintptr) int64
func libcGetpriority(which, who, prio uintptr) int64
func libcSetpriority(which, who, prio uintptr) int64
func libcGetrlimit(resource, lim uintptr) int64
func libcSetrlimit(resource, lim uintptr) int64
func libcGetdirentries(fd, buf, n, base uintptr) int64
func libcOpenat(dirfd, path, flags, mode uintptr) int64
func libcUnlinkat(dirfd, path, flags uintptr) int64
func libcMkdirat(dirfd, path, mode uintptr) int64
func libcFchmodat(dirfd, path, mode, flags uintptr) int64
func libcFchownat(dirfd, path, uid, gid, flags uintptr) int64
func libcRenameat(olddirfd, oldpath, newdirfd, newpath uintptr) int64
func libcLinkat(olddirfd, oldpath, newdirfd, newpath, flags uintptr) int64
func libcSymlinkat(target, dirfd, linkpath uintptr) int64
func libcReadlinkat(dirfd, path, buf, n uintptr) int64
func libcFaccessat(dirfd, path, mode, flags uintptr) int64
func libcMmap(addr, length, prot, flag, fd, pos uintptr) int64
func libcMunmap(addr, length uintptr) int64
func libcFlock(fd, how uintptr) int64
func libcSocketpair(domain, typ, proto uintptr, fds unsafe.Pointer) int64
func libcSendfile(outfd, infd uintptr, offset unsafe.Pointer, count uintptr) int64
func libcWritev(fd, iov, count uintptr) int64
func libcSocket(domain, typ, proto uintptr) int64
func libcBind(fd, sa, len uintptr) int64
func libcConnect(fd, sa, len uintptr) int64
func libcListen(fd, n uintptr) int64
func libcAccept(fd, sa, len uintptr) int64
func libcAccept4(fd, sa, len, flags uintptr) int64
func libcGetsockname(fd, sa, len uintptr) int64
func libcGetpeername(fd, sa, len uintptr) int64
func libcSetsockopt(fd, level, name, val, len uintptr) int64
func libcGetsockopt(fd, level, name, val, len uintptr) int64
func libcSendto(fd, buf, n, flags, to, len uintptr) int64
func libcRecvmsg(fd, msg, flags uintptr) int64
func libcSendmsg(fd, msg, flags uintptr) int64
func libcRecvfrom(fd, buf, n, flags, from, len uintptr) int64
func libcShutdown(fd, how uintptr) int64
func libcExecve(path, argv, envp uintptr) int64
func libcForkExec(request uintptr) int64
func libcForkExecCred(request uintptr) int64

// SetLen sets the length of the iovec, matching the cmsg conventions
// of the other Unix ports.
func (iov *Iovec) SetLen(length int) {
	iov.Len = uint64(length)
}

// SetControllen sets the ancillary data length of the message header.
func (msg *Msghdr) SetControllen(length int) {
	msg.Controllen = uint32(length)
}

// SetLen sets the length of the control message, matching the cmsg
// conventions of the other Unix ports.
func (cmsg *Cmsghdr) SetLen(length int) {
	cmsg.Len = uint32(length)
}

// execveLibc is set here (rather than in exec_libc.go, which is
// aix/solaris only) because Exec on libc-based ports goes through libc.
func init() {
	execveLibc = execveLibcWrapper
}

func execveLibcWrapper(path *byte, argv **byte, envp **byte) error {
	r := libcExecve(uintptr(unsafe.Pointer(path)),
		uintptr(unsafe.Pointer(argv)),
		uintptr(unsafe.Pointer(envp)))
	if r < 0 {
		return Errno(-r)
	}
	return nil
}

// ---- File and directory operations ----

// oAccessMode masks the access mode bits of an open flag value. On Hurd the
// three access modes are O_RDONLY (1), O_WRONLY (2) and O_RDWR (3), unlike
// POSIX where O_RDONLY is 0.
const oAccessMode = O_WRONLY | O_RDWR

// openFlags completes an open flag value that selects no access mode. POSIX
// callers rely on O_RDONLY being 0, but Hurd's O_RDONLY is 1, so such a
// descriptor is opened with no access at all and every read on it fails with
// EBADF. Filling in O_RDONLY keeps those callers working.
func openFlags(flags int) int {
	if flags&oAccessMode == 0 {
		return flags | O_RDONLY
	}
	return flags
}

func Open(path string, mode int, perm uint32) (fd int, err error) {
	p, err := BytePtrFromString(path)
	if err != nil {
		return -1, err
	}
	r := libcOpen(uintptr(unsafe.Pointer(p)), uintptr(openFlags(mode)), uintptr(perm))
	if r < 0 {
		return -1, Errno(-r)
	}
	return int(r), nil
}

func Close(fd int) (err error) {
	forgetDirPos(fd)
	if r := libcClose(uintptr(fd)); r < 0 {
		return Errno(-r)
	}
	return nil
}

// hurdErrno boxes an errno as an error. The retryable errnos are returned
// as their package constants so that the compiler can use a static
// interface value: Hurd's asynchronous TCP delivery makes EAGAIN common
// on the hot read/write path, and boxing a dynamic errno would allocate on
// every retry.
func hurdErrno(e Errno) error {
	switch e {
	case EAGAIN:
		return EAGAIN
	case EINTR:
		return EINTR
	case EINPROGRESS:
		return EINPROGRESS
	}
	return e
}

func read(fd int, p []byte) (n int, err error) {
	if len(p) == 0 {
		return 0, nil
	}
	r := libcRead(uintptr(fd), uintptr(unsafe.Pointer(&p[0])), uintptr(len(p)))
	if r < 0 {
		return int(r), hurdErrno(Errno(-r))
	}
	return int(r), nil
}

func write(fd int, p []byte) (n int, err error) {
	if len(p) == 0 {
		return 0, nil
	}
	r := libcWrite(uintptr(fd), uintptr(unsafe.Pointer(&p[0])), uintptr(len(p)))
	if r < 0 {
		return int(r), hurdErrno(Errno(-r))
	}
	return int(r), nil
}

func pread(fd int, p []byte, offset int64) (n int, err error) {
	if len(p) == 0 {
		return 0, nil
	}
	r := libcPread(uintptr(fd), uintptr(unsafe.Pointer(&p[0])), uintptr(len(p)), uintptr(offset))
	if r < 0 {
		return int(r), Errno(-r)
	}
	return int(r), nil
}

func pwrite(fd int, p []byte, offset int64) (n int, err error) {
	if len(p) == 0 {
		return 0, nil
	}
	r := libcPwrite(uintptr(fd), uintptr(unsafe.Pointer(&p[0])), uintptr(len(p)), uintptr(offset))
	if r < 0 {
		return int(r), Errno(-r)
	}
	return int(r), nil
}

func readlen(fd int, p *byte, np int) (n int, err error) {
	r := libcRead(uintptr(fd), uintptr(unsafe.Pointer(p)), uintptr(np))
	if r < 0 {
		return int(r), Errno(-r)
	}
	return int(r), nil
}

func writelen(fd int, p *byte, np int) (n int, err error) {
	r := libcWrite(uintptr(fd), uintptr(unsafe.Pointer(p)), uintptr(np))
	if r < 0 {
		return int(r), Errno(-r)
	}
	return int(r), nil
}

func direntIno(buf []byte) (uint64, bool) {
	return readInt(buf, unsafe.Offsetof(Dirent{}.Ino), unsafe.Sizeof(Dirent{}.Ino))
}

func direntReclen(buf []byte) (uint64, bool) {
	return readInt(buf, unsafe.Offsetof(Dirent{}.Reclen), unsafe.Sizeof(Dirent{}.Reclen))
}

func direntNamlen(buf []byte) (uint64, bool) {
	return readInt(buf, unsafe.Offsetof(Dirent{}.Namlen), unsafe.Sizeof(Dirent{}.Namlen))
}

func Fsync(fd int) error {
	if r := libcFsync(uintptr(fd)); r < 0 {
		return Errno(-r)
	}
	return nil
}

func Fchdir(fd int) (err error) {
	if r := libcFchdir(uintptr(fd)); r < 0 {
		return Errno(-r)
	}
	return nil
}

func Seek(fd int, offset int64, whence int) (newoffset int64, err error) {
	if pos, ok := dirPosLookup(fd); ok {
		// The getdirentries emulation keeps the directory position in Go
		// instead of in the descriptor, so a seek has to be applied to the
		// tracked entry index. Like Linux, a directory may only be
		// rewound; any other seek fails with EISDIR.
		switch {
		case whence == 0 && offset == 0: // SEEK_SET
			dirPosSet(fd, 0)
			return 0, nil
		case whence == 1 && offset == 0: // SEEK_CUR
			return pos, nil
		}
		return 0, EISDIR
	}
	r := libcLseek(uintptr(fd), uintptr(offset), uintptr(whence))
	if r < 0 {
		return int64(r), Errno(-r)
	}
	return int64(r), nil
}

func Pipe(p []int) error {
	if len(p) != 2 {
		return EINVAL
	}
	var pp [2]int32
	r := libcPipe(uintptr(unsafe.Pointer(&pp[0])))
	if r < 0 {
		return Errno(-r)
	}
	p[0] = int(pp[0])
	p[1] = int(pp[1])
	return nil
}

// Pipe2 creates a pipe with flags (O_NONBLOCK/O_CLOEXEC) applied to
// both ends atomically, unlike Pipe followed by fcntl.
func Pipe2(p []int, flags int) error {
	if len(p) != 2 {
		return EINVAL
	}
	var pp [2]int32
	r := libcPipe2(uintptr(unsafe.Pointer(&pp[0])), uintptr(flags))
	if r < 0 {
		return Errno(-r)
	}
	p[0] = int(pp[0])
	p[1] = int(pp[1])
	return nil
}

func pipe() (r int, w int, err error) {
	var pp [2]int32
	ret := libcPipe(uintptr(unsafe.Pointer(&pp[0])))
	if ret < 0 {
		return 0, 0, Errno(-ret)
	}
	return int(pp[0]), int(pp[1]), nil
}

func Dup(fd int) (nfd int, err error) {
	r := libcDup(uintptr(fd))
	if r < 0 {
		return -1, Errno(-r)
	}
	return int(r), nil
}

func Dup2(from int, to int) (err error) {
	if r := libcDup2(uintptr(from), uintptr(to)); r < 0 {
		return Errno(-r)
	}
	forgetDirPos(to)
	return nil
}

func Dup3(from int, to int, flags int) (err error) {
	if r := libcDup3(uintptr(from), uintptr(to), uintptr(flags)); r < 0 {
		return Errno(-r)
	}
	forgetDirPos(to)
	return nil
}

func Fcntl(fd int, cmd int, arg int) (val int, err error) {
	r := libcFcntl(uintptr(fd), uintptr(cmd), uintptr(arg))
	if r < 0 {
		return 0, Errno(-r)
	}
	if cmd == F_DUPFD || cmd == F_DUPFD_CLOEXEC {
		forgetDirPos(int(r))
	}
	return int(r), nil
}

// Flock implements the flock(2) syscall.
func Flock(fd int, how int) error {
	if r := libcFlock(uintptr(fd), uintptr(how)); r < 0 {
		return Errno(-r)
	}
	return nil
}

func fcntl(fd int, cmd int, arg int) (val int, err error) {
	return Fcntl(fd, cmd, arg)
}

func Ioctl(fd int, req uint, arg uintptr) (err error) {
	if r := libcIoctl(uintptr(fd), uintptr(req), arg); r < 0 {
		return Errno(-r)
	}
	return nil
}

func Fstat(fd int, st *Stat_t) error {
	if r := libcFstat(uintptr(fd), uintptr(unsafe.Pointer(st))); r < 0 {
		return Errno(-r)
	}
	return nil
}

func Stat(path string, st *Stat_t) error {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	if r := libcStat(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(st))); r < 0 {
		return Errno(-r)
	}
	return nil
}

func Lstat(path string, st *Stat_t) error {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	if r := libcLstat(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(st))); r < 0 {
		return Errno(-r)
	}
	return nil
}

func Fstatat(fd int, path string, st *Stat_t, flags int) error {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	if r := libcFstatat(uintptr(fd), uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(st)), uintptr(flags)); r < 0 {
		return Errno(-r)
	}
	return nil
}

func Rename(oldpath string, newpath string) (err error) {
	o, err := BytePtrFromString(oldpath)
	if err != nil {
		return err
	}
	n, err := BytePtrFromString(newpath)
	if err != nil {
		return err
	}
	if r := libcRename(uintptr(unsafe.Pointer(o)), uintptr(unsafe.Pointer(n))); r < 0 {
		return Errno(-r)
	}
	return nil
}

func Mkdir(path string, mode uint32) (err error) {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	if r := libcMkdir(uintptr(unsafe.Pointer(p)), uintptr(mode)); r < 0 {
		return Errno(-r)
	}
	return nil
}

// Mknod creates a device file or FIFO at path. The mode argument
// carries the file type (S_IFREG, S_IFCHR, S_IFBLK, S_IFIFO, ...)
// plus permission bits; dev encodes the device numbers for device
// files and is ignored for regular files and FIFOs.
func Mknod(path string, mode uint32, dev uint64) (err error) {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	if r := libcMknod(uintptr(unsafe.Pointer(p)), uintptr(mode), uintptr(dev)); r < 0 {
		return Errno(-r)
	}
	return nil
}

// Mkfifo creates a FIFO (a named pipe) at path.
func Mkfifo(path string, mode uint32) (err error) {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	if r := libcMkfifo(uintptr(unsafe.Pointer(p)), uintptr(mode)); r < 0 {
		return Errno(-r)
	}
	return nil
}

func Rmdir(path string) (err error) {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	if r := libcRmdir(uintptr(unsafe.Pointer(p))); r < 0 {
		return Errno(-r)
	}
	return nil
}

func Unlink(path string) (err error) {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	if r := libcUnlink(uintptr(unsafe.Pointer(p))); r < 0 {
		return Errno(-r)
	}
	return nil
}

func Link(oldpath string, newpath string) (err error) {
	o, err := BytePtrFromString(oldpath)
	if err != nil {
		return err
	}
	n, err := BytePtrFromString(newpath)
	if err != nil {
		return err
	}
	if r := libcLink(uintptr(unsafe.Pointer(o)), uintptr(unsafe.Pointer(n))); r < 0 {
		return Errno(-r)
	}
	return nil
}

func Symlink(path string, link string) (err error) {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	l, err := BytePtrFromString(link)
	if err != nil {
		return err
	}
	if r := libcSymlink(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(l))); r < 0 {
		return Errno(-r)
	}
	return nil
}

func Readlink(path string, buf []byte) (n int, err error) {
	p, err := BytePtrFromString(path)
	if err != nil {
		return -1, err
	}
	if len(buf) == 0 {
		return 0, nil
	}
	r := libcReadlink(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if r < 0 {
		return int(r), Errno(-r)
	}
	return int(r), nil
}

func Chdir(path string) (err error) {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	if r := libcChdir(uintptr(unsafe.Pointer(p))); r < 0 {
		return Errno(-r)
	}
	return nil
}

func chdir(path uintptr) (err Errno) {
	if r := libcChdir(path); r < 0 {
		return Errno(-r)
	}
	return 0
}

func Getwd() (wd string, err error) {
	buf := make([]byte, 4096)
	r := libcGetcwd(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if r < 0 {
		return "", Errno(-r)
	}
	for i, b := range buf {
		if b == 0 {
			return string(buf[:i]), nil
		}
	}
	return string(buf), nil
}

func Chmod(path string, mode uint32) (err error) {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	if r := libcChmod(uintptr(unsafe.Pointer(p)), uintptr(mode)); r < 0 {
		return Errno(-r)
	}
	return nil
}

func Fchmod(fd int, mode uint32) (err error) {
	if r := libcFchmod(uintptr(fd), uintptr(mode)); r < 0 {
		return Errno(-r)
	}
	return nil
}

func Chown(path string, uid int, gid int) (err error) {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	if r := libcChown(uintptr(unsafe.Pointer(p)), uintptr(uid), uintptr(gid)); r < 0 {
		return Errno(-r)
	}
	return nil
}

func Fchown(fd int, uid int, gid int) (err error) {
	if r := libcFchown(uintptr(fd), uintptr(uid), uintptr(gid)); r < 0 {
		return Errno(-r)
	}
	return nil
}

func Lchown(path string, uid int, gid int) (err error) {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	if r := libcLchown(uintptr(unsafe.Pointer(p)), uintptr(uid), uintptr(gid)); r < 0 {
		return Errno(-r)
	}
	return nil
}

func Truncate(path string, length int64) (err error) {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	if r := libcTruncate(uintptr(unsafe.Pointer(p)), uintptr(length)); r < 0 {
		return Errno(-r)
	}
	return nil
}

func Ftruncate(fd int, length int64) (err error) {
	if r := libcFtruncate(uintptr(fd), uintptr(length)); r < 0 {
		return Errno(-r)
	}
	return nil
}

func Umask(mask int) (oldmask int) {
	return int(libcUmask(uintptr(mask)))
}

func Getpid() (pid int) { return int(libcGetpid()) }

func Getppid() (pid int) { return int(libcGetppid()) }

// Getpgid returns the process group ID of pid.
func Getpgid(pid int) (pgid int, err error) {
	r := libcGetpgid(uintptr(pid))
	if r < 0 {
		return 0, Errno(-r)
	}
	return int(r), nil
}

// Getpgrp returns the process group ID of the calling process.
func Getpgrp() (pgrp int) { return int(libcGetpgrp()) }

// Tcgetpgrp returns the foreground process group ID of the terminal
// associated with fd.
func Tcgetpgrp(fd int) (pgid int32, err error) {
	r := libcTcgetpgrp(uintptr(fd))
	if r < 0 {
		return -1, Errno(-r)
	}
	return int32(r), nil
}

// Tcsetpgrp sets the foreground process group ID of the terminal associated
// with fd to pgid.
func Tcsetpgrp(fd int, pgid int32) (err error) {
	if r := libcTcsetpgrp(uintptr(fd), uintptr(pgid)); r < 0 {
		return Errno(-r)
	}
	return nil
}

func Getuid() (uid int) { return int(libcGetuid()) }

func Geteuid() (uid int) { return int(libcGeteuid()) }

func Getgid() (gid int) { return int(libcGetgid()) }

func Getegid() (gid int) { return int(libcGetegid()) }

func Getgroups() (gids []int, err error) {
	n := libcGetgroups(0, 0)
	if n < 0 {
		return nil, Errno(-n)
	}
	if n == 0 {
		return nil, nil
	}
	buf := make([]int32, n)
	r := libcGetgroups(uintptr(n), uintptr(unsafe.Pointer(&buf[0])))
	if r < 0 {
		return nil, Errno(-r)
	}
	gids = make([]int, r)
	for i, g := range buf[:r] {
		gids[i] = int(g)
	}
	return gids, nil
}

func Setgroups(gids []int) error {
	if len(gids) == 0 {
		if r := libcSetgroups(0, 0); r < 0 {
			return Errno(-r)
		}
		return nil
	}
	buf := make([]int32, len(gids))
	for i, g := range gids {
		buf[i] = int32(g)
	}
	if r := libcSetgroups(uintptr(len(gids)), uintptr(unsafe.Pointer(&buf[0]))); r < 0 {
		return Errno(-r)
	}
	return nil
}

func Kill(pid int, sig Signal) (err error) {
	if r := libcKill(uintptr(pid), uintptr(sig)); r < 0 {
		return Errno(-r)
	}
	return nil
}

func Wait4(pid int, wstatus *WaitStatus, options int, rusage *Rusage) (wpid int, err error) {
	var ru uintptr
	if rusage != nil {
		ru = uintptr(unsafe.Pointer(rusage))
	}
	var ws int32
	r := libcWait4(uintptr(pid), uintptr(unsafe.Pointer(&ws)), uintptr(options), ru)
	if r < 0 {
		return 0, Errno(-r)
	}
	*wstatus = WaitStatus(ws)
	return int(r), nil
}

func Gettimeofday(tv *Timeval) error {
	if r := libcGettimeofday(uintptr(unsafe.Pointer(tv)), 0); r < 0 {
		return Errno(-r)
	}
	return nil
}

func Gethostname(buf []byte) (n int, err error) {
	if len(buf) == 0 {
		return 0, EINVAL
	}
	if r := libcGethostname(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf))); r < 0 {
		return 0, Errno(-r)
	}
	for i, b := range buf {
		if b == 0 {
			return i, nil
		}
	}
	return len(buf), nil
}

func Uname(buf *Utsname) (err error) {
	if r := libcUname(uintptr(unsafe.Pointer(buf))); r < 0 {
		return Errno(-r)
	}
	return nil
}

func utimensat(dirfd int, path string, times *[2]Timespec, flag int) error {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	r := libcUtimensat(uintptr(dirfd), uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(times)), uintptr(flag))
	if r < 0 {
		return Errno(-r)
	}
	return nil
}

func UtimesNano(path string, ts []Timespec) error {
	if len(ts) != 2 {
		return EINVAL
	}
	return utimensat(AT_FDCWD, path, (*[2]Timespec)(unsafe.Pointer(&ts[0])), 0)
}

func Getrusage(who int, rusage *Rusage) error {
	if r := libcGetrusage(uintptr(who), uintptr(unsafe.Pointer(rusage))); r < 0 {
		return Errno(-r)
	}
	return nil
}

// Getpriority returns the scheduling priority of the process, process group,
// or user selected by which and who.
func Getpriority(which int, who int) (prio int, err error) {
	var value int32
	r := libcGetpriority(uintptr(which), uintptr(who), uintptr(unsafe.Pointer(&value)))
	if r < 0 {
		return 0, Errno(-r)
	}
	return int(value), nil
}

// Setpriority sets the scheduling priority of the process, process group, or
// user selected by which and who.
func Setpriority(which int, who int, prio int) (err error) {
	if r := libcSetpriority(uintptr(which), uintptr(who), uintptr(prio)); r < 0 {
		return Errno(-r)
	}
	return nil
}

func Getrlimit(resource int, lim *Rlimit) (err error) {
	if r := libcGetrlimit(uintptr(resource), uintptr(unsafe.Pointer(lim))); r < 0 {
		return Errno(-r)
	}
	return nil
}

func getrlimit(resource int, lim *Rlimit) (err error) { return Getrlimit(resource, lim) }
func setrlimit(resource int, lim *Rlimit) (err error) {
	if r := libcSetrlimit(uintptr(resource), uintptr(unsafe.Pointer(lim))); r < 0 {
		return Errno(-r)
	}
	return nil
}

// dirPos remembers how far each open directory fd has been read. The
// getdirentries emulation restarts a fresh DIR stream on every call, so the
// resume index must come from Go. Entries are dropped when the fd is closed
// or overwritten by dup: fd numbers are recycled, and a stale index would
// make a newly opened directory resume mid-stream (or at EOF), which the
// module index exposed as missing std packages.
var (
	dirPosMu sync.Mutex
	dirPos   = make(map[int]int64)
)

func dirPosGet(fd int) int64 {
	dirPosMu.Lock()
	defer dirPosMu.Unlock()
	return dirPos[fd]
}

// dirPosLookup returns the tracked read position of fd and whether fd is
// known to be a directory that Go has been reading.
func dirPosLookup(fd int) (int64, bool) {
	dirPosMu.Lock()
	defer dirPosMu.Unlock()
	pos, ok := dirPos[fd]
	return pos, ok
}

func dirPosSet(fd int, pos int64) {
	dirPosMu.Lock()
	dirPos[fd] = pos
	dirPosMu.Unlock()
}

func forgetDirPos(fd int) {
	dirPosMu.Lock()
	delete(dirPos, fd)
	dirPosMu.Unlock()
}

func ReadDirent(fd int, buf []byte) (n int, err error) {
	if len(buf) == 0 {
		return 0, nil
	}
	base := dirPosGet(fd)
	r := libcGetdirentries(uintptr(fd), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), uintptr(unsafe.Pointer(&base)))
	if r < 0 {
		return int(r), Errno(-r)
	}
	dirPosSet(fd, base)
	return int(r), nil
}

// Getdirentries reads directory entries into buf, in the BSD
// getdirentries format, resuming at *basep. Hurd glibc's
// getdirentries is an always-failing stub, so this rides the same
// readdir emulation as ReadDirent: the resume index travels through
// *basep directly (instead of the fd-keyed table ReadDirent uses),
// matching the BSD contract other ports expose.
func Getdirentries(fd int, buf []byte, basep *uintptr) (n int, err error) {
	if len(buf) == 0 {
		return 0, nil
	}
	base := int64(*basep)
	r := libcGetdirentries(uintptr(fd), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), uintptr(unsafe.Pointer(&base)))
	if r < 0 {
		return int(r), Errno(-r)
	}
	*basep = uintptr(base)
	return int(r), nil
}

// GetRandom implements the getrandom(2) syscall over libc.
func GetRandom(p []byte, flags int) (n int, err error) {
	if len(p) == 0 {
		return 0, nil
	}
	r := libcGetrandom(uintptr(unsafe.Pointer(&p[0])), uintptr(len(p)), uintptr(flags))
	if r < 0 {
		return 0, Errno(-r)
	}
	return int(r), nil
}

// ---- Sockets ----

func Accept(fd int) (nfd int, sa Sockaddr, err error) {
	var rsa RawSockaddrAny
	var len _Socklen = SizeofSockaddrAny
	nfd, err = accept(fd, &rsa, &len)
	if err != nil {
		return
	}
	if len > SizeofSockaddrAny {
		len = SizeofSockaddrAny
	}
	sa, err = anyToSockaddr(&rsa)
	if err != nil {
		Close(nfd)
		return 0, nil, err
	}
	return
}

// Accept4 is accept with SOCK_NONBLOCK/SOCK_CLOEXEC flags applied to
// the new descriptor atomically.
func Accept4(fd, flags int) (nfd int, sa Sockaddr, err error) {
	var rsa RawSockaddrAny
	var len _Socklen = SizeofSockaddrAny
	nfd, err = accept4(fd, &rsa, &len, flags)
	if err != nil {
		return
	}
	if len > SizeofSockaddrAny {
		len = SizeofSockaddrAny
	}
	sa, err = anyToSockaddr(&rsa)
	if err != nil {
		Close(nfd)
		return 0, nil, err
	}
	return
}

func accept4(fd int, rsa *RawSockaddrAny, len *_Socklen, flags int) (nfd int, err error) {
	var l uint32
	if len != nil {
		l = uint32(*len)
	}
	r := libcAccept4(uintptr(fd), uintptr(unsafe.Pointer(rsa)), uintptr(unsafe.Pointer(&l)), uintptr(flags))
	if len != nil {
		*len = _Socklen(l)
	}
	if r < 0 {
		return -1, Errno(-r)
	}
	return int(r), nil
}

func Shutdown(fd int, how int) error {
	return shutdown(fd, how)
}

//go:linkname writev
func writev(fd int, iovs []Iovec) (uintptr, error) {
	if len(iovs) == 0 {
		return 0, nil
	}
	r := libcWritev(uintptr(fd), uintptr(unsafe.Pointer(&iovs[0])), uintptr(len(iovs)))
	if r < 0 {
		return 0, Errno(-r)
	}
	return uintptr(r), nil
}

func socket(domain, typ, proto int) (fd int, err error) {
	r := libcSocket(uintptr(domain), uintptr(typ), uintptr(proto))
	if r < 0 {
		return -1, Errno(-r)
	}
	return int(r), nil
}

func bind(fd int, p unsafe.Pointer, length _Socklen) (err error) {
	if r := libcBind(uintptr(fd), uintptr(p), uintptr(length)); r < 0 {
		return Errno(-r)
	}
	return nil
}

func connect(fd int, p unsafe.Pointer, length _Socklen) (err error) {
	if r := libcConnect(uintptr(fd), uintptr(p), uintptr(length)); r < 0 {
		return Errno(-r)
	}
	return nil
}

func listen(fd int, n int) (err error) {
	if r := libcListen(uintptr(fd), uintptr(n)); r < 0 {
		return Errno(-r)
	}
	return nil
}

// Listen implements the listen(2) syscall.
func Listen(s int, backlog int) error {
	return listen(s, backlog)
}

func accept(fd int, rsa *RawSockaddrAny, len *_Socklen) (nfd int, err error) {
	var l uint32
	if len != nil {
		l = uint32(*len)
	}
	r := libcAccept(uintptr(fd), uintptr(unsafe.Pointer(rsa)), uintptr(unsafe.Pointer(&l)))
	if len != nil {
		*len = _Socklen(l)
	}
	if r < 0 {
		return -1, Errno(-r)
	}
	return int(r), nil
}

func getsockname(fd int, rsa *RawSockaddrAny, len *_Socklen) (err error) {
	var l uint32
	if len != nil {
		l = uint32(*len)
	}
	r := libcGetsockname(uintptr(fd), uintptr(unsafe.Pointer(rsa)), uintptr(unsafe.Pointer(&l)))
	if len != nil {
		*len = _Socklen(l)
	}
	if r < 0 {
		return Errno(-r)
	}
	return nil
}

func getpeername(fd int, rsa *RawSockaddrAny, len *_Socklen) (err error) {
	var l uint32
	if len != nil {
		l = uint32(*len)
	}
	r := libcGetpeername(uintptr(fd), uintptr(unsafe.Pointer(rsa)), uintptr(unsafe.Pointer(&l)))
	if len != nil {
		*len = _Socklen(l)
	}
	if r < 0 {
		return Errno(-r)
	}
	return nil
}

// Getsockname implements the getsockname(2) syscall.
func Getsockname(fd int) (sa Sockaddr, err error) {
	var rsa RawSockaddrAny
	var len _Socklen = SizeofSockaddrAny
	if err = getsockname(fd, &rsa, &len); err != nil {
		return
	}
	return anyToSockaddr(&rsa)
}

func setsockopt(fd int, level int, name int, val unsafe.Pointer, vallen uintptr) (err error) {
	if r := libcSetsockopt(uintptr(fd), uintptr(level), uintptr(name), uintptr(val), vallen); r < 0 {
		return Errno(-r)
	}
	return nil
}

func getsockopt(fd int, level int, name int, val unsafe.Pointer, vallen *_Socklen) (err error) {
	var l uint32
	if vallen != nil {
		l = uint32(*vallen)
	}
	r := libcGetsockopt(uintptr(fd), uintptr(level), uintptr(name), uintptr(val), uintptr(unsafe.Pointer(&l)))
	if vallen != nil {
		*vallen = _Socklen(l)
	}
	if r < 0 {
		return Errno(-r)
	}
	return nil
}

func sendto(fd int, p []byte, flags int, to unsafe.Pointer, l _Socklen) (err error) {
	var b uintptr
	if len(p) > 0 {
		b = uintptr(unsafe.Pointer(&p[0]))
	}
	r := libcSendto(uintptr(fd), b, uintptr(len(p)), uintptr(flags), uintptr(to), uintptr(l))
	if r < 0 {
		return Errno(-r)
	}
	return nil
}

func recvfrom(fd int, p []byte, flags int, from *RawSockaddrAny, fromlen *_Socklen) (n int, err error) {
	var b uintptr
	if len(p) > 0 {
		b = uintptr(unsafe.Pointer(&p[0]))
	}
	var l uint32
	if fromlen != nil {
		l = uint32(*fromlen)
	}
	var f uintptr
	if from != nil {
		f = uintptr(unsafe.Pointer(from))
	}
	r := libcRecvfrom(uintptr(fd), b, uintptr(len(p)), uintptr(flags), f, uintptr(unsafe.Pointer(&l)))
	if fromlen != nil {
		*fromlen = _Socklen(l)
	}
	if r < 0 {
		return int(r), Errno(-r)
	}
	return int(r), nil
}

func recvmsgRaw(fd int, p, oob []byte, flags int, rsa *RawSockaddrAny) (n, oobn int, recvflags int, err error) {
	var msg Msghdr
	msg.Name = (*byte)(unsafe.Pointer(rsa))
	msg.Namelen = uint32(SizeofSockaddrAny)
	var iov Iovec
	if len(p) > 0 {
		iov.Base = &p[0]
		iov.SetLen(len(p))
	}
	var dummy byte
	if len(oob) > 0 {
		// receive at least one normal byte
		if len(p) == 0 {
			iov.Base = &dummy
			iov.SetLen(1)
		}
		msg.Control = &oob[0]
		msg.SetControllen(len(oob))
	}
	msg.Iov = &iov
	msg.Iovlen = 1
	if n, err = recvmsg(fd, &msg, flags); err != nil {
		return
	}
	oobn = int(msg.Controllen)
	recvflags = int(msg.Flags)
	return
}

func sendmsgN(fd int, p, oob []byte, ptr unsafe.Pointer, salen _Socklen, flags int) (n int, err error) {
	var msg Msghdr
	msg.Name = (*byte)(ptr)
	msg.Namelen = uint32(salen)
	var iov Iovec
	if len(p) > 0 {
		iov.Base = &p[0]
		iov.SetLen(len(p))
	}
	var dummy byte
	if len(oob) > 0 {
		// send at least one normal byte
		if len(p) == 0 {
			iov.Base = &dummy
			iov.SetLen(1)
		}
		msg.Control = &oob[0]
		msg.SetControllen(len(oob))
	}
	msg.Iov = &iov
	msg.Iovlen = 1
	n, err = sendmsg(fd, &msg, flags)
	if err != nil {
		return
	}
	if len(oob) > 0 && len(p) == 0 {
		n = 0
	}
	return
}

func recvmsg(fd int, msg *Msghdr, flags int) (n int, err error) {
	r := libcRecvmsg(uintptr(fd), uintptr(unsafe.Pointer(msg)), uintptr(flags))
	if r < 0 {
		return int(r), Errno(-r)
	}
	return int(r), nil
}

func sendmsg(fd int, msg *Msghdr, flags int) (n int, err error) {
	r := libcSendmsg(uintptr(fd), uintptr(unsafe.Pointer(msg)), uintptr(flags))
	if r < 0 {
		return int(r), Errno(-r)
	}
	return int(r), nil
}

func socketpair(domain, typ, proto int, fd *[2]int32) (err error) {
	r := libcSocketpair(uintptr(domain), uintptr(typ), uintptr(proto), unsafe.Pointer(fd))
	if r < 0 {
		return Errno(-r)
	}
	return nil
}

func sendfile(outfd int, infd int, offset *int64, count int) (written int, err error) {
	r := libcSendfile(uintptr(outfd), uintptr(infd), unsafe.Pointer(offset), uintptr(count))
	if r < 0 {
		return int(r), Errno(-r)
	}
	return int(r), nil
}

func Openat(dirfd int, path string, flags int, mode uint32) (fd int, err error) {
	p, err := BytePtrFromString(path)
	if err != nil {
		return -1, err
	}
	r := libcOpenat(uintptr(dirfd), uintptr(unsafe.Pointer(p)), uintptr(openFlags(flags)), uintptr(mode))
	if r < 0 {
		return -1, Errno(-r)
	}
	return int(r), nil
}

func Unlinkat(dirfd int, path string, flags int) error {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	if r := libcUnlinkat(uintptr(dirfd), uintptr(unsafe.Pointer(p)), uintptr(flags)); r < 0 {
		return Errno(-r)
	}
	return nil
}

func Mkdirat(dirfd int, path string, mode uint32) error {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	if r := libcMkdirat(uintptr(dirfd), uintptr(unsafe.Pointer(p)), uintptr(mode)); r < 0 {
		return Errno(-r)
	}
	return nil
}

func Fchmodat(dirfd int, path string, mode uint32, flags int) error {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	if r := libcFchmodat(uintptr(dirfd), uintptr(unsafe.Pointer(p)), uintptr(mode), uintptr(flags)); r < 0 {
		return Errno(-r)
	}
	return nil
}

func Fchownat(dirfd int, path string, uid int, gid int, flags int) error {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	if r := libcFchownat(uintptr(dirfd), uintptr(unsafe.Pointer(p)), uintptr(uid), uintptr(gid), uintptr(flags)); r < 0 {
		return Errno(-r)
	}
	return nil
}

func Renameat(olddirfd int, oldpath string, newdirfd int, newpath string) error {
	o, err := BytePtrFromString(oldpath)
	if err != nil {
		return err
	}
	n, err := BytePtrFromString(newpath)
	if err != nil {
		return err
	}
	if r := libcRenameat(uintptr(olddirfd), uintptr(unsafe.Pointer(o)), uintptr(newdirfd), uintptr(unsafe.Pointer(n))); r < 0 {
		return Errno(-r)
	}
	return nil
}

func Linkat(olddirfd int, oldpath string, newdirfd int, newpath string, flag int) error {
	o, err := BytePtrFromString(oldpath)
	if err != nil {
		return err
	}
	n, err := BytePtrFromString(newpath)
	if err != nil {
		return err
	}
	if r := libcLinkat(uintptr(olddirfd), uintptr(unsafe.Pointer(o)), uintptr(newdirfd), uintptr(unsafe.Pointer(n)), uintptr(flag)); r < 0 {
		return Errno(-r)
	}
	return nil
}

func Symlinkat(target string, dirfd int, link string) error {
	t, err := BytePtrFromString(target)
	if err != nil {
		return err
	}
	l, err := BytePtrFromString(link)
	if err != nil {
		return err
	}
	if r := libcSymlinkat(uintptr(unsafe.Pointer(t)), uintptr(dirfd), uintptr(unsafe.Pointer(l))); r < 0 {
		return Errno(-r)
	}
	return nil
}

func Readlinkat(dirfd int, path string, buf []byte) (n int, err error) {
	p, err := BytePtrFromString(path)
	if err != nil {
		return -1, err
	}
	if len(buf) == 0 {
		return 0, nil
	}
	r := libcReadlinkat(uintptr(dirfd), uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if r < 0 {
		return int(r), Errno(-r)
	}
	return int(r), nil
}

func Faccessat(dirfd int, path string, mode uint32, flags int) error {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	if r := libcFaccessat(uintptr(dirfd), uintptr(unsafe.Pointer(p)), uintptr(mode), uintptr(flags)); r < 0 {
		return Errno(-r)
	}
	return nil
}

func mmap(addr uintptr, length uintptr, prot int, flag int, fd int, pos int64) (ret uintptr, err error) {
	r := libcMmap(addr, length, uintptr(prot), uintptr(flag), uintptr(fd), uintptr(pos))
	if r < 0 {
		return 0, Errno(-r)
	}
	return uintptr(r), nil
}

func munmap(addr uintptr, length uintptr) (err error) {
	if r := libcMunmap(addr, length); r < 0 {
		return Errno(-r)
	}
	return nil
}

var mapper = &mmapper{
	active: make(map[*byte][]byte),
	mmap:   mmap,
	munmap: munmap,
}

func Mmap(fd int, offset int64, length int, prot int, flags int) (data []byte, err error) {
	return mapper.Mmap(fd, offset, length, prot, flags)
}

func Munmap(b []byte) (err error) {
	return mapper.Munmap(b)
}

func setTimespec(sec, nsec int64) Timespec {
	return Timespec{Sec: sec, Nsec: nsec}
}

func setTimeval(sec, usec int64) Timeval {
	return Timeval{Sec: sec, Usec: usec}
}

func shutdown(fd int, how int) (err error) {
	if r := libcShutdown(uintptr(fd), uintptr(how)); r < 0 {
		return Errno(-r)
	}
	return nil
}
