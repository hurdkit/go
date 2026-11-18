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

// libc wrappers implemented in sys_hurd_amd64.s.
//
//go:noescape
func pthread_mutex_init(m *byte, attr unsafe.Pointer) int32

//go:noescape
func pthread_cond_init(c *byte, attr unsafe.Pointer) int32

//go:noescape
func pthread_mutex_lock(m *byte) int32

//go:noescape
func pthread_mutex_unlock(m *byte) int32

//go:noescape
func pthread_cond_signal(c *byte) int32

//go:noescape
func pthread_cond_wait(c *byte, m *byte) int32

//go:noescape
func pthread_cond_timedwait(c *byte, m *byte, ts *timespec) int32

//go:noescape
func pthread_attr_init(attr *byte) int32

//go:noescape
func pthread_attr_setstack(attr *byte, stack uintptr, size uintptr) int32

//go:noescape
func pthread_attr_setdetachstate(attr *byte, state int32) int32

//go:noescape
func pthread_attr_getstacksize(attr *byte, size *uintptr) int32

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
func sched_getaffinity(pid int32, size uintptr, mask *byte) int32

//go:noescape
func sched_yield() int32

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

func newosproc(mp *m) {
	var attr [48]byte // sizeof(pthread_attr_t)=48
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
	// derives the stack bounds from the size, as on Darwin.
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
	var attr [48]byte // sizeof(pthread_attr_t)=48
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
	// sched_getaffinity over the full cpu_set_t (128 bytes, 1024 CPUs),
	// as on Linux (os_linux.go).
	const cpuSetSize = 128 // sizeof(cpu_set_t), <sched.h> of the cross toolchain
	var mask [cpuSetSize]byte
	if sched_getaffinity(0, cpuSetSize, &mask[0]) != 0 {
		return 1
	}
	n := int32(0)
	for _, v := range mask {
		for v != 0 {
			n += int32(v & 1)
			v >>= 1
		}
	}
	if n == 0 {
		return 1
	}
	return n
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
	getg().m.procid = pthread_self()
	minitSignals()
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
	sa.sa_flags = _SA_SIGINFO | _SA_ONSTACK | _SA_RESTART
	sa.sa_mask = sigset_all
	if fn == abi.FuncPCABIInternal(sighandler) { // matches the callers in signal_unix.go
		fn = abi.FuncPCABI0(sigtramp)
	}
	sa.sa_handler = fn
	sigaction(uintptr(i), &sa, nil)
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
