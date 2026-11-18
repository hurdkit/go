// sigctxt for GNU/Hurd x86-64: the C-ABI ucontext_t pointer delivered by
// glibc's signal trampoline, mirrored via the offsets in defs_hurd_amd64.go
// (modeled on runtime/signal_freebsd_amd64.go).
//
// Hurd gregs has no fs/gs slots (the 23-entry list ends at REG_CR2), so
// those accessors return 0; the generic unix signal code does not need them
// on this port.

package runtime

import "unsafe"

type sigctxt struct {
	info *siginfo
	ctxt unsafe.Pointer
}

//go:nosplit
//go:nowritebarrierrec
func (c *sigctxt) regs() *mcontext {
	return (*mcontext)(unsafe.Pointer(&(*ucontext)(c.ctxt).uc_mcontext))
}

func (c *sigctxt) rax() uint64 { return c.regs().gregs[_REG_RAX] }
func (c *sigctxt) rbx() uint64 { return c.regs().gregs[_REG_RBX] }
func (c *sigctxt) rcx() uint64 { return c.regs().gregs[_REG_RCX] }
func (c *sigctxt) rdx() uint64 { return c.regs().gregs[_REG_RDX] }
func (c *sigctxt) rdi() uint64 { return c.regs().gregs[_REG_RDI] }
func (c *sigctxt) rsi() uint64 { return c.regs().gregs[_REG_RSI] }
func (c *sigctxt) rbp() uint64 { return c.regs().gregs[_REG_RBP] }
func (c *sigctxt) rsp() uint64 { return c.regs().gregs[_REG_RSP] }
func (c *sigctxt) r8() uint64  { return c.regs().gregs[_REG_R8] }
func (c *sigctxt) r9() uint64  { return c.regs().gregs[_REG_R9] }
func (c *sigctxt) r10() uint64 { return c.regs().gregs[_REG_R10] }
func (c *sigctxt) r11() uint64 { return c.regs().gregs[_REG_R11] }
func (c *sigctxt) r12() uint64 { return c.regs().gregs[_REG_R12] }
func (c *sigctxt) r13() uint64 { return c.regs().gregs[_REG_R13] }
func (c *sigctxt) r14() uint64 { return c.regs().gregs[_REG_R14] }
func (c *sigctxt) r15() uint64 { return c.regs().gregs[_REG_R15] }

//go:nosplit
//go:nowritebarrierrec
func (c *sigctxt) rip() uint64 { return c.regs().gregs[_REG_RIP] }

func (c *sigctxt) rflags() uint64 { return c.regs().gregs[_REG_RFL] }
func (c *sigctxt) cs() uint64     { return c.regs().gregs[_REG_CS] }
func (c *sigctxt) fs() uint64     { return 0 }
func (c *sigctxt) gs() uint64     { return 0 }
func (c *sigctxt) sigcode() uint64 { return uint64(c.info.si_code) }
func (c *sigctxt) sigaddr() uint64 { return c.info.si_addr }

func (c *sigctxt) set_rip(x uint64)     { c.regs().gregs[_REG_RIP] = x }
func (c *sigctxt) set_rsp(x uint64)     { c.regs().gregs[_REG_RSP] = x }
func (c *sigctxt) set_sigcode(x uint64) { c.info.si_code = int32(x) }
func (c *sigctxt) set_sigaddr(x uint64) { c.info.si_addr = x }

func (c *sigctxt) fixsigcode(sig uint32) {}
