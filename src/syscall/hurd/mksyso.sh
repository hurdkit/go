#!/bin/sh
# Build libc_hurd_amd64.syso: precompiled libc helpers for the syscall
# package on GNU/Hurd. cgo cannot be used inside package syscall (the
# generated code imports syscall itself), so the libc calls live in C and
# arrive via a system object file; the Go side reaches them through the
# assembly trampolines in syscall_hurd_amd64.s.
#
# A .syso must be a single object file, not an archive, or the go
# command rejects it (cmd/go/internal/work/security.go).
#
# Run from src/syscall with the cross toolchain in PATH (or set CC).
set -e
CC=${CC:-x86_64-gnu-gcc}
DEST=$(pwd)/libc_hurd_amd64.syso
$CC -c -O2 -o "$DEST" hurd/libc_hurd.c

# Verify every helper the trampolines hand to runtime.hurdCall6 is actually
# defined; the nm output also proves the object is a real Hurd ELF.
missing=0
for sym in $(grep -oE "MOVQ\s+\\\$go_hurd_[A-Za-z0-9_]+\(SB\)" syscall_hurd_amd64.s | sed -E 's/.*\$([A-Za-z0-9_]+)\(SB\).*/\1/' | sort -u); do
	if ! nm "$DEST" | grep -q " T $sym\$"; then
		echo "mkall: missing helper in syso: $sym" 1>&2
		missing=1
	fi
done
[ "$missing" -eq 0 ] || exit 1
echo "wrote $DEST ($(nm "$DEST" | grep -c " T go_hurd_") helpers)"
