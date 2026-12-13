// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build hurd

package syscall

// The libc calls made by the assembly trampolines and libc_hurd.c leave
// the referenced symbols undefined in the Go objects. In external linking
// mode cmd/link rejects undefined symbols, so each one is declared here as
// a static host import; the host linker then resolves them from libc (the
// -lc and -static flags below steer that link). These directives are the
// hand-written equivalent of what cgo emits for packages that use
// import "C" (see cmd/cgo/doc.go).

//go:cgo_ldflag "-static"
//go:cgo_ldflag "-lc"
// glibc-hurd's init-first.o predates .note.GNU-stack, so every link
// defaults to an executable stack; the Hurd signal trampoline lives in
// libc .text, not on the user stack, so the note can be overridden.
// Verified in-guest: os/signal suite, SIGUSR1 Notify and SIGSEGV
// recover all pass with the stack marked RW.
//go:cgo_ldflag "-Wl,-z,noexecstack"
//go:cgo_import_static accept
var _hurd_imp_0 byte

//go:cgo_import_static bind
var _hurd_imp_1 byte

//go:cgo_import_static chdir
var _hurd_imp_2 byte

//go:cgo_import_static chmod
var _hurd_imp_3 byte

//go:cgo_import_static chown
var _hurd_imp_4 byte

//go:cgo_import_static close
var _hurd_imp_5 byte

//go:cgo_import_static connect
var _hurd_imp_6 byte

//go:cgo_import_static dup
var _hurd_imp_7 byte

//go:cgo_import_static dup2
var _hurd_imp_8 byte

//go:cgo_import_static dup3
var _hurd_imp_9 byte

//go:cgo_import_static __errno_location
var _hurd_imp_10 byte

//go:cgo_import_static execve
var _hurd_imp_11 byte

//go:cgo_import_static faccessat
var _hurd_imp_12 byte

//go:cgo_import_static fchdir
var _hurd_imp_109 byte

//go:cgo_import_static fchmod
var _hurd_imp_13 byte

//go:cgo_import_static fchmodat
var _hurd_imp_14 byte

//go:cgo_import_static fchown
var _hurd_imp_15 byte

//go:cgo_import_static fchownat
var _hurd_imp_16 byte

//go:cgo_import_static fcntl
var _hurd_imp_17 byte

//go:cgo_import_static fstat
var _hurd_imp_18 byte

//go:cgo_import_static fstatat
var _hurd_imp_19 byte

//go:cgo_import_static fsync
var _hurd_imp_20 byte

//go:cgo_import_static ftruncate
var _hurd_imp_21 byte

//go:cgo_import_static getcwd
var _hurd_imp_22 byte

//go:cgo_import_static getegid
var _hurd_imp_24 byte

//go:cgo_import_static geteuid
var _hurd_imp_25 byte

//go:cgo_import_static getgid
var _hurd_imp_26 byte

//go:cgo_import_static getgroups
var _hurd_imp_27 byte

//go:cgo_import_static gethostname
var _hurd_imp_28 byte

//go:cgo_import_static getpagesize
var _hurd_imp_29 byte

//go:cgo_import_static getpeername
var _hurd_imp_30 byte

//go:cgo_import_static getpid
var _hurd_imp_31 byte

//go:cgo_import_static getppid
var _hurd_imp_32 byte

//go:cgo_import_static getrlimit
var _hurd_imp_33 byte

//go:cgo_import_static getsockname
var _hurd_imp_34 byte

//go:cgo_import_static getsockopt
var _hurd_imp_35 byte

//go:cgo_import_static gettimeofday
var _hurd_imp_36 byte

//go:cgo_import_static getuid
var _hurd_imp_37 byte

//go:cgo_import_static ioctl
var _hurd_imp_38 byte

//go:cgo_import_static kill
var _hurd_imp_39 byte

//go:cgo_import_static lchown
var _hurd_imp_40 byte

//go:cgo_import_static link
var _hurd_imp_41 byte

//go:cgo_import_static linkat
var _hurd_imp_42 byte

//go:cgo_import_static listen
var _hurd_imp_43 byte

//go:cgo_import_static lseek
var _hurd_imp_44 byte

//go:cgo_import_static lstat
var _hurd_imp_45 byte

//go:cgo_import_static mkdir
var _hurd_imp_46 byte

//go:cgo_import_static mkdirat
var _hurd_imp_47 byte

//go:cgo_import_static mmap
var _hurd_imp_48 byte

//go:cgo_import_static open
var _hurd_imp_49 byte

//go:cgo_import_static openat
var _hurd_imp_50 byte

//go:cgo_import_static pipe
var _hurd_imp_51 byte

//go:cgo_import_static posix_spawn
var _hurd_imp_52 byte

//go:cgo_import_static posix_spawnattr_destroy
var _hurd_imp_53 byte

//go:cgo_import_static posix_spawnattr_init
var _hurd_imp_54 byte

//go:cgo_import_static posix_spawnattr_setflags
var _hurd_imp_55 byte

//go:cgo_import_static posix_spawnattr_setpgroup
var _hurd_imp_56 byte

