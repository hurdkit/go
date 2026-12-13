#!/bin/sh
# Generate zerrors_hurd_amd64.go for the syscall package on GNU/Hurd.
#
# Upstream mkerrors.sh cannot be reused as-is: its include lists and awk
# filters are Linux/BSD-shaped, and its strerror/strsignal table step
# compiles and RUNS a C program, which the host cannot do for a Hurd
# target. This variant:
#
#   - pulls constants from the cross toolchain headers with
#     "gcc -E -dM" (preprocessor only, host-runnable), keeping only
#     names the headers actually define and dropping the ones cgo
#     -godefs cannot fold (ioctl macros whose _IOR expansion names
#     types from headers we do not include);
#   - takes the errno table from the canonical enum in glibc-hurd's
#     sysdeps/mach/hurd/bits/errno.h, whose comments carry the strerror
#     text (verified to match the guest's strerror output); Hurd errno
#     values are Mach-style (0x40000000 | index), so the Go table is a
#     map, not the array the other Unix ports use;
#   - keeps #define aliases that resolve to an errno value (EWOULDBLOCK
#     = EAGAIN) and excludes the other E-prefixed error domains
#     (EKERN_*, EMACH_*, EMIG_*, ED_*), which are not errnos;
#   - embeds the strsignal table captured once from the guest (the
#     strings are the stable POSIX ones; values come from <signal.h>).
#
# Run from src/syscall with the tree's go and the cross toolchain:
#
#   export GOROOT=$HOME/src/golang-hurd/go
#   export PATH=$GOROOT/bin:$PATH
#   export GOOS=hurd GOARCH=amd64
#   export CC=$HOME/opt/x86_64-gnu/bin/x86_64-gnu-gcc
#   sh hurd/mkerrors_hurd.sh
#
# ERRNO_H overrides the glibc source path of the errno enum.
set -e

CC=${CC:-x86_64-gnu-gcc}
ERRNO_H=${ERRNO_H:-$HOME/src/hurdkit-2/3p/glibc/sysdeps/mach/hurd/bits/errno.h}
OUT=zerrors_hurd_amd64.go

includes_Hurd='
#include <sys/types.h>
#include <sys/file.h>
#include <fcntl.h>
#include <dirent.h>
#include <sys/socket.h>
#include <netinet/in.h>
#include <netinet/ip.h>
#include <netinet/ip6.h>
#include <netinet/tcp.h>
#include <errno.h>
#include <sys/signal.h>
#include <signal.h>
#include <sys/resource.h>
#include <sys/mman.h>
#include <sys/wait.h>
#include <termios.h>
#include <sys/ioctl.h>
#include <poll.h>
#include <net/route.h>
#include <net/if_arp.h>
'

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# All macro names the headers actually define.
echo "$includes_Hurd" | $CC -x c - -E -dM 2>/dev/null |
	awk '$1=="#define" && $3 != "" && $2 !~ /\(/ {print $2}' | sort -u > $work/macros.txt

