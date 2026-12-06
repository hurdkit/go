// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// GNU/Hurd runtime support for x86-64.
//
// The Hurd exposes no raw syscall interface to user space: POSIX is
// implemented by glibc on top of Mach IPC, so this port talks to libc, the
// same model gccgo/libgo used for its Hurd runtime. Every libc call goes
// through an assembly wrapper in sys_hurd_amd64.s (the runtime itself cannot
// use cgo). Constants and struct mirrors live in defs_hurd_amd64.go;
// declarations shared with all Unix ports live in stubs2.go / mmap.go and
// are intentionally NOT redeclared here.
//
// Known limitations, tracked in stuff/GOHURD.md (hurdmon repo):
//   - S2: no futex in Hurd glibc; notes/locks use the lock_sema.go
//     condvar emulation below.
//   - No auxv on Hurd: auxv_none.go's empty sysargs applies; page size
//     comes from getpagesize in osinit.

package runtime

import (
	"internal/abi"
	"unsafe"
)

type mOS struct {
	// Mirrors of pthread_mutex_t (32 bytes) and pthread_cond_t (40 bytes)
	// from the cross toolchain's <pthread.h>. lock_sema.go parks threads
	// on this condvar; Hurd glibc has no futex (verified with nm on
	// libc.so.0.3), so there is no cheaper primitive available.
	mutex   [32]byte
	cond    [40]byte
	count   int32
	created bool
}

// pthreadAttrSize is sizeof(pthread_attr_t) in Hurd glibc.
const pthreadAttrSize = 48

// hurdSystemStackSize is the pthread stack used for each M's g0 stack.
// Hurd's pthread attribute reports a zero stack size, and mstart0 needs a
// non-zero provisional size before minit can query the real bounds. One
// megabyte also leaves room for the libc helpers that the syscall package
// runs on g0; their Hurd RPC stubs and libc internals use far more stack
// than a goroutine's reserved C-code slack.
const hurdSystemStackSize = 1 << 20

// hurdCall6 is implemented in sys_hurd_amd64.s. It is called from the
// syscall package's assembly trampolines, not from Go code.
//
//go:linknamestd hurdCall6
func hurdCall6(fn, a1, a2, a3, a4, a5, a6 uintptr) int64

// libc wrappers implemented in sys_hurd_amd64.s.
//
//go:noescape
func pthread_mutex_init(m *byte, attr unsafe.Pointer) int32

//go:noescape
func pthread_cond_init(c *byte, attr unsafe.Pointer) int32

// The park and wakeup paths (semasleep, semawakeup) route their libc calls
// through libcCall: it records m.libcallpc/sp/g around the C call, which
// tracebacktrap needs to produce a traceback of a thread parked inside libc
// (the signal context alone points into glibc's mach_msg/pthread code, which
// has no Go pclntab and an untraceable frame-pointer chain). Without this,
// GOTRACEBACK=crash dumps of parked threads lose all system-stack frames
// (TestPanicSystemstack). The remaining pthread calls only run at thread
// setup time and never park.

//go:nosplit
//go:cgo_unsafe_args
func pthread_mutex_lock(m *byte) int32 {
	ret := libcCall(unsafe.Pointer(abi.FuncPCABI0(pthread_mutex_lock_trampoline)), unsafe.Pointer(&m))
	KeepAlive(m)
	return ret
}

func pthread_mutex_lock_trampoline()

//go:nosplit
//go:cgo_unsafe_args
func pthread_mutex_unlock(m *byte) int32 {
	ret := libcCall(unsafe.Pointer(abi.FuncPCABI0(pthread_mutex_unlock_trampoline)), unsafe.Pointer(&m))
	KeepAlive(m)
	return ret
}

func pthread_mutex_unlock_trampoline()

//go:nosplit
//go:cgo_unsafe_args
func pthread_cond_signal(c *byte) int32 {
	ret := libcCall(unsafe.Pointer(abi.FuncPCABI0(pthread_cond_signal_trampoline)), unsafe.Pointer(&c))
	KeepAlive(c)
	return ret
}

func pthread_cond_signal_trampoline()