//go:cgo_import_static posix_spawn_file_actions_addchdir_np
var _hurd_imp_57 byte

//go:cgo_import_static posix_spawn_file_actions_adddup2
var _hurd_imp_58 byte

//go:cgo_import_static posix_spawn_file_actions_addtcsetpgrp_np
var _hurd_imp_59 byte

//go:cgo_import_static posix_spawn_file_actions_destroy
var _hurd_imp_60 byte

//go:cgo_import_static posix_spawn_file_actions_init
var _hurd_imp_61 byte

//go:cgo_import_static pread
var _hurd_imp_62 byte

//go:cgo_import_static pwrite
var _hurd_imp_63 byte

//go:cgo_import_static read
var _hurd_imp_64 byte

//go:cgo_import_static readlink
var _hurd_imp_65 byte

//go:cgo_import_static readlinkat
var _hurd_imp_66 byte

//go:cgo_import_static recvfrom
var _hurd_imp_67 byte

//go:cgo_import_static recvmsg
var _hurd_imp_68 byte

//go:cgo_import_static rename
var _hurd_imp_69 byte

//go:cgo_import_static renameat
var _hurd_imp_70 byte

//go:cgo_import_static rmdir
var _hurd_imp_71 byte

//go:cgo_import_static sendfile
var _hurd_imp_72 byte

//go:cgo_import_static sendmsg
var _hurd_imp_73 byte

//go:cgo_import_static sendto
var _hurd_imp_74 byte

//go:cgo_import_static setgroups
var _hurd_imp_75 byte

//go:cgo_import_static setrlimit
var _hurd_imp_76 byte

//go:cgo_import_static setsockopt
var _hurd_imp_77 byte

//go:cgo_import_static shutdown
var _hurd_imp_78 byte

//go:cgo_import_static socket
var _hurd_imp_79 byte

//go:cgo_import_static socketpair
var _hurd_imp_80 byte

//go:cgo_import_static stat
var _hurd_imp_81 byte

//go:cgo_import_static symlink
var _hurd_imp_82 byte

//go:cgo_import_static symlinkat
var _hurd_imp_83 byte

//go:cgo_import_static truncate
var _hurd_imp_84 byte

//go:cgo_import_static umask
var _hurd_imp_85 byte

//go:cgo_import_static uname
var _hurd_imp_86 byte

//go:cgo_import_static unlink
var _hurd_imp_87 byte

//go:cgo_import_static unlinkat
var _hurd_imp_88 byte

//go:cgo_import_static utimensat
var _hurd_imp_89 byte

//go:cgo_import_static wait4
var _hurd_imp_90 byte

//go:cgo_import_static write
var _hurd_imp_91 byte

//go:cgo_import_static writev
var _hurd_imp_92 byte

//go:cgo_import_static closedir
var _hurd_imp_93 byte

//go:cgo_import_static fdopendir
var _hurd_imp_94 byte

//go:cgo_import_static pthread_mutex_lock
var _hurd_imp_95 byte

//go:cgo_import_static pthread_mutex_unlock
var _hurd_imp_96 byte

//go:cgo_import_static readdir
var _hurd_imp_97 byte

//go:cgo_import_static seekdir
var _hurd_imp_98 byte

//go:cgo_import_static telldir
var _hurd_imp_99 byte

//go:cgo_import_static munmap
var _hurd_imp_100 byte

//go:cgo_import_static flock
var _hurd_imp_101 byte

//go:cgo_import_static getrandom
var _hurd_imp_102 byte

//go:cgo_import_static getpgid
var _hurd_imp_103 byte

//go:cgo_import_static getpgrp
var _hurd_imp_104 byte

//go:cgo_import_static getpriority
var _hurd_imp_105 byte

//go:cgo_import_static setpriority
var _hurd_imp_106 byte

//go:cgo_import_static tcgetpgrp
var _hurd_imp_107 byte

//go:cgo_import_static tcsetpgrp
var _hurd_imp_108 byte

//go:cgo_import_static mkfifoat
var _hurd_imp_110 byte

//go:cgo_import_static accept4
var _hurd_imp_111 byte

//go:cgo_import_static pipe2
var _hurd_imp_112 byte

