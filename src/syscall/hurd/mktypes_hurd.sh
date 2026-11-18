#!/bin/sh
# Generate ztypes_hurd_amd64.go for the syscall package on GNU/Hurd,
# from types_hurd.go (the cgo -godefs input).
#
# Upstream mkall.sh runs "GOARCH=$GOARCH go tool cgo -godefs types_$GOOS.go
# | go run mkpost.go"; mkpost.go's per-arch rewrites do not apply to Hurd,
# so this is gofmt plus the header line mkpost would append.
#
# Run from src/syscall with the tree's go and the cross toolchain (same
# env as hurd/mkerrors_hurd.sh).
set -e

CC=${CC:-x86_64-gnu-gcc}
OUT=ztypes_hurd_amd64.go

go tool cgo -godefs types_hurd.go > $OUT.raw
gofmt < $OUT.raw | sed 's|^// cgo -godefs types_hurd.go$|// cgo -godefs types_hurd.go \| go run mkpost.go|' > $OUT
rm -f $OUT.raw
echo "wrote $OUT: $(grep -c . $OUT) lines"
