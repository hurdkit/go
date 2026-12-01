// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build hurd

package pprof

import (
	"errors"
	"os"
	"runtime"
)

// readMapping adds a mapping entry for the text region of the running
// process.
//
// Hurd's /proc/self/maps names the memory objects backing the mappings
// instead of the files they are mapped from, so the mappings it lists
// cannot be used to find the executable. The text region of the main
// executable is located through /proc/self/exe and the address space of
// the process instead.
func (b *profileBuilder) readMapping() {
	start, end, exe, buildID, err := readMainModuleMapping()
	if err != nil {
		// pprof expects a map entry, so fake one.
		b.addMappingEntry(0, 0, 0, "", "", true)
		return
	}
	b.addMapping(start, end, 0, exe, buildID)
}

// readMainModuleMapping returns the address range of the text segment of
// the main executable, the path of the executable and its build ID.
func readMainModuleMapping() (start, end uint64, exe, buildID string, err error) {
	exe, err = os.Readlink("/proc/self/exe")
	if err != nil {
		return 0, 0, "", "", err
	}
	pc, err := callerPC()
	if err != nil {
		return 0, 0, "", "", err
	}
	data, err := os.ReadFile("/proc/self/maps")
	if err != nil {
		return 0, 0, "", "", err
	}
	found := false
	parseProcSelfMaps(data, func(lo, hi, offset uint64, file, id string) {
		if !found && lo <= pc && pc < hi {
			start, end = lo, hi
			found = true
		}
	})
	if !found {
		return 0, 0, "", "", errors.New("text segment of the main executable not found")
	}
	buildID, _ = elfBuildID(exe)
	return start, end, exe, buildID, nil
}

// callerPC returns the address of the code calling it. That code belongs
// to the main executable.
func callerPC() (uint64, error) {
	var pcs [1]uintptr
	if n := runtime.Callers(1, pcs[:]); n != 1 {
		return 0, errors.New("cannot determine the address of the caller")
	}
	return uint64(pcs[0]), nil
}