// The go_hurd_* helpers themselves live in the syso C object; the
// trampolines in syscall_hurd_amd64.s reference them directly.
//go:cgo_import_static go_hurd_accept
//go:cgo_import_static go_hurd_accept4
//go:cgo_import_static go_hurd_bind
//go:cgo_import_static go_hurd_chdir
//go:cgo_import_static go_hurd_chmod
//go:cgo_import_static go_hurd_chown
//go:cgo_import_static go_hurd_close
//go:cgo_import_static go_hurd_connect
//go:cgo_import_static go_hurd_dup
//go:cgo_import_static go_hurd_dup2
//go:cgo_import_static go_hurd_dup3
//go:cgo_import_static go_hurd___errno_location
//go:cgo_import_static go_hurd_execve
//go:cgo_import_static go_hurd_faccessat
//go:cgo_import_static go_hurd_fchdir
//go:cgo_import_static go_hurd_fchmod
//go:cgo_import_static go_hurd_fchmodat
//go:cgo_import_static go_hurd_fchown
//go:cgo_import_static go_hurd_fchownat
//go:cgo_import_static go_hurd_fcntl
//go:cgo_import_static go_hurd_fcntl_ptr
//go:cgo_import_static go_hurd_flock
//go:cgo_import_static go_hurd_fork_exec_cred
//go:cgo_import_static go_hurd_fstat
//go:cgo_import_static go_hurd_fstatat
//go:cgo_import_static go_hurd_fsync
//go:cgo_import_static go_hurd_ftruncate
//go:cgo_import_static go_hurd_getcwd
//go:cgo_import_static go_hurd_getdirentries
//go:cgo_import_static go_hurd_getegid
//go:cgo_import_static go_hurd_geteuid
//go:cgo_import_static go_hurd_getgid
//go:cgo_import_static go_hurd_getgroups
//go:cgo_import_static go_hurd_gethostname
//go:cgo_import_static go_hurd_getpagesize
//go:cgo_import_static go_hurd_getpgid
//go:cgo_import_static go_hurd_getpgrp
//go:cgo_import_static go_hurd_getpriority
//go:cgo_import_static go_hurd_getrandom
//go:cgo_import_static go_hurd_getpeername
//go:cgo_import_static go_hurd_getpid
//go:cgo_import_static go_hurd_getppid
//go:cgo_import_static go_hurd_getrlimit
//go:cgo_import_static go_hurd_getsockname
//go:cgo_import_static go_hurd_getsockopt
//go:cgo_import_static go_hurd_gettimeofday
//go:cgo_import_static go_hurd_getuid
//go:cgo_import_static go_hurd_ioctl
//go:cgo_import_static go_hurd_kill
//go:cgo_import_static go_hurd_lchown
//go:cgo_import_static go_hurd_link
//go:cgo_import_static go_hurd_linkat
//go:cgo_import_static go_hurd_listen
//go:cgo_import_static go_hurd_lseek
//go:cgo_import_static go_hurd_lstat
//go:cgo_import_static go_hurd_mkdir
//go:cgo_import_static go_hurd_mkdirat
//go:cgo_import_static go_hurd_mkfifo
//go:cgo_import_static go_hurd_mmap
//go:cgo_import_static go_hurd_munmap
//go:cgo_import_static go_hurd_open
//go:cgo_import_static go_hurd_openat
//go:cgo_import_static go_hurd_pipe
//go:cgo_import_static go_hurd_pipe2
//go:cgo_import_static go_hurd_posix_spawn
//go:cgo_import_static go_hurd_posix_spawnattr_destroy
//go:cgo_import_static go_hurd_posix_spawnattr_init
//go:cgo_import_static go_hurd_posix_spawnattr_setflags
//go:cgo_import_static go_hurd_posix_spawnattr_setpgroup
//go:cgo_import_static go_hurd_posix_spawn_file_actions_addchdir_np
//go:cgo_import_static go_hurd_posix_spawn_file_actions_adddup2
//go:cgo_import_static go_hurd_posix_spawn_file_actions_addtcsetpgrp_np
//go:cgo_import_static go_hurd_posix_spawn_file_actions_destroy
//go:cgo_import_static go_hurd_posix_spawn_file_actions_init
//go:cgo_import_static go_hurd_pread
//go:cgo_import_static go_hurd_pwrite
//go:cgo_import_static go_hurd_read
//go:cgo_import_static go_hurd_readlink
//go:cgo_import_static go_hurd_readlinkat
//go:cgo_import_static go_hurd_recvfrom
//go:cgo_import_static go_hurd_recvmsg
//go:cgo_import_static go_hurd_rename
//go:cgo_import_static go_hurd_renameat
//go:cgo_import_static go_hurd_rmdir
//go:cgo_import_static go_hurd_sendfile
//go:cgo_import_static go_hurd_sendmsg
//go:cgo_import_static go_hurd_sendto
//go:cgo_import_static go_hurd_setgroups
//go:cgo_import_static go_hurd_setpriority
//go:cgo_import_static go_hurd_setrlimit
//go:cgo_import_static go_hurd_setsockopt
//go:cgo_import_static go_hurd_shutdown
//go:cgo_import_static go_hurd_socket
//go:cgo_import_static go_hurd_socketpair
//go:cgo_import_static go_hurd_stat
//go:cgo_import_static go_hurd_symlink
//go:cgo_import_static go_hurd_tcgetpgrp
//go:cgo_import_static go_hurd_tcsetpgrp
//go:cgo_import_static go_hurd_symlinkat
//go:cgo_import_static go_hurd_truncate
//go:cgo_import_static go_hurd_umask
//go:cgo_import_static go_hurd_uname
//go:cgo_import_static go_hurd_unlink
//go:cgo_import_static go_hurd_unlinkat
//go:cgo_import_static go_hurd_utimensat
//go:cgo_import_static go_hurd_wait4
//go:cgo_import_static go_hurd_write
//go:cgo_import_static go_hurd_writev
