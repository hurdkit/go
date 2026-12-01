// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build hurd

package runtime

// The assembly wrappers in sys_hurd_amd64.s call libc directly, leaving
// those symbols undefined in the runtime's objects. In external linking
// mode cmd/link rejects undefined symbols, so each one is declared here
// as a static host import; the host linker resolves them from libc.
// These directives are the hand-written equivalent of what cgo emits
// for packages that use import "C" (see cmd/cgo/doc.go).
//go:cgo_import_static clock_gettime
//go:cgo_import_static close
//go:cgo_import_static __errno_location
//go:cgo_import_static _exit
//go:cgo_import_static exit
//go:cgo_import_static fcntl
//go:cgo_import_static getegid
//go:cgo_import_static geteuid
//go:cgo_import_static getgid
//go:cgo_import_static getpagesize
//go:cgo_import_static getpid
//go:cgo_import_static getrandom
//go:cgo_import_static getuid
//go:cgo_import_static kill
//go:cgo_import_static madvise
//go:cgo_import_static mmap
//go:cgo_import_static munmap
//go:cgo_import_static nanosleep
//go:cgo_import_static open
//go:cgo_import_static pipe2
//go:cgo_import_static poll
//go:cgo_import_static pthread_attr_destroy
//go:cgo_import_static pthread_attr_getstack
//go:cgo_import_static pthread_attr_init
//go:cgo_import_static pthread_attr_setstack
//go:cgo_import_static pthread_cond_init
//go:cgo_import_static pthread_cond_signal
//go:cgo_import_static pthread_cond_timedwait
//go:cgo_import_static pthread_cond_wait
//go:cgo_import_static pthread_create
//go:cgo_import_static pthread_exit
//go:cgo_import_static pthread_getattr_np
//go:cgo_import_static pthread_kill
//go:cgo_import_static pthread_mutex_init
//go:cgo_import_static pthread_mutex_lock
//go:cgo_import_static pthread_mutex_unlock
//go:cgo_import_static pthread_self
//go:cgo_import_static read
//go:cgo_import_static sched_yield
//go:cgo_import_static setitimer
//go:cgo_import_static sigaction
//go:cgo_import_static sigaltstack
//go:cgo_import_static sigprocmask
//go:cgo_import_static sysconf
//go:cgo_import_static write
