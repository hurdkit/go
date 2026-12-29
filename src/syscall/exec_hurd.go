// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build hurd

package syscall

// Process creation on Hurd runs through libc posix_spawn(3): Hurd glibc
// has no futex and HTL owns the thread machinery, so an in-process fork
// from a multithreaded Go program is avoided for ordinary spawns (see
// stuff/GOHURD.md S5). libc_hurd.c's go_hurd_fork_exec wires the file
// descriptor map, cwd, controlling terminal, session, and process group
// through posix_spawn file actions and attributes.
//
// posix_spawn cannot change the child's credentials or root directory,
// so requests carrying SysProcAttr.Credential or Chroot take the
// fork+exec helper go_hurd_fork_exec_cred instead. Hurd fork is
// RPC-based and glibc prepares the malloc state across fork
// (sysdeps/mach/hurd/_Fork.c), and all child-side work runs in C, so the
// forked child never returns to Go code.

import (
	"runtime"
	"unsafe"
)

// libcSpawnRequest mirrors struct go_hurd_spawn_request in
// syscall/hurd/libc_hurd.c. The C helper receives one pointer so its
// calling convention does not depend on stack argument alignment.
type libcSpawnRequest struct {
	path    uintptr
	argv    uintptr
	envp    uintptr
	fds     uintptr
	nfds    uintptr
	dir     uintptr
	setsid  uintptr
	setpgid uintptr
	pgid    uintptr
	ctty    uintptr
	sigmask uintptr
	result  uintptr
}

// libcSpawnCredRequest mirrors struct go_hurd_spawn_cred_request in
// syscall/hurd/libc_hurd.c. The C helper receives one pointer so its
// calling convention does not depend on stack argument alignment.
type libcSpawnCredRequest struct {
	path        uintptr
	argv        uintptr
	envp        uintptr
	fds         uintptr
	nfds        uintptr
	dir         uintptr
	chroot      uintptr
	setsid      uintptr
	setpgid     uintptr
	pgid        uintptr
	foreground  uintptr
	ctty        uintptr
	haveCred    uintptr
	uid         uintptr
	gid         uintptr
	noSetGroups uintptr
	groups      uintptr
	ngroups     uintptr
	errpipe     uintptr
	noctty      uintptr
	setctty     uintptr
}

// forkExecPipe opens a pipe whose ends are close-on-exec, so a successful
// exec in the child closes the write end and signals readiness to the
// parent. Modeled on forkpipe.go (aix/darwin), which is the non-atomic
// variant; hurd has no pipe2-with-O_CLOEXEC guarantee to rely on here.
func forkExecPipe(p []int) error {
	err := Pipe(p)
	if err != nil {
		return err
	}
	CloseOnExec(p[0])
	CloseOnExec(p[1])
	return nil
}

func acquireForkLock() { ForkLock.Lock() }
func releaseForkLock() { ForkLock.Unlock() }

type SysProcAttr struct {
	Chroot     string      // Chroot.
	Credential *Credential // Credential.
	Setsid     bool        // Create session.
	// Setpgid sets the process group ID of the child to Pgid,
	// or, if Pgid == 0, to the new child's process ID.
	Setpgid bool
	// Setctty sets the controlling terminal of the child to
	// file descriptor Ctty. Ctty must be a descriptor number
	// in the child process: an index into ProcAttr.Files.
	Setctty bool
	Noctty  bool // Detach fd 0 from controlling terminal
	Ctty    int  // Controlling TTY fd
	// Foreground places the child process group in the foreground.
	// This implies Setpgid. The Ctty field must be set to
	// the descriptor of the controlling TTY.
	Foreground bool
	Pgid       int // Child's process group ID if Setpgid.
}

// forkAndExecFailureCleanup releases parent-side resources after a failed
// spawn. posix_spawn leaves nothing to release on failure.
func forkAndExecFailureCleanup(attr *ProcAttr, sys *SysProcAttr) {
}

// spawnWideFileThreshold routes wide descriptor tables through the
// fork+exec helper instead of posix_spawn. glibc's Hurd spawni copies
// the parent descriptor table into alloca arrays and retains a copy
// per expansion; at widths past a few hundred targets it intermittently
// wedges the spawn worker (parent spins in system time inside the
// join, no child appears) in multi-threaded Go processes, while the
// fork helper's child does real dup2 shuffling with no table copies.
// 64 keeps every ordinary spawn on the spawn path.
const spawnWideFileThreshold = 64