//go:nosplit
//go:cgo_unsafe_args
func pthread_cond_wait(c *byte, m *byte) int32 {
	ret := libcCall(unsafe.Pointer(abi.FuncPCABI0(pthread_cond_wait_trampoline)), unsafe.Pointer(&c))
	KeepAlive(c)
	KeepAlive(m)
	return ret
}

func pthread_cond_wait_trampoline()

//go:nosplit
//go:cgo_unsafe_args
func pthread_cond_timedwait(c *byte, m *byte, ts *timespec) int32 {
	ret := libcCall(unsafe.Pointer(abi.FuncPCABI0(pthread_cond_timedwait_trampoline)), unsafe.Pointer(&c))
	KeepAlive(c)
	KeepAlive(m)
	KeepAlive(ts)
	return ret
}

func pthread_cond_timedwait_trampoline()

//go:noescape
func pthread_attr_init(attr *byte) int32

//go:noescape
func pthread_attr_setstack(attr *byte, stack uintptr, size uintptr) int32

//go:noescape
func pthread_attr_setstacksize(attr *byte, size uintptr) int32

//go:noescape
func pthread_attr_setdetachstate(attr *byte, state int32) int32

//go:noescape
func pthread_attr_getstacksize(attr *byte, size *uintptr) int32

//go:noescape
func pthread_attr_getstack(attr *byte, addr, size *uintptr) int32

//go:noescape
func pthread_getattr_np(tid uint64, attr *byte) int32

//go:noescape
func pthread_attr_destroy(attr *byte) int32

//go:noescape
func pthread_create(tid *uint64, attr *byte, start unsafe.Pointer, arg unsafe.Pointer) int32

//go:noescape
func pthread_self() uint64

//go:noescape
func pthread_kill(tid uint64, sig int32) int32

//go:noescape
func clock_gettime(clk int32, ts *timespec) int32

//go:noescape
func sigaction(sig uintptr, new, old *sigactiont) int32

//go:noescape
func sigaltstack(new, old *stackt) int32

//go:noescape
func sigprocmask(how int32, new, old *sigset) int32

//go:noescape
func setitimer(mode int32, new, old *itimerval) int32

//go:noescape
func pipe2(flags int32) (r, w, errno int32)

//go:noescape
func getrandom(buf *byte, n uint32, flags uint32) int32

//go:noescape
func sched_yield() int32

//go:noescape
func sysconf(name int32) int64

//go:noescape
func getpagesize() int32

func walltime() (sec int64, nsec int32) {
	var ts timespec
	clock_gettime(_CLOCK_REALTIME, &ts)
	return ts.tv_sec, int32(ts.tv_nsec)
}

//go:noescape
func getpid() int32

//go:noescape
func getuid() int32

//go:noescape
func geteuid() int32

//go:noescape
func getgid() int32

//go:noescape
func getegid() int32

//go:noescape
func kill(pid int32, sig int32) int32

//go:noescape
func nanosleep(req *timespec, rem *timespec) int32

//go:noescape
func fcntl(fd int32, cmd int32, arg int32) (ret int32, errno int32)

//go:noescape
func poll(fds *pollfd, n uintptr, timeout int32) int32

// cgoSigtramp is provided by runtime/cgo in cgo builds (the
// os_darwin.go model); the linker only needs it when iscgo is set.
func cgoSigtramp()

// Called from C (pthread_create start routine); see threadentry below.
func threadentry()

// sigPerThreadSyscall is only used on Linux, so we assign a bogus signal
// number, as the other non-Linux ports do.
const sigPerThreadSyscall = 1 << 31

//go:nosplit
func runPerThreadSyscall() {
	throw("runPerThreadSyscall only valid on linux")
}

//go:noescape
func osyield()

//go:nosplit
func osyield_no_g() {
	osyield()
}

var sigset_all = sigset{0xffffffff} // signals 1..32, NSIG=33

// One-time notifications, semaphores emulated with a pthread mutex and
// condvar per m (lock_sema.go).

func semacreate(mp *m) {
	if mp.mOS.created {
		return
	}
	mp.mOS.created = true
	if err := pthread_mutex_init(&mp.mOS.mutex[0], nil); err != 0 {
		throw("pthread_mutex_init")
	}
	if err := pthread_cond_init(&mp.mOS.cond[0], nil); err != 0 {
		throw("pthread_cond_init")
	}
}

