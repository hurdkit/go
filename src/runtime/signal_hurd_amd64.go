// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Signal context support for GNU/Hurd x86-64.
//
// glibc-hurd restores registers from struct sigcontext during sigreturn.
// Changes made to the ucontext_t supplied to an SA_SIGINFO handler are
// ignored, so the runtime uses Hurd's traditional handler ABI:
//
//	void handler(int signal, int code, struct sigcontext *context)
//
// The Go signal trampoline therefore passes the legacy sigcode separately
// and interprets the third argument as a struct sigcontext.

package runtime

import "unsafe"

type sigctxt struct {
	info *siginfo
	ctxt unsafe.Pointer
}

//go:nosplit
//go:nowritebarrierrec
func (c *sigctxt) regs() *sigcontext {
	return (*sigcontext)(c.ctxt)
}

func (c *sigctxt) rax() uint64 { return c.regs().sc_rax }
func (c *sigctxt) rbx() uint64 { return c.regs().sc_rbx }
func (c *sigctxt) rcx() uint64 { return c.regs().sc_rcx }
func (c *sigctxt) rdx() uint64 { return c.regs().sc_rdx }
func (c *sigctxt) rdi() uint64 { return c.regs().sc_rdi }
func (c *sigctxt) rsi() uint64 { return c.regs().sc_rsi }
func (c *sigctxt) rbp() uint64 { return c.regs().sc_rbp }

// rsp returns the stack pointer of the interrupted thread.
//
// glibc-hurd's signal trampoline copies the interrupted thread state into
// the sigcontext (sysdeps/mach/hurd/x86/trampoline.c, the memcpy into
// scp->sc_i386_thread_state) *before* it points the thread state at the
// signal frame (state->basic.ursp = sigsp). The sigcontext therefore
// never sees the signal frame's stack pointer: sc_ursp and sc_rsp both
// hold the stack pointer the thread had when the signal was delivered
// (the trampoline's "gratuitous esp slot" copy of the same value).
//
// That is the pointer the runtime needs: it is the interrupted context's
// stack pointer, and it is also the field sigreturn restores, so rsp()
// and set_rsp() must agree on sc_ursp.
//
// The signal *frame* lives elsewhere (below the interrupted stack pointer,
// or on the alternate signal stack when SA_ONSTACK is honored); the
// runtime never needs it, because sigreturn reconstructs the interrupted
// context from the sigcontext alone.
func (c *sigctxt) rsp() uint64 { return c.regs().sc_ursp }
func (c *sigctxt) r8() uint64  { return c.regs().sc_r8 }
func (c *sigctxt) r9() uint64  { return c.regs().sc_r9 }
func (c *sigctxt) r10() uint64 { return c.regs().sc_r10 }
func (c *sigctxt) r11() uint64 { return c.regs().sc_r11 }
func (c *sigctxt) r12() uint64 { return c.regs().sc_r12 }
func (c *sigctxt) r13() uint64 { return c.regs().sc_r13 }
func (c *sigctxt) r14() uint64 { return c.regs().sc_r14 }
func (c *sigctxt) r15() uint64 { return c.regs().sc_r15 }

//go:nosplit
//go:nowritebarrierrec
func (c *sigctxt) rip() uint64 { return c.regs().sc_rip }

func (c *sigctxt) rflags() uint64 { return c.regs().sc_rfl }
func (c *sigctxt) cs() uint64     { return uint64(c.regs().sc_cs) }
func (c *sigctxt) fs() uint64     { return 0 }
func (c *sigctxt) gs() uint64     { return 0 }

func (c *sigctxt) sigcode() uint64 {
	if c.info.si_code != 0 {
		return uint64(c.info.si_code)
	}
	if c.regs().sc_error != 0 {
		switch c.info.si_signo {
		case _SIGSEGV:
			return _SEGV_MAPERR
		case _SIGBUS:
			return _BUS_ADRERR
		default:
			return 1
		}
	}
	if c.info.si_signo == _SIGFPE {
		switch uint64(c.info.si_band) {
		case _HURD_FPE_INTDIV_FAULT:
			return _FPE_INTDIV
		case _HURD_FPE_INTOVF_TRAP:
			return _FPE_INTOVF
		}
	}
	return uint64(c.info.si_band)
}

func (c *sigctxt) sigaddr() uint64 { return c.info.si_addr }

func (c *sigctxt) set_rip(x uint64)     { c.regs().sc_rip = x }
func (c *sigctxt) set_rsp(x uint64)     { c.regs().sc_ursp = x }
func (c *sigctxt) set_sigcode(x uint64) { c.info.si_code = int32(x) }
func (c *sigctxt) set_sigaddr(x uint64) { c.info.si_addr = x }

func (c *sigctxt) fixsigcode(sig uint32) {}
