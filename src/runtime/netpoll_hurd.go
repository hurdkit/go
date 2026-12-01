// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// netpoll for GNU/Hurd x86-64, built on poll(2) (GOHURD.md §4.2): Hurd
// glibc has no epoll (verified: no epoll_create outside the Linux sysdeps
// of the cross toolchain's glibc), so the runtime tracks the watched set
// itself and calls poll(2) on it each round.
//
// The watched set lives in user space, so a poll(2) call blocked on a
// snapshot taken before a change can never observe that change: the
// scheduler also refuses to start a second poller while one is blocked
// (lastpoll gate), and netpollBreak is normally only sent for timer
// deadlines. Every mutation of the set therefore wakes the blocked
// poller (netpollopen, netpollclose, netpollarm), mirroring
// netpoll_aix.go's netpollwakeup. Without this, a goroutine parking on a
// descriptor registered or armed while the poller was already blocked is
// never reported ready and sleeps until an unrelated event breaks the
// poll.
//
// Entries are armed per mode (netpollarm, as on AIX/Solaris) instead of
// always polling POLLIN|POLLOUT: Hurd pipes are served by pflocal, and a
// pipe's read end reports write-readiness, so an unconditional both-mode
// mask makes every poll round return immediately and the poller spin,
// starving a single-vCPU guest.
//
// The blocking poll and the non-blocking polls use separate descriptor
// arrays. The scheduler lets only one M block in netpoll at a time (the
// lastpoll gate), so the blocking poll needs no lock, and it must not take
// one: a lock held across the blocking poll(2) would stall every other
// netpoll caller for the whole wait. The stop-the-world restart calls
// netpoll(0), so with a shared lock a garbage collection cycle would freeze
// the program until the blocked poll's timeout expired, which is the time
// until the next timer (minutes, for a test binary with a long alarm).
//
// POLL* values from <poll.h> of the cross toolchain (POLLRDHUP does not
// exist there).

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
	pd    *pollDesc
	fd    uintptr
	seq   uintptr // pd.fdseq at registration, staleness tag
	armed int16   // event mask polled for this entry, under netpollLock
	next  *netpollWatch
}

var (
	netpollWatches  *netpollWatch // protected by netpollLock
	netpollLock     mutex
	netpollPollLock mutex    // serializes the non-blocking polls' use of netpollFds
	netpollSelfPipe [2]int32 // [0] read end polled by netpoll, [1] written by netpollbreak
	netpollWakeSig  atomic.Uint32

	// Filled in by netpollinitPipe, which runs on the system stack.
	netpollPipeR, netpollPipeW, netpollPipeErrno int32

	// The system stack cannot grow, so the watch arrays must not be part of
	// netpoll's stack frame.
	//
	// The non-blocking polls share netpollFds and netpollPds under
	// netpollPollLock. The blocking poll uses a separate pair of arrays and
	// takes no lock: the scheduler's lastpoll gate lets only one M block in
	// netpoll at a time, and a lock held across the blocking poll(2) would
	// stall every other netpoll caller for the whole wait. The stop-the-world
	// restart calls netpoll(0), so such a stall would freeze the program
	// until the blocked poll's timeout expired.
	netpollFds      [netpollMaxWatch + 1]pollfd
	netpollPds      [netpollMaxWatch]taggedWatch
	netpollBlockFds [netpollMaxWatch + 1]pollfd
	netpollBlockPds [netpollMaxWatch]taggedWatch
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
	// A poller blocked in poll(2) is polling a snapshot without this
	// entry; wake it so the next round rebuilds the set.
	netpollBreak()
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
	// Drop the closed descriptor from a blocked poller's snapshot
	// promptly; otherwise its stale entry reports POLLNVAL every round.
	netpollBreak()
	return 0
}

// netpollarm arms pd for mode ('r' or 'w'). The poller reports readiness
// only for armed modes, and a blocked poller must be woken so the next
// round picks the new mask up.
func netpollarm(pd *pollDesc, mode int) {
	lock(&netpollLock)
	for w := netpollWatches; w != nil; w = w.next {
		if w.pd == pd {
			switch mode {
			case 'r':
				w.armed |= _POLLIN
			case 'w':
				w.armed |= _POLLOUT
			}
			break
		}
	}
	unlock(&netpollLock)
	netpollBreak()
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
	if delay == 0 {
		// A non-blocking poll must not wait for the blocking poller: the
		// stop-the-world restart calls netpoll(0) while another M may be
		// blocked in poll(2) until the next timer is due, which would stall
		// the whole program for the length of that wait.
		lock(&netpollPollLock)
		toRun, delta := netpollPoll(netpollFds[:], netpollPds[:], waitms, delay)
		unlock(&netpollPollLock)
		return toRun, delta
	}
	// The scheduler's lastpoll gate lets only one M block in netpoll at a
	// time, so the blocking poll needs no lock, and must not take one: the
	// lock would be held for the whole poll.
	toRun, delta := netpollPoll(netpollBlockFds[:], netpollBlockPds[:], waitms, delay)
	return toRun, delta
}

func netpollPoll(fds []pollfd, pds []taggedWatch, waitms int32, delay int64) (gList, int32) {
	var toRun gList
	delta := int32(0)
retry:
	lock(&netpollLock)
	n := 0
	fds[0].fd = int32(netpollSelfPipe[0])
	fds[0].events = _POLLIN
	n = 1
	for w := netpollWatches; w != nil && n <= netpollMaxWatch; w = w.next {
		fds[n].fd = int32(w.fd)
		fds[n].events = w.armed
		pds[n-1].pd = w.pd
		pds[n-1].seq = w.seq
		n++
	}
	unlock(&netpollLock)
	r := netpollWait(&fds[0], uintptr(n), waitms, delay)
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