//go:nosplit
func semasleep(ns int64) int32 {
	var start int64
	if ns >= 0 {
		start = nanotime()
	}
	g := getg()
	mp := g.m
	if g == mp.gsignal {
		// The pthread functions are not async-signal-safe, same reasoning
		// as os_darwin.go.
		throw("semasleep on Hurd signal stack")
	}
	pthread_mutex_lock(&mp.mOS.mutex[0])
	for {
		if mp.mOS.count > 0 {
			mp.mOS.count--
			pthread_mutex_unlock(&mp.mOS.mutex[0])
			return 0
		}
		if ns < 0 {
			pthread_cond_wait(&mp.mOS.cond[0], &mp.mOS.mutex[0])
		} else {
			// pthread_cond_timedwait uses CLOCK_REALTIME by default;
			// convert the relative deadline to an absolute REALTIME one.
			var ts timespec
			clock_gettime(_CLOCK_REALTIME, &ts)
			ts.tv_sec += ns / 1e9
			ts.tv_nsec += ns % 1e9
			if ts.tv_nsec >= 1e9 {
				ts.tv_sec++
				ts.tv_nsec -= 1e9
			}
			pthread_cond_timedwait(&mp.mOS.cond[0], &mp.mOS.mutex[0], &ts)
		}
		if ns >= 0 && nanotime()-start >= ns {
			break
		}
	}
	pthread_mutex_unlock(&mp.mOS.mutex[0])
	return -1
}

func semawakeup(mp *m) {
	if g := getg(); g == g.m.gsignal {
		throw("semawakeup on Hurd signal stack")
	}
	pthread_mutex_lock(&mp.mOS.mutex[0])
	mp.mOS.count++
	if mp.mOS.count > 0 {
		pthread_cond_signal(&mp.mOS.cond[0])
	}
	pthread_mutex_unlock(&mp.mOS.mutex[0])
}

// The read and write file descriptors used by the sigNote functions.
var sigNoteRead, sigNoteWrite int32

// sigNoteErrno holds the errno of a failed sigNoteSetupPipe call.
var sigNoteErrno int32

// sigNoteSetup initializes a single, there-can-only-be-one, async-signal-safe note.
//
// The notes on Hurd are normally implemented with the pthread mutex and
// condvar emulation in lock_sema.go, but pthread_mutex_lock,
// pthread_cond_signal and pthread_mutex_unlock are not async-signal-safe.
// There is only one case where we need to wake up a note from a signal
// handler: the sigsend function. The signal handler code does not require
// all the features of notes: it does not need to do a timed wait.
// This is a separate implementation of notes, based on a pipe, that does
// not support timed waits but is async-signal-safe.
func sigNoteSetup(*note) {
	if sigNoteRead != 0 || sigNoteWrite != 0 {
		// Generalizing this would require avoiding the pipe-fork-closeonexec race, which entangles syscall.
		throw("duplicate sigNoteSetup")
	}
	// The pipe must be created on the system stack: Hurd's glibc implements
	// pipe2 with socketpair, and the socket-server lookup in that path needs
	// more stack than a goroutine stack keeps free below the current frame.
	systemstack(sigNoteSetupPipe)
	if sigNoteErrno != 0 {
		println("runtime: pipe2 failed with", sigNoteErrno)
		throw("pipe failed")
	}
}

// sigNoteSetupPipe creates the sigNote pipe.
// It must run on the system stack; see sigNoteSetup.
//
//go:systemstack
func sigNoteSetupPipe() {
	// Both ends are non-blocking: the write end must not block the signal
	// handler that wakes the note up, and the read end is polled instead of
	// read from directly.
	sigNoteRead, sigNoteWrite, sigNoteErrno = pipe2(_O_NONBLOCK | _O_CLOEXEC)
}

// sigNoteWakeup wakes up a thread sleeping on a note created by sigNoteSetup.
func sigNoteWakeup(*note) {
	var b byte
	write1(uintptr(sigNoteWrite), unsafe.Pointer(&b), 1)
}