# Const names the upstream awk filter wants (kept broad so the set is
# upstream-shaped), then cut to what exists on Hurd.
echo "$includes_Hurd" | $CC -x c - -E -dM 2>/dev/null |
	awk '
		$1 != "#define" || $2 ~ /\(/ || $3 == "" {next}
		$2 ~ /^E([ABCD]X|[BIS]P|[SD]I|S|FL)$/ {next}
		$2 ~ /^(SIGEV_|SIGSTKSZ|SIGRT(MIN|MAX))/ {next}
		$2 ~ /^(SCM_SRCRT)$/ {next}
		$2 ~ /^(MAP_FAILED)$/ {next}
		$2 ~ /^CLONE_[A-Z_]+/ {next}
		$2 ~ /^ELF_.*$/ {next}
		$2 !~ "NLA_TYPE_MASK" &&
		$2 ~ /^E[A-Z0-9_]+$/ ||
		$2 ~ /^B[0-9_]+$/ ||
		$2 ~ /^V[A-Z0-9]+$/ ||
		$2 ~ /^CS[A-Z0-9]/ ||
		$2 ~ /^I(SIG|CANON|CRNL|EXTEN|MAXBEL|STRIP|UTF8)$/ ||
		$2 ~ /^IGN/ ||
		$2 ~ /^IX(ON|ANY|OFF)$/ ||
		$2 ~ /^IN(LCR|PCK)$/ ||
		$2 ~ /(^FLU?SH)|(FLU?SH$)/ ||
		$2 ~ /^C(LOCAL|READ)$/ ||
		$2 == "BRKINT" ||
		$2 == "HUPCL" ||
		$2 == "PENDIN" ||
		$2 == "TOSTOP" ||
		$2 ~ /^PAR/ ||
		$2 ~ /^SIG[^_]/ ||
		$2 ~ /^O[CNPFP][A-Z]+[^_][A-Z]+$/ ||
		$2 ~ /^IN_/ ||
		$2 ~ /^LOCK_(SH|EX|NB|UN)$/ ||
		$2 ~ /^(AF|SOCK|SO|SOL|IPPROTO|IP|IPV6|ICMP6|TCP|EVFILT|NOTE|EV|SHUT|PROT|MAP|PACKET|MSG|SCM|MCL|DT|MADV|PR)_/ ||
		$2 == "ICMPV6_FILTER" ||
		$2 == "SOMAXCONN" ||
		$2 == "NAME_MAX" ||
		$2 == "IFNAMSIZ" ||
		$2 ~ /^CTL_(MAXNAME|NET|QUERY)$/ ||
		$2 ~ /^SYSCTL_VERS/ ||
		$2 ~ /^(MS|MNT)_/ ||
		$2 ~ /^TUN(SET|GET|ATTACH|DETACH)/ ||
		$2 ~ /^(O|F|FD|NAME|S|PTRACE|PT)_/ ||
		$2 !~ "NLA_TYPE_MASK" &&
		$2 ~ /^(NETLINK|NLM|NLMSG|NLA|IFA|IFAN|RT|RTCF|RTN|RTPROT|RTNH|ARPHRD|ETH_P)_/ ||
		$2 ~ /^SIOC/ ||
		$2 ~ /^TIOC/ ||
		$2 !~ "RTF_BITS" &&
		$2 ~ /^(IFF|IFT|NET_RT|RTM|RTF|RTV|RTA|RTAX)_/ ||
		$2 ~ /^BIOC/ ||
		$2 ~ /^RUSAGE_(SELF|CHILDREN|THREAD)/ ||
		$2 ~ /^RLIMIT_(AS|CORE|CPU|DATA|FSIZE|NOFILE|STACK)|RLIM_INFINITY/ ||
		$2 ~ /^PRIO_(PROCESS|PGRP|USER)/ ||
		$2 !~ /^(BPF_TIMEVAL)$/ &&
		$2 ~ /^(BPF|DLT)_/ ||
		$2 !~ "WMESGLEN" &&
		$2 ~ /^W[A-Z0-9]+$/ {print $2}
	' | sort -u > $work/want.txt

comm -12 $work/want.txt $work/macros.txt | sort > $work/have.txt

{
	echo package syscall
	echo
	echo '/*'
	echo "$includes_Hurd"
	echo '*/'
	echo 'import "C"'
	echo
	echo 'const ('
	awk '{print "\t" $1 " = C." $1}' $work/have.txt | sort
	echo ')'
} > $work/_const.go

# cgo -godefs cannot fold _IOR/_IOW macros that name types from headers
# we do not include; drop them until the call succeeds.
for i in $(seq 1 30); do
	errs=$(go tool cgo -godefs -- $work/_const.go 2>&1 >/dev/null |
		grep -oE "could not determine what C\.[A-Za-z0-9_]+" | sed 's/.*C\.//' | sort -u)
	[ -z "$errs" ] && break
	for n in $errs; do awk -v n="$n" '$0 != "\t" n " = C." n' $work/_const.go > $work/_tmp.go && mv $work/_tmp.go $work/_const.go; done
done
go tool cgo -godefs -- $work/_const.go > $work/_error.out

# Canonical errno enum: name, value, strerror comment.
awk '
BEGIN { inenum = 0 }
/enum __error_t_codes/ { inenum = 1; next }
inenum && /^\}/ { inenum = 0 }
inenum {
	line = $0
	sub(/^[ \t]+/, "", line)
	if (line ~ /^#/ || line ~ /^\*/ || line ~ /^\/\*/ || line == "") next
	comment = ""
	if (match(line, /\/\*.*\*\//)) { comment = substr(line, RSTART+2, RLENGTH-4); line = substr(line, 1, RSTART-1) }
	sub(/,[ \t]*$/, "", line)
	n = split(line, a, /[ \t]*=[ \t]*/)
	name = a[1]; val = a[2]
	gsub(/[ \t]+$/, "", name); gsub(/^[ \t]+/, "", val)
	if (name == "" || val == "") next
	c = comment
	if (c != "") {
		first = substr(c, 1, 1); rest = substr(c, 2)
		if (first >= "A" && first <= "Z") first = tolower(first)
		c = first rest
	}
	print name "\t" val "\t" c
}
' "$ERRNO_H" > $work/enum.tsv

# Errors: enum members plus aliases whose value is an enum value.
awk -F'\t' '$2 ~ /^0x400000/ && $1 != "ESUCCESS" {print $1 "\t" $2}' $work/enum.tsv | sort > $work/e_base.txt
cut -f2 $work/e_base.txt | sort -u > $work/e_vals.txt
awk -F'\t' '$2 ~ /^E[A-Z0-9_]+$/ && $2 !~ /^(ED_|EKERN_|EMACH_|EMIG_)/ { v = $NF; sub(/^= /, "", v); print $2 "\t" v }' $work/_error.out | sort -u > $work/e_alias_raw.txt
awk -F'\t' 'NR==FNR {m[$1]=1; v[$2]=1; next} !($1 in m) && ($2 in v)' $work/e_base.txt $work/e_alias_raw.txt > $work/e_alias.txt
cat $work/e_base.txt $work/e_alias.txt | sort > $work/e_all.txt

# ENOATTR has no header definition on Hurd glibc (the errno enum defines
# ENODATA only), but POSIX and the other Unix ports expose ENOATTR as the
# "attribute not found" errno and generic code (x/sys/unix xattr helpers,
# os.Root) refers to it by name. Alias it to ENODATA's value so the
# generated table matches the hand-added line in zerrors_hurd_amd64.go;
# without this step regeneration silently drops the constant.
if ! grep -q '^ENOATTR	' $work/e_all.txt; then
	awk -F'\t' '$1 == "ENODATA" {print "ENOATTR\t" $2}' $work/e_all.txt >> $work/e_all.txt
	sort -o $work/e_all.txt $work/e_all.txt
fi

{
	echo '// mkerrors.sh (Hurd variant; see hurd/mkerrors_hurd.sh)'
	echo '// Code generated by the command above; DO NOT EDIT.'
	echo
	echo '// Code generated by cmd/cgo -godefs; DO NOT EDIT.'
	echo '// cgo -godefs -- _const.go'
	echo
	echo 'package syscall'
	echo
	echo 'const ('
	awk '/^\t/ && $1 !~ /^E[A-Z0-9_]*$/ && $1 !~ /^SIG[A-Z0-9]*$/ {print}' $work/_error.out
	echo ')'
	echo
	echo '// Errors'
	echo 'const ('
	awk -F'\t' '{printf "\t%s = Errno(%s)\n", $1, $2}' $work/e_all.txt
	echo ')'
	echo
	echo '// Signals'
	echo 'const ('
	awk -F'\t' '$2 ~ /^SIG[A-Z0-9]*$/ { v = $NF; sub(/^= /, "", v); printf "\t%s = Signal(%s)\n", $2, v }' $work/_error.out
	echo ')'
	echo
	echo '// Error table. Hurd errno values are Mach-style (0x40000000 | index),'
	echo '// so they cannot index an array; a map keyed by the raw value is used'
	echo '// instead (see errnostr in syscall_hurd.go).'
	echo 'var errors = map[Errno]string{'
	awk -F'\t' '$2 ~ /^0x400000/ && $1 != "ESUCCESS" {
  s = $3; sub(/^[ \t]+/, "", s); sub(/[ \t]+$/, "", s);
  first = substr(s, 1, 1); rest = substr(s, 2);
  if (first >= "A" && first <= "Z") first = tolower(first);
  printf "\tErrno(%s): \"%s\",\n", $2, first rest
}' $work/enum.tsv
	echo '}'
	echo
	echo '// Signal table'
	echo 'var signals = [...]string{'
	cat <<'SIGTABLE'
	1:  "hangup",
	2:  "interrupt",
	3:  "quit",
	4:  "illegal instruction",
	5:  "trace/breakpoint trap",
	6:  "aborted",
	7:  "EMT trap",
	8:  "floating point exception",
	9:  "killed",
	10: "bus error",
	11: "segmentation fault",
	12: "bad system call",
	13: "broken pipe",
	14: "alarm clock",
	15: "terminated",
	16: "urgent I/O condition",
	17: "stopped (signal)",
	18: "stopped",
	19: "continued",
	20: "child exited",
	21: "stopped (tty input)",
	22: "stopped (tty output)",
	23: "I/O possible",
	24: "CPU time limit exceeded",
	25: "file size limit exceeded",
	26: "virtual timer expired",
	27: "profiling timer expired",
	28: "window changed",
	29: "information request",
	30: "user defined signal 1",
	31: "user defined signal 2",
	32: "resource lost",
SIGTABLE
	echo '}'
} > $OUT

gofmt -w $OUT
echo "wrote $OUT: $(grep -c . $OUT) lines"
