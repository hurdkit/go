// netpoll for GNU/Hurd x86-64, built on poll(2) (GOHURD.md §4.2): Hurd
// glibc has no epoll (verified: no epoll_create outside the Linux sysdeps
// of the cross toolchain's glibc), so the runtime tracks the watched set
// itself and calls poll(2) on it each round. Level-triggered poll makes
// netpollarm a no-op; the O(n) rebuild per round is the accepted v1 cost
// (GOHURD.md S4). POLL* values from <poll.h> of the cross toolchain
// (POLLRDHUP does not exist there).

//go:build hurd

package runtime

import (
	"internal/runtime/atomic"
	"unsafe"
)

const netpollMaxWatch = 1024 // bounded watched-fd set; see above

// netpollSpinMax is the longest wait that the runtime performs by
// spinning on the monotonic clock instead of by polling.
//
// Hurd's poll(2) rounds its timeout up to the granularity of the Mach
// clock tick, which is about 20ms (measured on the reference
// configuration: a poll with a 1ms timeout returns after 20ms). The
// runtime's timers have to be more precise than that: a timer that is
// due in a microsecond must not fire tens of milliseconds late. Short
// waits are therefore done by spinning, which is accurate to a few
// microseconds, at the cost of burning CPU while the runtime waits.
const netpollSpinMax = 20 * 1e6 // ns

// netpollSpinCheck is the time between the checks for a pending
// netpollBreak while spinning.
const netpollSpinCheck = 50 * 1e3 // ns

type netpollWatch struct {
	pd   *pollDesc
	fd   uintptr
	seq  uintptr // pd.fdseq at registration, staleness tag
	next *netpollWatch
}

var (
	netpollWatches  *netpollWatch // protected by netpollLock
	netpollLock     mutex
	netpollPollLock mutex         // serializes use of the shared poll buffers
	netpollSelfPipe [2]int32      // [0] read end polled by netpoll, [1] written by netpollbreak
	netpollWakeSig  atomic.Uint32

	// Filled in by netpollinitPipe, which runs on the system stack.
	netpollPipeR, netpollPipeW, netpollPipeErrno int32

	// The system stack cannot grow, so the watch arrays must not be part of
	// netpoll's stack frame. netpollPollLock allows one poller to use them
	// at a time.
	netpollFds [netpollMaxWatch + 1]pollfd
	netpollPds [netpollMaxWatch]taggedWatch
)

// netpollinit creates the self-pipe that the runtime uses to wake up the
// poller.
//
// The pipe is created on the system stack. Hurd's glibc implements pipe2
// with socketpair, and the socket-server lookup in that path needs more
// stack than a goroutine stack keeps free below the current frame. A libc
// frame that reaches past the goroutine stack's low bound overwrites the
// stack of an adjacent goroutine.
func netpollinit() {
	systemstack(netpollinitPipe)
	if netpollPipeErrno != 0 {
		println("runtime: pipe2 failed with", netpollPipeErrno)
		throw("runtime: netpollinit failed")
	}
	netpollSelfPipe[0] = netpollPipeR
	netpollSelfPipe[1] = netpollPipeW
}

// netpollinitPipe creates the netpoll self-pipe. It must run on the system
// stack; see netpollinit.
//
//go:systemstack
func netpollinitPipe() {
	netpollPipeR, netpollPipeW, netpollPipeErrno = pipe2(_O_NONBLOCK)
}

func netpollIsPollDescriptor(fd uintptr) bool {
	return fd == uintptr(netpollSelfPipe[0])
}

func netpollopen(fd uintptr, pd *pollDesc) uintptr {
	w := new(netpollWatch)
	w.pd = pd
	w.fd = fd
	w.seq = pd.fdseq.Load()
	lock(&netpollLock)
	w.next = netpollWatches
	netpollWatches = w
	unlock(&netpollLock)
	return 0
}

func netpollclose(fd uintptr) uintptr {
	lock(&netpollLock)
	var prev *netpollWatch
	for w := netpollWatches; w != nil; prev, w = w, w.next {
		if w.fd == fd {
			if prev == nil {
				netpollWatches = w.next
			} else {
				prev.next = w.next
			}
			break
		}
	}
	unlock(&netpollLock)
	return 0
}

func netpollarm(pd *pollDesc, mode int) {
	throw("runtime: unused")
}

// netpollBreak interrupts a poll(2) in netpoll.
func netpollBreak() {
	// Failing to cas indicates there is an in-flight wakeup, so we're done here.
	if !netpollWakeSig.CompareAndSwap(0, 1) {
		return
	}
	var one byte = 1
	for {
		n := write1(uintptr(netpollSelfPipe[1]), noescape(unsafe.Pointer(&one)), 1)
		if n == 1 {
			break
		}
		if n == -_EINTR {
			continue
		}
		if n == -_EAGAIN {
			return
		}
		println("runtime: netpollBreak write failed with", -n)
		throw("runtime: netpollBreak write failed")
	}
}

