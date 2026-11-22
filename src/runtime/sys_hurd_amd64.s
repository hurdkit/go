// Assembly wrappers from the Go runtime to the Hurd libc (glibc on
// GNU/Hurd). The Hurd has no raw user-space syscall interface for the
// services the runtime needs; POSIX is provided by libc, so each wrapper is
// a plain SysV-ABI call into libc (symbol names as exported by the cross
// toolchain's libc.so.0.3, verified with nm).
//
// Alignment: the SysV ABI requires RSP 16-byte aligned at the CALL
// instruction. Go's entry alignment is not guaranteed to satisfy that, so
// every wrapper saves SP, aligns it, calls, and restores SP before any
// FP-relative access. (SP-relative FP addressing is restored before results
// are written.)
//
// Stack caveat: libc runs on the Go stack here; large libc frames can hit
// the stack guard. Tracked as GOHURD.md S1-adjacent risk; wrappers keep
// local use small.
//
// ABI0 results: result slots start after the argument area, whose size is
// rounded up to the pointer size, so a wrapper taking a single int32 argument
// returns its first result at 8(FP), not 0(FP).

#include "go_asm.h"
#include "go_tls.h"
#include "textflag.h"

// Offsetof(siginfo_t, si_band) on GNU/Hurd x86-64.
#define HURD_SIGINFO_BAND 40

// void runtime·exit(int32 code)
TEXT runtime·exit(SB), NOSPLIT, $0-4
	MOVL	code+0(FP), DI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	exit(SB)
	MOVQ	BX, SP
	RET

// void runtime·exitThread(*atomic.Uint32 wait): the stack-reclaim protocol
// is not wired in v1; the thread is simply terminated.
TEXT runtime·exitThread(SB), NOSPLIT, $0-8
	MOVQ	$0, DI		// pthread_exit(nil)
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	pthread_exit(SB)
	MOVQ	BX, SP
	RET

