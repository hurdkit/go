// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build hurd

package syscall_test

import (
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
