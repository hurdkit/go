// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build hurd

package syscall

// Process creation on Hurd runs through libc posix_spawn(3): Hurd glibc
// has no futex and HTL owns the thread machinery, so an in-process fork
// from a multithreaded Go program is avoided entirely (see
// stuff/GOHURD.md S5). libc_hurd.c's go_hurd_fork_exec wires the file
// descriptor map, cwd, controlling terminal, session, and process group
// through posix_spawn file actions and attributes.

import (
	"runtime"
	"strings"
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

func forkAndExecInChild(argv0 *byte, argv, envv []*byte, chroot *byte, dir *byte, attr *ProcAttr, sys *SysProcAttr, pipe int) (pid int, err1 Errno) {
	// posix_spawn has no chroot, setuid, or controlling-terminal-detach
	// actions; refuse rather than silently ignore them.
	if chroot != nil || sys.Credential != nil || sys.Noctty {
		return 0, ENOSYS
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
	if strings.HasSuffix(dir, "/") {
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