// int32 runtime·open(byte* path, int32 mode, int32 perm)
TEXT runtime·open(SB), NOSPLIT, $0-20
	MOVQ	name+0(FP), DI
	MOVL	mode+8(FP), SI
	MOVL	perm+12(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	open(SB)
	MOVQ	BX, SP
	MOVL	AX, ret+16(FP)
	RET

// int32 runtime·closefd(int32 fd)
TEXT runtime·closefd(SB), NOSPLIT, $0-12
	MOVL	fd+0(FP), DI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	close(SB)
	MOVQ	BX, SP
	MOVL	AX, ret+8(FP)
	RET

// int32 runtime·read(int32 fd, unsafe.Pointer p, int32 n)
// Returns the number of bytes read, or a negative errno value.
TEXT runtime·read(SB), NOSPLIT, $0-28
	MOVL	fd+0(FP), DI
	MOVQ	p+8(FP), SI
	MOVL	n+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	read(SB)
	MOVQ	BX, SP
	CMPL	AX, $-1
	JNE	read_ok
	// libc reports errors by returning -1 and setting errno, but the
	// runtime expects a negative errno value, like on the other ports.
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	__errno_location(SB)
	MOVQ	BX, SP
	MOVL	(AX), AX		// *errno
	NEGL	AX
read_ok:
	MOVL	AX, ret+24(FP)
	RET

// int32 runtime·write1(uintptr fd, unsafe.Pointer p, int32 n)
// Returns the number of bytes written, or a negative errno value.
TEXT runtime·write1(SB), NOSPLIT, $0-28
	MOVQ	fd+0(FP), DI
	MOVQ	p+8(FP), SI
	MOVL	n+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	write(SB)
	MOVQ	BX, SP
	CMPL	AX, $-1
	JNE	write1_ok
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	__errno_location(SB)
	MOVQ	BX, SP
	MOVL	(AX), AX		// *errno
	NEGL	AX
write1_ok:
	MOVL	AX, ret+24(FP)
	RET

// (int32, int32) runtime·fcntl(int32 fd, int32 cmd, int32 arg)
TEXT runtime·fcntl(SB), NOSPLIT, $0-24
	MOVL	fd+0(FP), DI
	MOVL	cmd+4(FP), SI
	MOVL	arg+8(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	fcntl(SB)
	MOVQ	BX, SP
	MOVL	AX, CX			// ret
	CMPL	CX, $-1
	JNE	fcntl_ok
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	__errno_location(SB)
	MOVQ	BX, SP
	MOVL	(AX), AX		// errno
	JMP	fcntl_done
fcntl_ok:
	MOVL	$0, AX
fcntl_done:
	MOVL	CX, ret+16(FP)
	MOVL	AX, errno+20(FP)
	RET

// (int32, int32, int32) runtime·pipe2(int32 flags)
TEXT runtime·pipe2(SB), NOSPLIT, $16-20
	MOVL	flags+0(FP), SI		// libc pipe2(int fds[2], int flags): flags in ESI
	LEAQ	0(SP), DI			// fds[2]
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	pipe2(SB)
	MOVQ	BX, SP
	MOVL	AX, CX				// pipe2 return
	MOVL	0(SP), AX
	MOVL	AX, r+8(FP)
	MOVL	4(SP), AX
	MOVL	AX, w+12(FP)
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	__errno_location(SB)
	MOVQ	BX, SP
	MOVL	(AX), AX			// *errno
	CMPL	CX, $-1
	JEQ	pipe2_err
	MOVL	$0, AX
pipe2_err:
	MOVL	AX, errno+16(FP)
	RET

// void runtime·usleep(uint32 usec)
TEXT runtime·usleep(SB), NOSPLIT, $16-4
	MOVL	usec+0(FP), AX
	MOVL	$0, 0(SP)			// tv_sec
	MOVQ	$1000, CX
	IMULQ	CX, AX				// usec -> nsec
	MOVQ	AX, 8(SP)			// tv_nsec
	LEAQ	0(SP), DI
	MOVQ	$0, SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	nanosleep(SB)
	MOVQ	BX, SP
	RET

// int64 runtime·nanotime1()
TEXT runtime·nanotime1(SB), NOSPLIT, $16-8
	MOVQ	$1, DI				// _CLOCK_MONOTONIC
	LEAQ	0(SP), SI			// &ts
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	clock_gettime(SB)
	MOVQ	BX, SP
	MOVQ	0(SP), AX			// tv_sec
	MOVQ	$1000000000, CX
	IMULQ	CX, AX
	ADDQ	8(SP), AX			// + tv_nsec
	MOVQ	AX, ret+0(FP)
	RET

// int32 runtime·clock_gettime(int32 clk, timespec* ts)
TEXT runtime·clock_gettime(SB), NOSPLIT, $0-20
	// Read the ABI0 arguments before changing SP. FP offsets are relative
	// to the function's entry stack pointer.
	MOVL	clk+0(FP), DI
	MOVQ	ts+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	clock_gettime(SB)
	MOVQ	BX, SP
	MOVL	AX, ret+16(FP)
	RET

// void runtime·sigfwd(uintptr fn, uint32 sig, siginfo* info, void* ctx):
// Forward to a handler using Hurd's traditional C ABI. The runtime stores
// the legacy sigcode in si_band because the legacy code can be a 64-bit
// faulting address.
TEXT runtime·sigfwd(SB), NOSPLIT, $0-32
	MOVQ	fn+0(FP), AX
	MOVL	sig+8(FP), DI
	MOVQ	info+16(FP), SI
	MOVQ	ctx+24(FP), DX
	MOVL	HURD_SIGINFO_BAND(SI), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	AX
	MOVQ	BX, SP
	RET

// void runtime·settls(): HTL owns the thread-local storage base. Hurd's
// glibc TCB reserves an unused field at %fs:0x40 for the runtime's g
// pointer, so there is no per-M %fs setup to perform here.
TEXT runtime·settls(SB), NOSPLIT, $0-0
	RET

// int32 runtime·getpid()
TEXT runtime·getpid(SB), NOSPLIT, $0-4
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	getpid(SB)
	MOVQ	BX, SP
	MOVL	AX, ret+0(FP)
	RET

// void runtime·raise(uint32 sig): pthread_kill(pthread_self(), sig)
TEXT runtime·raise(SB), NOSPLIT, $0-4
	MOVL	sig+0(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	pthread_self(SB)
	MOVQ	BX, SP
	MOVQ	AX, DI
	MOVL	sig+0(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	pthread_kill(SB)
	MOVQ	BX, SP
	RET

// void runtime·raiseproc(uint32 sig): kill(getpid(), sig)
TEXT runtime·raiseproc(SB), NOSPLIT, $0-4
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	getpid(SB)
	MOVQ	BX, SP
	MOVL	AX, DI
	MOVL	sig+0(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	kill(SB)
	MOVQ	BX, SP
	RET

// int32 runtime·setitimer(int32 mode, itimerval* new, itimerval* old)
TEXT runtime·setitimer(SB), NOSPLIT, $0-28
	MOVL	mode+0(FP), DI
	MOVQ	new+8(FP), SI
	MOVQ	old+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	setitimer(SB)
	MOVQ	BX, SP
	MOVL	AX, ret+24(FP)
	RET

// int32 runtime·sigaction(uintptr sig, sigactiont* new, sigactiont* old)
TEXT runtime·sigaction(SB), NOSPLIT, $0-28
	MOVQ	sig+0(FP), DI
	MOVQ	new+8(FP), SI
	MOVQ	old+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	sigaction(SB)
	MOVQ	BX, SP
	MOVL	AX, ret+24(FP)
	RET

// int32 runtime·sigaltstack(stackt* new, stackt* old)
TEXT runtime·sigaltstack(SB), NOSPLIT, $0-20
	MOVQ	new+0(FP), DI
	MOVQ	old+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	sigaltstack(SB)
	MOVQ	BX, SP
	MOVL	AX, ret+16(FP)
	RET

// int32 runtime·sigprocmask(int32 how, sigset* new, sigset* old)
TEXT runtime·sigprocmask(SB), NOSPLIT, $0-28
	MOVL	how+0(FP), DI
	MOVQ	new+8(FP), SI
	MOVQ	old+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	sigprocmask(SB)
	MOVQ	BX, SP
	MOVL	AX, ret+24(FP)
	RET

// (unsafe.Pointer, int32) runtime·mmap(addr, n uintptr, prot, flags, fd int32, off uint32)
TEXT runtime·mmap(SB), NOSPLIT, $0-48
	MOVQ	addr+0(FP), DI
	MOVQ	n+8(FP), SI
	MOVL	prot+16(FP), DX
	MOVL	flags+20(FP), CX
	MOVL	fd+24(FP), R8
	MOVL	off+28(FP), R9
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	mmap(SB)
	MOVQ	BX, SP
	MOVQ	AX, CX				// result
	MOVQ	$-1, BX
	CMPQ	CX, BX
	JEQ	mmap_err
	MOVQ	CX, p+32(FP)
	MOVQ	$0, err+40(FP)
	RET
mmap_err:
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	__errno_location(SB)
	MOVQ	BX, SP
	MOVL	(AX), AX
	NEGQ	AX				// err = -errno, as on other ports
	MOVQ	$0, p+32(FP)
	MOVQ	AX, err+40(FP)
	RET

// void runtime·munmap(addr unsafe.Pointer, n uintptr)
TEXT runtime·munmap(SB), NOSPLIT, $0-16
	MOVQ	addr+0(FP), DI
	MOVQ	n+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	munmap(SB)
	MOVQ	BX, SP
	RET

// int32 runtime·getrandom(byte* buf, uint32 n, uint32 flags)
TEXT runtime·getrandom(SB), NOSPLIT, $0-20
	MOVQ	buf+0(FP), DI
	MOVL	n+8(FP), SI
	MOVL	flags+12(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	getrandom(SB)
	MOVQ	BX, SP
	MOVL	AX, ret+16(FP)
	RET

// int32 runtime·sched_getaffinity(int32 pid, uintptr size, byte* mask)
TEXT runtime·sched_getaffinity(SB), NOSPLIT, $0-28
	MOVL	pid+0(FP), DI
	MOVQ	size+8(FP), SI
	MOVQ	mask+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	sched_getaffinity(SB)
	MOVQ	BX, SP
	MOVL	AX, ret+24(FP)
	RET

// int32 runtime·osyield(): sched_yield()
TEXT runtime·osyield(SB), NOSPLIT, $0-0
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	sched_yield(SB)
	MOVQ	BX, SP
	RET

// int32 runtime·poll(pollfd* fds, uintptr n, int32 timeout)
// int32 runtime·poll(pollfd* fds, uintptr n, int32 timeout)
// Returns the number of ready descriptors, or a negative errno value.
TEXT runtime·poll(SB), NOSPLIT, $0-28
	MOVQ	fds+0(FP), DI
	MOVQ	n+8(FP), SI
	MOVL	timeout+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	poll(SB)
	MOVQ	BX, SP
	CMPL	AX, $-1
	JNE	poll_ok
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	__errno_location(SB)
	MOVQ	BX, SP
	MOVL	(AX), AX		// *errno
	NEGL	AX
poll_ok:
	MOVL	AX, ret+24(FP)
	RET

// int32 runtime·getpagesize()
TEXT runtime·getpagesize(SB), NOSPLIT, $0-4
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	getpagesize(SB)
	MOVQ	BX, SP
	MOVL	AX, ret+0(FP)
	RET

// int32 runtime·madvise(addr unsafe.Pointer, n uintptr, flags int32)
TEXT runtime·madvise(SB), NOSPLIT, $0-28
	MOVQ	addr+0(FP), DI
	MOVQ	n+8(FP), SI
	MOVL	flags+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	madvise(SB)
	MOVQ	BX, SP
	MOVL	AX, ret+24(FP)
	RET

// int32 runtime·pthread_mutex_init(byte* m, void* attr)
TEXT runtime·pthread_mutex_init(SB), NOSPLIT, $0-20
	MOVQ	m+0(FP), DI
	MOVQ	attr+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	pthread_mutex_init(SB)
	MOVQ	BX, SP
	MOVL	AX, ret+16(FP)
	RET

// int32 runtime·pthread_mutex_lock(byte* m)
TEXT runtime·pthread_mutex_lock(SB), NOSPLIT, $0-12
	MOVQ	m+0(FP), DI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	pthread_mutex_lock(SB)
	MOVQ	BX, SP
	MOVL	AX, ret+8(FP)
	RET

// int32 runtime·pthread_mutex_unlock(byte* m)
TEXT runtime·pthread_mutex_unlock(SB), NOSPLIT, $0-12
	MOVQ	m+0(FP), DI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	pthread_mutex_unlock(SB)
	MOVQ	BX, SP
	MOVL	AX, ret+8(FP)
	RET

// int32 runtime·pthread_cond_init(byte* c, void* attr)
TEXT runtime·pthread_cond_init(SB), NOSPLIT, $0-20
	MOVQ	c+0(FP), DI
	MOVQ	attr+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	pthread_cond_init(SB)
	MOVQ	BX, SP
	MOVL	AX, ret+16(FP)
	RET

// int32 runtime·pthread_cond_wait(byte* c, byte* m)
TEXT runtime·pthread_cond_wait(SB), NOSPLIT, $0-20
	MOVQ	c+0(FP), DI
	MOVQ	m+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	pthread_cond_wait(SB)
	MOVQ	BX, SP
	MOVL	AX, ret+16(FP)
	RET

// int32 runtime·pthread_cond_timedwait(byte* c, byte* m, timespec* ts)
TEXT runtime·pthread_cond_timedwait(SB), NOSPLIT, $0-28
	MOVQ	c+0(FP), DI
	MOVQ	m+8(FP), SI
	MOVQ	ts+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	pthread_cond_timedwait(SB)
	MOVQ	BX, SP
	MOVL	AX, ret+24(FP)
	RET

// int32 runtime·pthread_cond_signal(byte* c)
TEXT runtime·pthread_cond_signal(SB), NOSPLIT, $0-12
	MOVQ	c+0(FP), DI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	pthread_cond_signal(SB)
	MOVQ	BX, SP
	MOVL	AX, ret+8(FP)
	RET

// int32 runtime·pthread_attr_init(byte* attr)
TEXT runtime·pthread_attr_init(SB), NOSPLIT, $0-12
	MOVQ	attr+0(FP), DI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	pthread_attr_init(SB)
	MOVQ	BX, SP
	MOVL	AX, ret+8(FP)
	RET

// int32 runtime·pthread_attr_setstack(byte* attr, uintptr stack, uintptr size)
TEXT runtime·pthread_attr_setstack(SB), NOSPLIT, $0-28
	MOVQ	attr+0(FP), DI
	MOVQ	stack+8(FP), SI
	MOVQ	size+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	pthread_attr_setstack(SB)
	MOVQ	BX, SP
	MOVL	AX, ret+24(FP)
	RET

// int32 runtime·pthread_attr_destroy(byte* attr)
TEXT runtime·pthread_attr_destroy(SB), NOSPLIT, $0-12
	MOVQ	attr+0(FP), DI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	pthread_attr_destroy(SB)
	MOVQ	BX, SP
	MOVL	AX, ret+8(FP)
	RET

// int32 runtime·pthread_attr_setdetachstate(byte* attr, int32 state)
TEXT runtime·pthread_attr_setdetachstate(SB), NOSPLIT, $0-20
	MOVQ	attr+0(FP), DI
	MOVL	state+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	pthread_attr_setdetachstate(SB)
	MOVQ	BX, SP
	MOVL	AX, ret+16(FP)
	RET

// int32 runtime·pthread_attr_getstacksize(byte* attr, uintptr* size)
TEXT runtime·pthread_attr_getstacksize(SB), NOSPLIT, $0-20
	MOVQ	attr+0(FP), DI
	MOVQ	size+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	pthread_attr_getstacksize(SB)
	MOVQ	BX, SP
	MOVL	AX, ret+16(FP)
	RET

// int32 runtime·pthread_attr_getstack(byte* attr, uintptr* addr, uintptr* size)
TEXT runtime·pthread_attr_getstack(SB), NOSPLIT, $0-28
	MOVQ	attr+0(FP), DI
	MOVQ	addr+8(FP), SI
	MOVQ	size+16(FP), DX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	pthread_attr_getstack(SB)
	MOVQ	BX, SP
	MOVL	AX, ret+24(FP)
	RET

// int32 runtime·pthread_getattr_np(uint64 tid, byte* attr)
TEXT runtime·pthread_getattr_np(SB), NOSPLIT, $0-20
	MOVQ	tid+0(FP), DI
	MOVQ	attr+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	pthread_getattr_np(SB)
	MOVQ	BX, SP
	MOVL	AX, ret+16(FP)
	RET

// int32 runtime·pthread_create(uint64* tid, byte* attr, void* start, void* arg)
TEXT runtime·pthread_create(SB), NOSPLIT, $0-36
	MOVQ	tid+0(FP), DI
	MOVQ	attr+8(FP), SI
	MOVQ	start+16(FP), DX
	MOVQ	arg+24(FP), CX
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	pthread_create(SB)
	MOVQ	BX, SP
	MOVL	AX, ret+32(FP)
	RET

// uint64 runtime·pthread_self()
TEXT runtime·pthread_self(SB), NOSPLIT, $0-8
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	pthread_self(SB)
	MOVQ	BX, SP
	MOVQ	AX, ret+0(FP)
	RET

// int32 runtime·pthread_kill(uint64 tid, int32 sig)
TEXT runtime·pthread_kill(SB), NOSPLIT, $0-20
	MOVQ	tid+0(FP), DI
	MOVL	sig+8(FP), SI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	pthread_kill(SB)
	MOVQ	BX, SP
	MOVL	AX, ret+16(FP)
	RET

// C-ABI thunk: glibc's signal trampoline calls
// runtime·sigtramp(sig, code, scp) for Hurd's traditional signal ABI.
// The callee-saved registers are preserved because the interrupted program
// relies on them; glibc supplies the sigreturn trampoline (GOHURD.md E15),
// so there is no SA_RESTORER to install here.
//
// The synthetic siginfo lives in this frame. It cannot be allocated in Go
// code because signal handlers must not allocate or run write barriers.
TEXT runtime·sigtramp(SB), NOSPLIT|TOPFRAME, $144-0
	MOVQ	BX, 24(SP)
	MOVQ	BP, 32(SP)
	MOVQ	R12, 40(SP)
	MOVQ	R13, 48(SP)
	MOVQ	R14, 56(SP)
	MOVQ	R15, 64(SP)
	MOVQ	DI, AX
	MOVQ	SI, BX
	MOVQ	DX, CX
	MOVQ	$0, 80(SP)
	MOVQ	$0, 88(SP)
	MOVQ	$0, 96(SP)
	MOVQ	$0, 104(SP)
	MOVQ	$0, 112(SP)
	MOVQ	$0, 120(SP)
	MOVQ	$0, 128(SP)
	MOVL	DI, 80(SP)			// si_signo
	MOVQ	BX, 120(SP)			// si_band: legacy code
	TESTL	24(CX), CX			// sigcontext.sc_error
	JEQ	sigtramp_no_fault
	MOVQ	BX, 104(SP)			// si_addr: fault address
sigtramp_no_fault:
	LEAQ	80(SP), BX
	MOVQ	AX, 0(SP)			// sig
	MOVQ	BX, 8(SP)			// info
	MOVQ	CX, 16(SP)			// sigcontext
	CALL	·sigtrampgo(SB)
	MOVQ	24(SP), BX
	MOVQ	32(SP), BP
	MOVQ	40(SP), R12
	MOVQ	48(SP), R13
	MOVQ	56(SP), R14
	MOVQ	64(SP), R15
	RET

// C-ABI thunk: pthread_create start routine; arg (m*) arrives in DI.
// HTL owns %fs and its glibc TCB reserves an unused field at %fs:0x40.
// The per-thread g is installed in that field, matching compiler-emitted
// getg() accesses.
TEXT runtime·threadentry(SB), NOSPLIT|TOPFRAME, $0
	MOVQ	m_g0(DI), AX // g
	MOVQ	AX, g(BX)
	CALL	runtime·mstart(SB)
	// mstart should not return; if it does, end the thread.
	MOVQ	$0, DI
	MOVQ	SP, BX
	ANDQ	$-16, SP
	CALL	pthread_exit(SB)
	MOVQ	BX, SP
	RET