// sigNoteSleep waits for a note created by sigNoteSetup to be woken.
//
// The read end of the pipe is non-blocking, so the wait is done with
// poll(2) rather than with a blocking read.
func sigNoteSleep(*note) {
	var fds [1]pollfd
	fds[0].fd = sigNoteRead
	fds[0].events = _POLLIN
	var b byte
	for {
		entersyscallblock()
		n := poll(&fds[0], 1, -1)
		exitsyscall()
		if n == -_EINTR {
			continue
		}
		if n < 0 {
			println("runtime: poll failed with", -n)
			throw("runtime: sigNoteSleep poll failed")
		}
		if read(sigNoteRead, noescape(unsafe.Pointer(&b)), 1) == 1 {
			return
		}
	}
}

func newosproc(mp *m) {
	var attr [pthreadAttrSize]byte
	var oset sigset
	// Disable signals during thread creation, so the new thread starts
	// with signals disabled; minit installs the real mask. Same reasoning
	// as os_linux.go / os_darwin.go.
	sigprocmask(_SIG_SETMASK, &sigset_all, &oset)
	if err := pthread_attr_init(&attr[0]); err != 0 {
		throw("pthread_attr_init")
	}
	// Threads are never joined; the runtime frees the m itself.
	if err := pthread_attr_setdetachstate(&attr[0], _PTHREAD_CREATE_DETACHED); err != 0 {
		throw("pthread_attr_setdetachstate")
	}
	// pthread allocates the g0 stack (mStackIsSystemAllocated); mstart0
	// derives the stack bounds from the size, as on Darwin. Hurd's default
	// attribute has a zero stack size, so set an explicit size before
	// creating the thread.
	if err := pthread_attr_setstacksize(&attr[0], hurdSystemStackSize); err != 0 {
		throw("pthread_attr_setstacksize")
	}
	var stacksize uintptr
	if err := pthread_attr_getstacksize(&attr[0], &stacksize); err != 0 {
		throw("pthread_attr_getstacksize")
	}
	mp.g0.stack.hi = stacksize // for mstart0
	ret := retryOnEAGAIN(func() int32 {
		return pthread_create(&mp.procid, &attr[0], unsafe.Pointer(abi.FuncPCABI0(threadentry)), unsafe.Pointer(mp))
	})
	pthread_attr_destroy(&attr[0])
	sigprocmask(_SIG_SETMASK, &oset, nil)
	if ret != 0 {
		print("runtime: failed to create new OS thread (have ", mcount(), " already; errno=", ret, ")\n")
		throw("newosproc")
	}
}

// Version of newosproc that doesn't require a valid G.
//
//go:nosplit
func newosproc0(stacksize uintptr, fn unsafe.Pointer) {
	stack := sysAlloc(stacksize, &memstats.stacks_sys, "OS thread stack")
	if stack == nil {
		writeErrStr(failallocatestack)
		exit(1)
	}
	var attr [pthreadAttrSize]byte
	if err := pthread_attr_init(&attr[0]); err != 0 {
		throw("pthread_attr_init")
	}
	if err := pthread_attr_setstack(&attr[0], uintptr(stack), stacksize); err != 0 {
		throw("pthread_attr_setstack")
	}
	var tid uint64
	ret := pthread_create(&tid, &attr[0], fn, nil)
	pthread_attr_destroy(&attr[0])
	if ret != 0 {
		writeErrStr(failthreadcreate)
		exit(1)
	}
}

// Called to do synchronous initialization of Go code built with
// -buildmode=c-archive or -buildmode=c-shared.
//
//go:nosplit
//go:nowritebarrierrec
func libpreinit() {
	initsig(true)
}

func osinit() {
	numCPUStartup = getCPUCount()
	if physPageSize == 0 {
		physPageSize = uintptr(getpagesize())
	}
}

//go:systemstack
func getCPUCount() int32 {
	// glibc-hurd does not implement sched_getaffinity, so ask
	// sysconf(_SC_NPROCESSORS_ONLN) instead; it reads the kernel's host
	// information and reports the configured CPUs.
	const _SC_NPROCESSORS_ONLN = 84 // <bits/confname.h>, glibc
	if n := sysconf(_SC_NPROCESSORS_ONLN); n > 0 {
		return int32(n)
	}
	return 1
}

func getPageSize() uintptr {
	return uintptr(getpagesize())
}