func forkAndExecInChild(argv0 *byte, argv, envv []*byte, chroot *byte, dir *byte, attr *ProcAttr, sys *SysProcAttr, pipe int) (pid int, err1 Errno) {
	// posix_spawn cannot change credentials or root directory, detach
	// fd 0 from the controlling terminal (Noctty), or safely wire very
	// wide descriptor tables (see spawnWideFileThreshold); those take
	// the fork+exec helper, whose child performs each step directly.
	if chroot != nil || sys.Credential != nil || sys.Noctty || sys.Setctty || len(attr.Files) > spawnWideFileThreshold {
		return forkAndExecInChildCred(argv0, argv, envv, chroot, dir, attr, sys, pipe)
	}

	// posix_spawn requires NULL-terminated argv/envv.
	cargv := make([]unsafe.Pointer, len(argv)+1)
	for i, a := range argv {
		cargv[i] = unsafe.Pointer(a)
	}
	cenvv := make([]unsafe.Pointer, len(envv)+1)
	for i, e := range envv {
		cenvv[i] = unsafe.Pointer(e)
	}

	fds := make([]int32, len(attr.Files))
	for i, fd := range attr.Files {
		fds[i] = int32(fd)
	}
	var fdp unsafe.Pointer
	if len(fds) > 0 {
		fdp = unsafe.Pointer(&fds[0])
	}

	var dirp unsafe.Pointer
	if dir != nil {
		dirp = unsafe.Pointer(dir)
	}

	// Hurd's glibc builds the path it records for the new process from the
	// working directory of the process that called posix_spawn, ignoring the
	// chdir file action.  A relative program path would therefore be
	// recorded, and reported by /proc/self/exe, relative to the parent's
	// directory instead of the child's.  Hand posix_spawn an absolute path.
	pathp, err := BytePtrFromString(spawnProgramPath(cString(argv0), cString(dir)))
	if err != nil {
		return 0, EINVAL
	}

	setsid := 0
	if sys.Setsid {
		setsid = 1
	}
	setpgid := 0
	if sys.Setpgid || sys.Foreground {
		setpgid = 1
	}
	ctty := -1
	if sys.Setctty || sys.Foreground {
		ctty = sys.Ctty
	}

	request := libcSpawnRequest{
		path:    uintptr(unsafe.Pointer(pathp)),
		argv:    uintptr(unsafe.Pointer(&cargv[0])),
		envp:    uintptr(unsafe.Pointer(&cenvv[0])),
		fds:     uintptr(fdp),
		nfds:    uintptr(len(fds)),
		dir:     uintptr(dirp),
		setsid:  uintptr(setsid),
		setpgid: uintptr(setpgid),
		pgid:    uintptr(sys.Pgid),
		ctty:    uintptr(ctty),
	}
	r := libcForkExec(uintptr(unsafe.Pointer(&request)))
	// The request holds the addresses of Go-allocated memory, which the
	// collector may reclaim once the last reference to it is gone.
	runtime.KeepAlive(pathp)
	runtime.KeepAlive(cargv)
	runtime.KeepAlive(cenvv)
	runtime.KeepAlive(fds)
	if r < 0 {
		return 0, Errno(-r)
	}
	return int(r), 0
}

