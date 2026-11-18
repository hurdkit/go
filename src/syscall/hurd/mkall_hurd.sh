#!/bin/sh
# Regenerate everything the syscall package's GNU/Hurd backend derives
# from the cross toolchain headers: ztypes, zerrors, and the libc helper
# system object.
#
# Run from src/syscall with the tree's go and the cross toolchain:
#
#   export GOROOT=$HOME/src/golang-hurd/go
#   export PATH=$GOROOT/bin:$PATH
#   export GOOS=hurd GOARCH=amd64
#   export CC=$HOME/opt/x86_64-gnu/bin/x86_64-gnu-gcc
#   sh hurd/mkall_hurd.sh
#
# The signal string table in mkerrors_hurd.sh was captured once from the
# guest (strsignal on the Hurd libc); the values are POSIX-stable, so it
# does not need a VM round-trip on every regeneration. See
# stuff/GOHURD.md section 4.3.
set -e

sh hurd/mktypes_hurd.sh
sh hurd/mkerrors_hurd.sh
sh hurd/mksyso.sh
