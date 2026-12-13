// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build hurd

package syscall_test

import (
	"os"
	"syscall"
	"testing"
)

func TestWaitStatusExitStatus(t *testing.T) {
	tests := []struct {
		status syscall.WaitStatus
		want   int
	}{
		{syscall.WaitStatus(0), 0},
		{syscall.WaitStatus(0x100), 1},
		{syscall.WaitStatus(0xff00), 255},
		{syscall.WaitStatus(9), -1},    // killed by a signal
		{syscall.WaitStatus(0x7f), -1}, // stopped
	}
	for _, tt := range tests {
		if got := tt.status.ExitStatus(); got != tt.want {
			t.Errorf("WaitStatus(%#x).ExitStatus() = %d, want %d", uint32(tt.status), got, tt.want)
		}
	}
}

func TestPipe2Flags(t *testing.T) {
	var p [2]int
	if err := syscall.Pipe2(p[:], syscall.O_CLOEXEC|syscall.O_NONBLOCK); err != nil {
		t.Fatalf("Pipe2: %v", err)
	}
	defer syscall.Close(p[0])
	defer syscall.Close(p[1])
	if _, err := syscall.Write(p[1], []byte("x")); err != nil {
		t.Fatalf("Write: %v", err)
	}
	buf := make([]byte, 1)
	if _, err := syscall.Read(p[0], buf); err != nil {
		t.Fatalf("Read: %v", err)
	}
	if buf[0] != 'x' {
		t.Errorf("read %q, want x", buf[0])
	}
	if err := syscall.Pipe2(p[:1], 0); err != syscall.EINVAL {
		t.Errorf("Pipe2 len 1 err = %v, want EINVAL", err)
	}
}

func TestAccept4Flags(t *testing.T) {
	path := t.TempDir() + "/sock"
	fd, err := syscall.Socket(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err != nil {
		t.Skipf("unix socket unavailable: %v", err)
	}
	defer syscall.Close(fd)
	if err := syscall.Bind(fd, &syscall.SockaddrUnix{Name: path}); err != nil {
		t.Fatalf("Bind: %v", err)
	}
	if err := syscall.Listen(fd, 1); err != nil {
		t.Fatalf("Listen: %v", err)
	}
	cfd, err := syscall.Socket(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.Close(cfd)
	if err := syscall.Connect(cfd, &syscall.SockaddrUnix{Name: path}); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	nfd, _, err := syscall.Accept4(fd, syscall.SOCK_NONBLOCK|syscall.SOCK_CLOEXEC)
	if err != nil {
		t.Fatalf("Accept4: %v", err)
	}
	defer syscall.Close(nfd)
	if nfd < 0 {
		t.Fatalf("Accept4 nfd = %d", nfd)
	}
}

func TestGetdirentries(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a", "b", "c"} {
		f, err := os.Create(dir + "/" + name)
		if err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
	fd, err := syscall.Open(dir, syscall.O_RDONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.Close(fd)
	var base uintptr
	buf := make([]byte, 8192)
	n, err := syscall.Getdirentries(fd, buf, &base)
	if err != nil {
		t.Fatalf("Getdirentries: %v", err)
	}
	if n == 0 {
		t.Fatal("Getdirentries returned 0 bytes")
	}
	found := map[string]bool{}
	rest := buf[:n]
	for len(rest) > 0 {
		// BSD dirent: ino(8) reclen(2) type(1) namlen(1) name...
		if len(rest) < 12 {
			break
		}
		reclen := int(rest[8]) | int(rest[9])<<8
		if reclen <= 0 || reclen > len(rest) {
			t.Fatalf("bad reclen %d (n=%d)", reclen, n)
		}
		namlen := int(rest[11])
		name := string(rest[12 : 12+namlen])
		found[name] = true
		rest = rest[reclen:]
	}
	for _, want := range []string{"a", "b", "c"} {
		if !found[want] {
			t.Errorf("entry %q not found in %v", want, found)
		}
	}
	// Exhausted stream returns 0.
	n, err = syscall.Getdirentries(fd, buf, &base)
	if err != nil {
		t.Fatalf("Getdirentries resume: %v", err)
	}
	if n != 0 {
		t.Errorf("exhausted Getdirentries n = %d, want 0", n)
	}
}

func TestSyscallFamilyENOSYS(t *testing.T) {
	if _, _, err := syscall.Syscall(0, 0, 0, 0); err != syscall.ENOSYS {
		t.Errorf("Syscall err = %v, want ENOSYS", err)
	}
	if _, _, err := syscall.Syscall6(0, 0, 0, 0, 0, 0, 0); err != syscall.ENOSYS {
		t.Errorf("Syscall6 err = %v, want ENOSYS", err)
	}
	if _, _, err := syscall.RawSyscall(0, 0, 0, 0); err != syscall.ENOSYS {
		t.Errorf("RawSyscall err = %v, want ENOSYS", err)
	}
	if _, _, err := syscall.RawSyscall6(0, 0, 0, 0, 0, 0, 0); err != syscall.ENOSYS {
		t.Errorf("RawSyscall6 err = %v, want ENOSYS", err)
	}
}