// forkAndExecInChildCred spawns with credential or chroot changes applied
// in the child. The helper blocks signals around the fork, so the child
// cannot run a Go signal handler before the exec, and reports setup
// failures through the close-on-exec pipe that forkExec reads.
func forkAndExecInChildCred(argv0 *byte, argv, envv []*byte, chroot, dir *byte, attr *ProcAttr, sys *SysProcAttr, pipe int) (pid int, err1 Errno) {
	cred := sys.Credential

	// posix_spawn requires NULL-terminated argv/envv.
	cargv := make([]unsafe.Pointer, len(argv)+1)
	for i, a := range argv {
		cargv[i] = unsafe.Pointer(a)
	}
	cenvv := make([]unsafe.Pointer, len(envv)+1)
	for i, e := range envv {
		cenvv[i] = unsafe.Pointer(e)
	}

	fds := make([]int32, len(attr.Files))
	for i, fd := range attr.Files {
		fds[i] = int32(fd)
	}
	var fdp unsafe.Pointer
	if len(fds) > 0 {
		fdp = unsafe.Pointer(&fds[0])
	}

	var dirp unsafe.Pointer
	if dir != nil {
		dirp = unsafe.Pointer(dir)
	}

	// Hurd's glibc resolves the program path against the working
	// directory of the calling process, not the child's (see the
	// posix_spawn path below); hand the helper an absolute path.
	pathp, err := BytePtrFromString(spawnProgramPath(cString(argv0), cString(dir)))
	if err != nil {
		return 0, EINVAL
	}

	var groupsp unsafe.Pointer
	ngroups := 0
	if cred != nil && len(cred.Groups) > 0 {
		groupsp = unsafe.Pointer(&cred.Groups[0])
		ngroups = len(cred.Groups)
	}

	var chrootp unsafe.Pointer
	if chroot != nil {
		chrootp = unsafe.Pointer(chroot)
	}

	setpgid := 0
	if sys.Setpgid || sys.Foreground {
		setpgid = 1
	}
	ctty := -1
	if sys.Foreground || sys.Setctty {
		ctty = sys.Ctty
	}

	request := libcSpawnCredRequest{
		path:        uintptr(unsafe.Pointer(pathp)),
		argv:        uintptr(unsafe.Pointer(&cargv[0])),
		envp:        uintptr(unsafe.Pointer(&cenvv[0])),
		fds:         uintptr(fdp),
		nfds:        uintptr(len(fds)),
		dir:         uintptr(dirp),
		chroot:      uintptr(chrootp),
		setsid:      boolToUintptr(sys.Setsid),
		setpgid:     boolToUintptr(setpgid == 1),
		pgid:        uintptr(sys.Pgid),
		foreground:  boolToUintptr(sys.Foreground),
		ctty:        uintptr(ctty),
		haveCred:    boolToUintptr(cred != nil),
		noSetGroups: boolToUintptr(cred != nil && cred.NoSetGroups),
		groups:      uintptr(groupsp),
		ngroups:     uintptr(ngroups),
		errpipe:     uintptr(pipe),
		noctty:      boolToUintptr(sys.Noctty),
		setctty:     boolToUintptr(sys.Setctty),
	}
	if cred != nil {
		request.uid = uintptr(cred.Uid)
		request.gid = uintptr(cred.Gid)
	}
	r := libcForkExecCred(uintptr(unsafe.Pointer(&request)))
	// The request holds the addresses of Go-allocated memory, which the
	// collector may reclaim once the last reference to it is gone.
	runtime.KeepAlive(pathp)
	runtime.KeepAlive(cargv)
	runtime.KeepAlive(cenvv)
	runtime.KeepAlive(fds)
	runtime.KeepAlive(cred)
	if r < 0 {
		return 0, Errno(-r)
	}
	return int(r), 0
}

func boolToUintptr(b bool) uintptr {
	if b {
		return 1
	}
	return 0
}

// spawnProgramPath returns the path of the program to execute.  A relative
// path is made absolute against the directory the child process runs in,
// because Hurd's glibc resolves the path of the new program against the
// working directory of the process that called posix_spawn.  The path is
// concatenated without cleaning, so that symlinks and ".." keep the
// physical resolution the file system applies.
func spawnProgramPath(path, dir string) string {
	if path == "" || path[0] == '/' {
		return path
	}

	base := dir
	if base == "" {
		var err error
		base, err = Getwd()
		if err != nil {
			return path
		}
	} else if base[0] != '/' {
		cwd, err := Getwd()
		if err != nil {
			return path
		}
		base = joinPath(cwd, base)
	}
	if base == "" {
		return path
	}
	return joinPath(base, path)
}

// joinPath appends a relative path to a directory path.
func joinPath(dir, path string) string {
	if len(dir) > 0 && dir[len(dir)-1] == '/' {
		return dir + path
	}
	return dir + "/" + path
}

// cString returns the Go string for a NUL-terminated C string.
func cString(p *byte) string {
	if p == nil {
		return ""
	}
	var length int
	for *(*byte)(unsafe.Add(unsafe.Pointer(p), length)) != 0 {
		length++
	}
	return unsafe.String(p, length)
}
