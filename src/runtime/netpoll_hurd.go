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

type netpollWatch struct {
	pd   *pollDesc
	fd   uintptr
	seq  uintptr // pd.fdseq at registration, staleness tag
	next *netpollWatch
}

var (
	netpollWatches  *netpollWatch // protected by netpollLock
	netpollLock     mutex
	netpollSelfPipe [2]int32 // [0] read end polled by netpoll, [1] written by netpollbreak
	netpollWakeSig  atomic.Uint32
)

func netpollinit() {
	r, w, errno := pipe2(_O_NONBLOCK)
	if errno != 0 {
		println("runtime: pipe2 failed with", errno)
		throw("runtime: netpollinit failed")
	}
	netpollSelfPipe[0] = r
	netpollSelfPipe[1] = w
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
	var toRun gList
	delta := int32(0)
	var fds [netpollMaxWatch + 1]pollfd
	var pds [netpollMaxWatch]taggedWatch
retry:
	lock(&netpollLock)
	n := 0
	fds[0].fd = int32(netpollSelfPipe[0])
	fds[0].events = _POLLIN
	n = 1
	for w := netpollWatches; w != nil && n <= netpollMaxWatch; w = w.next {
		fds[n].fd = int32(w.fd)
		fds[n].events = _POLLIN | _POLLOUT
		pds[n-1].pd = w.pd
		pds[n-1].seq = w.seq
		n++
	}
	unlock(&netpollLock)
	r := poll(&fds[0], uintptr(n), waitms)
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
	if fds[0].revents&_POLLIN != 0 {
		// netpollBreak woke us; drain the self-pipe. Only read when
		// blocking, as in the epoll implementation.
		if delay != 0 {
			var buf [16]byte
			read(netpollSelfPipe[0], noescape(unsafe.Pointer(&buf[0])), int32(len(buf)))
			netpollWakeSig.Store(0)
		}
	}
	for i := 1; i < n; i++ {
		revents := fds[i].revents
		if revents == 0 {
			continue
		}
		tw := pds[i-1]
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

// taggedWatch pairs a pollDesc with the fdseq captured at registration.
type taggedWatch struct {
	pd  *pollDesc
	seq uintptr
}
