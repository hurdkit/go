// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build ignore

/*
Input to cgo -godefs.  See also mkerrors.sh and mkall.sh
*/

// +godefs map struct_in_addr [4]byte /* in_addr */
// +godefs map struct_in6_addr [16]byte /* in6_addr */

package syscall

/*
#include <dirent.h>
#include <fcntl.h>
#include <net/if.h>
#include <netinet/in.h>
#include <netinet/ip.h>
#include <netinet/icmp6.h>
#include <netinet/tcp.h>
#include <poll.h>
#include <signal.h>
#include <stdio.h>
#include <termios.h>
#include <time.h>
#include <unistd.h>
#include <sys/ioctl.h>
#include <sys/mman.h>
#include <sys/resource.h>
#include <sys/select.h>
#include <sys/socket.h>
#include <sys/stat.h>
#include <sys/statfs.h>
#include <sys/time.h>
#include <sys/types.h>
#include <sys/uio.h>
#include <sys/un.h>
#include <sys/utsname.h>
#include <sys/wait.h>

enum {
	sizeofPtr = sizeof(void*),
};

union sockaddr_all {
	struct sockaddr s1;	// this one gets used for fields
	struct sockaddr_in s2;	// these pad it out
	struct sockaddr_in6 s3;
	struct sockaddr_un s4;
};

struct sockaddr_any {
	struct sockaddr addr;
	char pad[sizeof(union sockaddr_all) - sizeof(struct sockaddr)];
};
*/
import "C"

// Machine characteristics; for internal use.

const (
	sizeofPtr      = C.sizeofPtr
	sizeofShort    = C.sizeof_short
	sizeofInt      = C.sizeof_int
	sizeofLong     = C.sizeof_long
	sizeofLongLong = C.sizeof_longlong
)

// Directories

type Dirent C.struct_dirent

const (
	sizeofDirent = C.sizeof_struct_dirent
)

// Basic types

type Timeval C.struct_timeval
type Timespec C.struct_timespec
type Timezone C.struct_timezone

// File system

type Stat_t C.struct_stat
type Statfs_t C.struct_statfs
type Flock_t C.struct_flock

const (
	sizeofStat_t   = C.sizeof_struct_stat
	SizeofStat     = C.sizeof_struct_stat
	sizeofStatfs_t = C.sizeof_struct_statfs
	SizeofStatfs   = C.sizeof_struct_statfs
)

// Sockets

const (
	SizeofSockaddrInet4 = C.sizeof_struct_sockaddr_in
	SizeofSockaddrInet6 = C.sizeof_struct_sockaddr_in6
	SizeofSockaddrAny   = C.sizeof_struct_sockaddr_any
	SizeofSockaddrUnix  = C.sizeof_struct_sockaddr_un
	SizeofSockaddr      = C.sizeof_struct_sockaddr
	SizeofLinger        = C.sizeof_struct_linger
)

type RawSockaddrInet4 C.struct_sockaddr_in
type RawSockaddrInet6 C.struct_sockaddr_in6
type RawSockaddrUnix C.struct_sockaddr_un
type RawSockaddr C.struct_sockaddr
type RawSockaddrAny C.struct_sockaddr_any
type Linger C.struct_linger
type Iovec C.struct_iovec
type IPMreq C.struct_ip_mreq
type IPv6Mreq C.struct_ipv6_mreq
type ICMPv6Filter C.struct_icmp6_filter
type Ifreq C.struct_ifreq
type Ifconf C.struct_ifconf
type Cmsghdr C.struct_cmsghdr

const (
	SizeofCmsghdr = C.sizeof_struct_cmsghdr
)

type Msghdr C.struct_msghdr
type _Socklen C.socklen_t

// Poll

type PollFd C.struct_pollfd

const (
	SizeofPollFd       = C.sizeof_struct_pollfd
	SizeofIPMreq       = C.sizeof_struct_ip_mreq
	SizeofIPv6Mreq     = C.sizeof_struct_ipv6_mreq
	SizeofICMPv6Filter = C.sizeof_struct_icmp6_filter
)

// Resources

type Rlimit C.struct_rlimit
type Rusage C.struct_rusage

const (
	SizeofRlimit = C.sizeof_struct_rlimit
	SizeofRusage = C.sizeof_struct_rusage
)

// Terminal handling

type Termios C.struct_termios
type Winsize C.struct_winsize

// Select

type FdSet C.fd_set

// Utsname

type Utsname C.struct_utsname