// Hurd glibc provides getrandom (verified with nm on libc.so.0.3), so no
// /dev/urandom fallback is needed.
func readRandom(r []byte) int {
	n := getrandom(&r[0], uint32(len(r)), 0)
	if n < 0 {
		return 0
	}
	return int(n)
}

func goenvs() {
	goenvs_unix()
}

// Called to initialize a new m (including the bootstrap m).
// Called on the parent thread (main thread in case of bootstrap), can allocate memory.
func mpreinit(mp *m) {
	mp.gsignal = malg(32 * 1024)
	mp.gsignal.m = mp
}

// Called to initialize a new m (including the bootstrap m).
// Called on the new thread, cannot allocate memory.
func minit() {
	mp := getg().m
	mp.procid = pthread_self()
	// needm(signal=true) bounds g0 around the stack the handler is actually
	// running on, which need not be the pthread stack: on Hurd a handler can
	// run on an M's gsignal stack while pthread_getattr_np reports the pthread
	// stack. Replacing the bounds there then leaves sp ~16 MiB outside g0 and
	// the next nosplit prologue throws "morestack on g0" (rtp4.log crash,
	// 2026-11-29), so only refine the bounds on real thread start.
	if !mp.isExtraInSig {
		initHurdStackBounds(mp)
	}
	minitSignals()
	initHurdSignalStackFlags()
	checkHurdSignalStack(mp)
}

// initHurdStackBounds replaces mstart0's provisional stack bounds with the
// actual pthread stack bounds. mstart0 only receives the stack size on Hurd,
// so without this lookup a signal delivered on the pthread stack cannot be
// recognized as a system-stack signal.
//
// HTL describes the initial thread's stack with vm_region on
// __libc_stack_end, but Hurd's exec/glibc startup carves the top page of the
// initial stack into a separate region (a guard page above the last usable
// page), so vm_region reports only that last page (4 KiB) as the "stack".
// Adopting that as g0's bounds overflows g0 immediately ("morestack on g0"
// in minitSignals). Accept HTL's answer only when it is plausible and
// contains the current SP; otherwise fall back to a generous synthetic
// window covering the initial thread's real stack (16 MiB, see
// mach_setup_thread in glibc). Go-created threads always get their full
// stack recorded at pthread_create time, so they take the HTL path.
func initHurdStackBounds(mp *m) {
	var attr [pthreadAttrSize]byte
	if err := pthread_getattr_np(mp.procid, &attr[0]); err != 0 {
		throw("pthread_getattr_np")
	}
	var stackAddr, stackSize uintptr
	if err := pthread_attr_getstack(&attr[0], &stackAddr, &stackSize); err != 0 {
		throw("pthread_attr_getstack")
	}
	pthread_attr_destroy(&attr[0])
	pageSize := getPageSize()
	var anchor byte
	sp := uintptr(unsafe.Pointer(&anchor))
	if stackSize >= minPlausibleG0Stack && sp >= stackAddr && sp < stackAddr+stackSize {
		setG0Stack(mp, stackAddr, stackAddr+stackSize)
		return
	}
	hi := (sp + pageSize) &^ (pageSize - 1) + 2*pageSize
	lo := hi - initialThreadStackSize - 2*pageSize
	setG0Stack(mp, lo, hi)
}

const minPlausibleG0Stack = 512 << 10   // 512 KiB; Go-created threads get 1 MiB
const initialThreadStackSize = 16 << 20 // glibc's STACK_SIZE for the initial thread

func setG0Stack(mp *m, lo, hi uintptr) {
	mp.g0.stack.lo = lo
	mp.g0.stack.hi = hi
	mp.g0.stackguard0 = lo + stackGuard
	mp.g0.stackguard1 = mp.g0.stackguard0
}

// initHurdSignalStackFlags ensures that inherited Go signal handlers on a
// new Hurd thread request the alternate signal stack. Signal dispositions
// are shared by Hurd's global signal receivers, but sigaltstack is per thread.
func initHurdSignalStackFlags() {
	goHandler := abi.FuncPCABI0(sigtramp)
	for i := uint32(0); i < _NSIG; i++ {
		if getsig(i) == goHandler {
			setsigstack(i)
		}
	}
}

