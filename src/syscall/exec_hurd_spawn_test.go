// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build hurd

package syscall_test

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// The spawn helper in hurd/libc_hurd.c wires the child's descriptor
// table, working directory, session, and process group through
// posix_spawn file actions. These tests pin the cases that wiring
// got wrong historically: Dir combined with Setsid/Setpgid (the dir
// path used to return before applying spawn attributes), descriptor
// permutation cycles (a slot whose source sits in a lower slot that
// an earlier wire step overwrites), and wide descriptor tables (the
// first lifting implementation expanded every spawn to twice the
// table width and overflowed glibc spawni's alloca copies).

const spawnChildEnv = "GO_HURD_SYSCALL_TEST_SPAWN_CHILD"

func spawnChildMain(t *testing.T) bool {
	mode := os.Getenv(spawnChildEnv)
	if mode == "" {
		return false
	}
	if mode == "manyfd" {
		// The many-files child must not read stdin: with 600
		// inherited descriptors its stdin slot is the parent's,
		// and a Hurd guest test binary waiting on that slot
		// after a priming spawn wedges the parent in
		// ReadAll/Wait4. Print and exit instead.
		os.Stdout.WriteString("child manyfd ok\n")
		os.Exit(42)
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	fmtwd := wd
	if pgid, err := syscall.Getpgid(0); err == nil && pgid == os.Getpid() {
		fmtwd += " leader"
	}
	// fd 3 in the permutation test must be the original stdin; a
	// successful read distinguishes it from a closed slot.
	extra := "fd3-closed"
	if f := os.NewFile(3, "fd3"); f != nil {
		if _, err := f.Stat(); err == nil {
			extra = "fd3-open"
		}
		f = nil
	}
	b, _ := io.ReadAll(os.Stdin)
	os.Stdout.WriteString("child wd=" + fmtwd + " " + extra + " stdin=" + string(b) + "\n")
	os.Exit(42)
	return true
}

func startAndWait(t *testing.T, exe string, attr *syscall.ProcAttr) (string, syscall.WaitStatus, error) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	attr.Files = []uintptr{0, w.Fd(), 2}
	if attr.Env == nil {
		attr.Env = append(os.Environ(), spawnChildEnv+"=1")
	}
	pid, _, err := syscall.StartProcess(exe, []string{exe, "-test.run=^TestSpawnChildHelper$"}, attr)
	w.Close()
	if err != nil {
		return "", 0, err
	}
	out, _ := io.ReadAll(r)
	var ws syscall.WaitStatus
	if _, err := syscall.Wait4(pid, &ws, 0, nil); err != nil {
		t.Fatal(err)
	}
	return string(out), ws, nil
}

func TestSpawnChildHelper(t *testing.T) {
	spawnChildMain(t)
}

func TestSpawnDir(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	out, ws, err := startAndWait(t, exe, &syscall.ProcAttr{Dir: dir})
	if err != nil {
		t.Fatalf("Dir spawn: %v", err)
	}
	if !ws.Exited() || ws.ExitStatus() != 42 {
		t.Fatalf("child wait status = %v, want exit 42 (out=%q)", ws, out)
	}
	if !strings.Contains(out, "wd="+dir) {
		t.Errorf("child wd = %q, want %q (out=%q)", out, dir, out)
	}
}

func TestSpawnDirSetsid(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	out, ws, err := startAndWait(t, exe, &syscall.ProcAttr{
		Dir: dir,
		Sys: &syscall.SysProcAttr{Setsid: true},
	})
	if err != nil {
		t.Fatalf("Dir+Setsid spawn: %v", err)
	}
	if !ws.Exited() || ws.ExitStatus() != 42 {
		t.Fatalf("child wait status = %v, want exit 42 (out=%q)", ws, out)
	}
	if !strings.Contains(out, "wd="+dir) {
		t.Errorf("child wd = %q, want %q (out=%q)", out, dir, out)
	}
	if !strings.Contains(out, "leader") {
		t.Errorf("Dir+Setsid child is not a session leader (out=%q)", out)
	}
}

func TestSpawnBadDir(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = startAndWait(t, exe, &syscall.ProcAttr{Dir: filepath.Join(t.TempDir(), "nonexistent")})
	if err == nil {
		t.Fatal("spawn with nonexistent Dir succeeded, want error")
	}
}

func TestSpawnDirIsFile(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.CreateTemp(t.TempDir(), "afile")
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	_, _, err = startAndWait(t, exe, &syscall.ProcAttr{Dir: f.Name()})
	if err != syscall.ENOTDIR {
		t.Fatalf("spawn with file Dir err = %v, want ENOTDIR", err)
	}
}

