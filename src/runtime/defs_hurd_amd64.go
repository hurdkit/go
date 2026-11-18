// Definitions for GNU/Hurd on x86-64.
//
// Values were extracted from the hurdkit cross toolchain headers
// ($HOME/opt/x86_64-gnu/include, the x86_64-gnu target of
// ~/src/hurdkit-2/3p/{gnumach,hurd,glibc}) with:
//
//	x86_64-gnu-gcc -E -dM -xc -        (macro values)
//	x86_64-gnu-gcc -S <offsetof arr>   (enum values, struct offsets/sizes)
//
// Host binaries cannot run on the Hurd, so the compiler folded the
// constants into assembly instead of running a probe program. The struct
// mirrors below match those offsets exactly:
//   sizeof(sigset_t)=8, sizeof(struct sigaction)=24 (sa_handler@0,
//   sa_mask@8, sa_flags@16), sizeof(stack_t)=24 (ss_sp@0, ss_size@8,
//   ss_flags@16), sizeof(ucontext_t)=848 (uc_flags@0, uc_link@8,
//   uc_stack@16, uc_mcontext@40, uc_sigmask@296), sizeof(siginfo_t)=56.
//
// Deliberate differences from Linux (do not "fix" by copying linux values):
// signal numbers (SIGUSR1=30, SIGCHLD=20, SIGURG=16, ...), the Hurd error_t
// encoding (0x40000000 | index, see <errno.h>), PROT_*/MAP_* values,
// SIG_BLOCK/UNBLOCK/SETMASK = 1/2/3, and the REG_* greg index order
// (e.g. REG_RSP=11, REG_RAX=15). Modeled on runtime/defs_freebsd_amd64.go,
// the closest libc-based port.

package runtime

const (
	_NSIG    = 33 // <signal.h>: NSIG
	_SI_USER = 0  // <signal.h>: SI_USER

	_SIGHUP    = 1
	_SIGINT    = 2
	_SIGQUIT   = 3
	_SIGILL    = 4
	_SIGTRAP   = 5
	_SIGABRT   = 6  // _SIGIOT == _SIGABRT
	_SIGEMT    = 7
	_SIGFPE    = 8
	_SIGKILL   = 9
	_SIGBUS    = 10
	_SIGSEGV   = 11
	_SIGSYS    = 12
	_SIGPIPE   = 13
	_SIGALRM   = 14
	_SIGTERM   = 15
	_SIGURG    = 16
	_SIGSTOP   = 17
	_SIGTSTP   = 18
	_SIGCONT   = 19
	_SIGCHLD   = 20 // _SIGCLD == _SIGCHLD
	_SIGTTIN   = 21
	_SIGTTOU   = 22
	_SIGIO     = 23 // _SIGPOLL == _SIGIO
	_SIGXCPU   = 24
	_SIGXFSZ   = 25
	_SIGVTALRM = 26
	_SIGPROF   = 27
	_SIGWINCH  = 28
	_SIGUSR1   = 30
	_SIGUSR2   = 31
	_SIGLOST   = 32

	// <signal.h> sigaction sa_flags
	_SA_ONSTACK = 0x1
	_SA_RESTART = 0x2
	_SA_SIGINFO = 0x40

	// <signal.h> sigprocmask how
	_SIG_BLOCK   = 1
	_SIG_UNBLOCK = 2
	_SIG_SETMASK = 3

	// <signal.h> sigaltstack
	_SS_DISABLE = 4

	// <sys/time.h>
	_ITIMER_REAL    = 0
	_ITIMER_VIRTUAL = 1
	_ITIMER_PROF    = 2

	// <sys/mman.h>
	_PROT_NONE  = 0x0
	_PROT_EXEC  = 0x1
	_PROT_WRITE = 0x2
	_PROT_READ  = 0x4
	_MAP_PRIVATE  = 0x0
	_MAP_ANON     = 0x2
	_MAP_FIXED    = 0x100

	// <fcntl.h>
	_O_RDONLY   = 0x1
	_O_WRONLY   = 0x2
	_O_CREAT    = 0x10
	_O_TRUNC    = 0x10000
	_O_NONBLOCK = 0x8
	_O_CLOEXEC  = 0x400000

	// <errno.h>: Hurd error_t values are 0x40000000 | index, not the
	// small Linux errno numbers.
	_EINTR     = 0x40000004
	_EDEADLK   = 0x4000000b
	_EACCES    = 0x4000000d
	_ENOMEM    = 0x4000000c
	_EFAULT    = 0x4000000e
	_EBUSY     = 0x40000010
	_EEXIST    = 0x40000011
	_EINVAL    = 0x40000016
	_EAGAIN    = 0x40000023
	_ENOSYS    = 0x4000004e
	_ENOTSUP   = 0x40000076

	// <sys/mman.h>: MADV_* (MADV_FREE/MADV_DONTDUMP do not exist on Hurd)
	_MADV_DONTNEED = 4

	// <poll.h>
	_POLLIN   = 0x1
	_POLLOUT  = 0x4
	_POLLERR  = 0x8
	_POLLHUP  = 0x10
	_POLLNVAL = 0x20

	// <time.h>
	_CLOCK_REALTIME  = 0
	_CLOCK_MONOTONIC = 1

	// <pthread.h>
	_PTHREAD_CREATE_DETACHED = 1

	// <signal.h> si_code values (userspace constants, same values as the
	// BSD/Linux convention; dumped from the cross toolchain's signal.h)
	_FPE_INTDIV = 1
	_FPE_INTOVF = 2
	_FPE_FLTDIV = 3
	_FPE_FLTOVF = 4
	_FPE_FLTUND = 5
	_FPE_FLTINV = 7
	_BUS_ADRERR  = 2
	_SEGV_MAPERR = 1
	_SEGV_ACCERR = 2
)

