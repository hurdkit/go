// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build hurd

package syscall_test

import (
	"io"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// TestStartProcessRelativePath checks that a process started with a relative
// program path records the path of the program it runs, also when it starts
// in another directory.
func TestStartProcessRelativePath(t *testing.T) {
	const envVar = "GO_HURD_SYSCALL_TEST_PRINT_EXE"
	const testName = "TestStartProcessRelativePath"
	if os.Getenv(envVar) == "1" {
		path, err := os.Readlink("/proc/self/exe")
		if err != nil {
			os.Exit(1)
		}
		os.Stdout.WriteString(path)
		os.Exit(0)
	}

	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// Start the program from a directory in which its path is relative.
	dir := filepath.Dir(filepath.Dir(exe))
	rel, err := filepath.Rel(dir, exe)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.IsAbs(rel) {
		t.Fatalf("program path %q is not relative", rel)
	}

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	attr := &syscall.ProcAttr{
		Dir:   dir,
		Env:   append(os.Environ(), envVar+"=1"),
		Files: []uintptr{0, w.Fd(), 2},
	}
	pid, _, err := syscall.StartProcess(rel, []string{rel, "-test.run=^" + testName + "$"}, attr)
	w.Close()
	if err != nil {
		t.Fatal(err)
	}
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	var status syscall.WaitStatus
	if _, err := syscall.Wait4(pid, &status, 0, nil); err != nil {
		t.Fatal(err)
	}
	if !status.Exited() || status.ExitStatus() != 0 {
		t.Fatalf("child did not exit normally: %v", status)
	}
	if got := string(out); got != exe {
		// The recorded path may name the program through another path
		// that leads to the same file.
		gotInfo, err := os.Stat(got)
		if err != nil {
			t.Fatalf("child recorded the path %q: %v", got, err)
		}
		exeInfo, err := os.Stat(exe)
		if err != nil {
			t.Fatal(err)
		}
		if !os.SameFile(gotInfo, exeInfo) {
			t.Errorf("child recorded the path %q, want %q", got, exe)
		}
	}
}