// TestSpawnFdPermutation swaps child slots 0 and 3: slot 0 takes a
// high parent descriptor (the pipe read end) while slot 3 takes the
// parent's stdin (descriptor 0). Wiring slot 0 first without lifting
// destroys the source for slot 3.
func TestSpawnFdPermutation(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer pr.Close()
	outr, outw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer outr.Close()
	attr := &syscall.ProcAttr{
		Env:   append(os.Environ(), spawnChildEnv+"=1"),
		Files: []uintptr{pr.Fd(), outw.Fd(), 2, 0},
	}
	pid, _, err := syscall.StartProcess(exe, []string{exe, "-test.run=^TestSpawnChildHelper$"}, attr)
	if err != nil {
		t.Fatal(err)
	}
	outw.Close()
	pw.WriteString("hello-perm")
	pw.Close()
	out, _ := io.ReadAll(outr)
	var ws syscall.WaitStatus
	syscall.Wait4(pid, &ws, 0, nil)
	if !ws.Exited() || ws.ExitStatus() != 42 {
		t.Fatalf("child wait status = %v, want exit 42 (out=%q)", ws, out)
	}
	if !strings.Contains(string(out), "stdin=hello-perm") {
		t.Errorf("child stdin = %q, want hello-perm via permuted slot 0 (out=%q)", out, out)
	}
	if !strings.Contains(string(out), "fd3-open") {
		t.Errorf("child fd3 (original stdin) not open (out=%q)", out)
	}
}

// TestSpawnManyFiles passes 600 descriptors whose sources are all a
// single low descriptor. The old all-lift wiring expanded the child
// table past 1200 slots and crashed inside spawni; the minimal lift
// plus one-shot pre-expansion keeps this spawn's stack flat.
//
// Wide tables take the fork+exec helper (spawnWideFileThreshold in
// exec_hurd.go): glibc spawni intermittently wedges its spawn worker
// on ~1200-slot tables in multi-threaded Go processes (parent spins
// in system time, no child appears), while the fork child's real
// dup2 shuffle handles them directly.
func TestSpawnManyFiles(t *testing.T) {
	var lim syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &lim); err != nil {
		t.Skipf("Getrlimit: %v", err)
	}
	const nfiles = 600
	if lim.Cur < nfiles {
		t.Skipf("soft RLIMIT_NOFILE %d below %d", lim.Cur, nfiles)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	devnull, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer devnull.Close()
	outr, outw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer outr.Close()
	files := make([]uintptr, nfiles)
	for i := range files {
		files[i] = devnull.Fd()
	}
	files[0], files[1], files[2] = devnull.Fd(), outw.Fd(), 2
	attr := &syscall.ProcAttr{
		Env:   append(os.Environ(), spawnChildEnv+"=manyfd"),
		Files: files,
	}
	pid, _, err := syscall.StartProcess(exe, []string{exe, "-test.run=^TestSpawnChildHelper$"}, attr)
	if err != nil {
		t.Fatalf("600-file spawn: %v", err)
	}
	outw.Close()
	out, _ := io.ReadAll(outr)
	var ws syscall.WaitStatus
	syscall.Wait4(pid, &ws, 0, nil)
	if !ws.Exited() || ws.ExitStatus() != 42 {
		t.Fatalf("child wait status = %v, want exit 42 (out=%q)", ws, out)
	}
}

func TestMknodFifoAndRegular(t *testing.T) {
	dir := t.TempDir()

	fifo := filepath.Join(dir, "fifo")
	if err := syscall.Mknod(fifo, syscall.S_IFIFO|0o644, 0); err != nil {
		t.Fatalf("Mknod FIFO: %v", err)
	}
	info, err := os.Stat(fifo)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeNamedPipe == 0 {
		t.Errorf("fifo mode = %v, want named pipe", info.Mode())
	}
	if err := syscall.Mknod(fifo, syscall.S_IFIFO|0o644, 0); err != syscall.EEXIST {
		t.Errorf("second Mknod on existing fifo err = %v, want EEXIST", err)
	}

	reg := filepath.Join(dir, "reg")
	if err := syscall.Mknod(reg, syscall.S_IFREG|0o644, 0); err != nil {
		t.Fatalf("Mknod regular: %v", err)
	}
	info, err = os.Stat(reg)
	if err != nil {
		t.Fatal(err)
	}
	if !info.Mode().IsRegular() {
		t.Errorf("regular mode = %v, want regular file", info.Mode())
	}
}

// TestSpawnNoctty checks that a Noctty spawn succeeds (it previously
// failed with ENOSYS on the posix_spawn path) and the child runs.
func TestSpawnNoctty(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	out, ws, err := startAndWait(t, exe, &syscall.ProcAttr{
		Sys: &syscall.SysProcAttr{Noctty: true},
	})
	if err != nil {
		t.Fatalf("Noctty spawn: %v", err)
	}
	if !ws.Exited() || ws.ExitStatus() != 42 {
		t.Fatalf("child wait status = %v, want exit 42 (out=%q)", ws, out)
	}
}