// pollfd mirrors struct pollfd (fd@0, events@4, revents@6, size 8).
type pollfd struct {
	fd      int32
	events  int16
	revents int16
}

// sigset mirrors sigset_t, which is only 8 bytes on Hurd (64 signals cover
// NSIG=33).
type sigset [1]uint64

// siginfo mirrors <signal.h> siginfo_t (sizeof 56); only the fields the
// runtime reads are named.
type siginfo struct {
	si_signo  int32
	si_errno  int32
	si_code   int32
	si_pid    int32
	si_uid    int32
	_         [4]byte
	si_addr   uint64
	si_status int32
	_         [12]byte
}

// stackt mirrors <signal.h> stack_t (ss_sp@0, ss_size@8, ss_flags@16).
type stackt struct {
	ss_sp     uintptr
	ss_size   uintptr
	ss_flags  int32
	_         [4]byte
}

// sigactiont mirrors struct sigaction (sa_handler@0, sa_mask@8, sa_flags@16;
// no sa_restorer on Hurd, glibc owns the trampoline).
type sigactiont struct {
	sa_handler uintptr
	sa_mask    sigset
	sa_flags   int32
	_          [4]byte
}

type timespec struct {
	tv_sec  int64
	tv_nsec int64
}

type timeval struct {
	tv_sec  int64
	tv_usec int64
}

type itimerval struct {
	it_interval timeval
	it_value    timeval
}

// set_usec splits microseconds into the timeval fields, as the other
// libc-based ports do (defs1_netbsd_amd64.go).
func (tv *timeval) set_usec(x int32) {
	tv.tv_sec = int64(x / 1000000)
	tv.tv_usec = int64(x % 1000000)
}

// ucontext/mcontext mirror <ucontext_t>. Only gregs is read by the runtime;
// the fpregs/__reserved tail of uc_mcontext and the padding after uc_sigmask
// are omitted.
type mcontext struct {
	gregs [23]uint64
}

type ucontext struct {
	uc_flags    uint64
	uc_link     uint64
	uc_stack    stackt
	uc_mcontext mcontext
	// uc_sigmask@296 and the rest of the 848-byte struct are unused
}

// REG_* greg indexes, in Hurd <sys/ucontext.h> order. Not the Linux order:
// e.g. REG_RSP=11, REG_RAX=15.
const (
	_REG_R8      = 0
	_REG_R9      = 1
	_REG_R10     = 2
	_REG_R11     = 3
	_REG_R12     = 4
	_REG_R13     = 5
	_REG_R14     = 6
	_REG_R15     = 7
	_REG_RDI     = 8
	_REG_RSI     = 9
	_REG_RBP     = 10
	_REG_RSP     = 11
	_REG_RBX     = 12
	_REG_RDX     = 13
	_REG_RCX     = 14
	_REG_RAX     = 15
	_REG_RIP     = 16
	_REG_CS      = 17
	_REG_RFL     = 18
	_REG_ERR     = 19
	_REG_TRAPNO  = 20
	_REG_OLDMASK = 21
	_REG_CR2     = 22
)