// netpoll checks for ready network connections.
// Returns a list of goroutines that become runnable,
// and a delta to add to netpollWaiters.
// This must never return an empty list with a non-zero delta.
//
// delay < 0: blocks indefinitely
// delay == 0: does not block, just polls
// delay > 0: block for up to that many nanoseconds
func netpoll(delay int64) (gList, int32) {
	if !netpollinited() {
		return gList{}, 0
	}
	var waitms int32
	if delay < 0 {
		waitms = -1
	} else if delay == 0 {
		waitms = 0
	} else if delay < 1e6 {
		waitms = 1
	} else if delay < 1e15 {
		waitms = int32(delay / 1e6)
	} else {
		// An arbitrary cap on how long to wait for a timer.
		// 1e9 ms == ~11.5 days.
		waitms = 1e9
	}
	lock(&netpollPollLock)
	toRun, delta := netpollPoll(waitms, delay)
	unlock(&netpollPollLock)
	return toRun, delta
}

func netpollPoll(waitms int32, delay int64) (gList, int32) {
	var toRun gList
	delta := int32(0)
retry:
	lock(&netpollLock)
	n := 0
	netpollFds[0].fd = int32(netpollSelfPipe[0])
	netpollFds[0].events = _POLLIN
	n = 1
	for w := netpollWatches; w != nil && n <= netpollMaxWatch; w = w.next {
		netpollFds[n].fd = int32(w.fd)
		netpollFds[n].events = _POLLIN | _POLLOUT
		netpollPds[n-1].pd = w.pd
		netpollPds[n-1].seq = w.seq
		n++
	}
	unlock(&netpollLock)
	r := netpollWait(&netpollFds[0], uintptr(n), waitms, delay)
	if r < 0 {
		if r == -_EINTR {
			// If a timed sleep was interrupted, just return to
			// recalculate how long to sleep now.
			if waitms > 0 {
				return gList{}, 0
			}
			goto retry
		}
		println("runtime: poll failed with", -r)
		throw("runtime: netpoll failed")
	}
	if netpollFds[0].revents&_POLLIN != 0 {
		// netpollBreak woke us; drain the self-pipe. Only read when
		// blocking, as in the epoll implementation.
		if delay != 0 {
			var buf [16]byte
			read(netpollSelfPipe[0], noescape(unsafe.Pointer(&buf[0])), int32(len(buf)))
			netpollWakeSig.Store(0)
		}
	}
	for i := 1; i < n; i++ {
		revents := netpollFds[i].revents
		if revents == 0 {
			continue
		}
		tw := netpollPds[i-1]
		var mode int32
		if revents&(_POLLIN|_POLLHUP|_POLLERR|_POLLNVAL) != 0 {
			mode += 'r'
		}
		if revents&(_POLLOUT|_POLLHUP|_POLLERR|_POLLNVAL) != 0 {
			mode += 'w'
		}
		if mode != 0 {
			pd := tw.pd
			if pd.fdseq.Load() == tw.seq {
				pd.setEventErr(revents&_POLLERR != 0, tw.seq)
				delta += netpollready(&toRun, pd, mode)
			}
		}
	}
	return toRun, delta
}

// netpollWait waits until one of the descriptors in fds is ready or
// until the timeout expires, and returns the number of ready
// descriptors.
//
// Hurd's poll(2) rounds its timeout up to the granularity of the Mach
// clock tick, which is about 20ms, so a wait that is due sooner is done
// by spinning on the monotonic clock instead. The self-pipe is checked
// while spinning, so that a netpollBreak is not delayed by the spin.
//
// Like netpollPoll, this runs on the system stack.
func netpollWait(fds *pollfd, n uintptr, waitms int32, delay int64) int32 {
	if waitms <= 0 || delay > netpollSpinMax {
		return poll(fds, n, waitms)
	}
	deadline := nanotime() + delay
	nextCheck := int64(0)
	for {
		now := nanotime()
		if now >= deadline {
			break
		}
		if now >= nextCheck {
			var buf [16]byte
			r := read(netpollSelfPipe[0], noescape(unsafe.Pointer(&buf[0])), int32(len(buf)))
			if r > 0 {
				// netpollBreak was called and the self-pipe has
				// been drained; report the wakeup to the caller.
				netpollWakeSig.Store(0)
				break
			}
			nextCheck = now + netpollSpinCheck
		}
	}
	// Collect the descriptors that are ready now.
	return poll(fds, n, 0)
}

// taggedWatch pairs a pollDesc with the fdseq captured at registration.
type taggedWatch struct {
	pd  *pollDesc
	seq uintptr
}