// checkHurdSignalStack verifies that Hurd installed the Go signal stack on
// this thread. Hurd keeps sigaltstack state per thread, so an inherited or
// stale alternate stack would make signal handling use the wrong memory.
func checkHurdSignalStack(mp *m) {
	if !mp.newSigstack {
		return
	}
	var st stackt
	if sigaltstack(nil, &st) != 0 {
		throw("sigaltstack")
	}
	if st.ss_flags&_SS_DISABLE != 0 ||
		st.ss_sp != mp.gsignal.stack.lo ||
		st.ss_size != mp.gsignal.stack.hi-mp.gsignal.stack.lo {
		throw("sigaltstack mismatch")
	}
}

// Called from dropm to undo the effect of an minit.
//
//go:nosplit
func unminit() {
	unminitSignals()
	getg().m.procid = 0
}

// Called from exitm, but not from drop, to undo the effect of thread-owned
// resources in minit, semacreate, or elsewhere. Do not take locks after calling this.
func mdestroy(mp *m) {
}

func sigtramp()

//go:nosplit
//go:nowritebarrierrec
func setsig(i uint32, fn uintptr) {
	var sa sigactiont
	// glibc-hurd restores registers from struct sigcontext, not from the
	// ucontext_t supplied to SA_SIGINFO handlers. Use the traditional
	// handler ABI so runtime signal-frame changes take effect.
	sa.sa_flags = _SA_ONSTACK | _SA_RESTART
	sa.sa_mask = sigset_all
	if fn == abi.FuncPCABIInternal(sighandler) { // matches the callers in signal_unix.go
		fn = abi.FuncPCABI0(sigtramp)
	}
	sa.sa_handler = fn
	if sigaction(uintptr(i), &sa, nil) != 0 {
		throw("sigaction")
	}
	if fn == abi.FuncPCABI0(sigtramp) {
		var installed sigactiont
		if sigaction(uintptr(i), nil, &installed) != 0 {
			throw("sigaction")
		}
		if installed.sa_flags&_SA_ONSTACK == 0 {
			throw("sigaction missing SA_ONSTACK")
		}
	}
}

//go:nosplit
//go:nowritebarrierrec
func setsigstack(i uint32) {
	var sa sigactiont
	sigaction(uintptr(i), nil, &sa)
	if sa.sa_flags&_SA_ONSTACK != 0 {
		return
	}
	sa.sa_flags |= _SA_ONSTACK
	sigaction(uintptr(i), &sa, nil)
}

//go:nosplit
//go:nowritebarrierrec
func getsig(i uint32) uintptr {
	var sa sigactiont
	sigaction(uintptr(i), nil, &sa)
	return sa.sa_handler
}

// setSignalstackSP sets the ss_sp field of a stackt.
//
//go:nosplit
func setSignalstackSP(s *stackt, sp uintptr) {
	s.ss_sp = sp
}

//go:nosplit
func sigaddset(mask *sigset, i int) {
	mask[0] |= 1 << (uint32(i) - 1)
}

func sigdelset(mask *sigset, i int) {
	mask[0] &^= 1 << (uint32(i) - 1)
}

// sysSigaction calls the sigaction libc wrapper.
//
//go:nosplit
func sysSigaction(sig uint32, new, old *sigactiont) {
	if sigaction(uintptr(sig), new, old) != 0 {
		systemstack(func() {
			throw("sigaction failed")
		})
	}
}

// fixSigactionForCgo is needed on Linux only.
//
//go:nosplit
func fixSigactionForCgo(new *sigactiont) {}

// raise sends a signal to the calling thread (pthread_kill(pthread_self,
// sig)); it must be nosplit because it is used by the signal handler
// before it definitely has a Go stack.
//
//go:nosplit
func raise(sig uint32)

func signalM(mp *m, sig int) {
	pthread_kill(mp.procid, int32(sig))
}

func raiseproc(sig uint32)

// Hurd has no auxv (see GOHURD.md E-note on sysauxv); page size comes from
// getpagesize in osinit.
func sysauxv(auxv []uintptr) (pairs int) {
	return 0
}

func setProcessCPUProfiler(hz int32) {
	setProcessCPUProfilerTimer(hz)
}

func setThreadCPUProfiler(hz int32) {
	setThreadCPUProfilerHz(hz)
}

//go:nosplit
func validSIGPROF(mp *m, c *sigctxt) bool {
	return true
}
