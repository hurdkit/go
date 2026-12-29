// Helpers for the syscall package on GNU/Hurd.
//
// The Hurd has no raw syscall interface: POSIX is implemented by libc on
// top of Mach IPC, so these wrappers call libc like any other C program.
// Each returns the plain result on success, or -errno on failure; the Go
// side turns negative results back into Errno. The C helper form is used
// because cgo cannot live in package syscall itself: the code cgo
// generates imports syscall, so import "C" here would create a cycle.

#include <dirent.h>
#include <errno.h>
#include <fcntl.h>
#include <grp.h>
/* getproc() and __proc_pid2task come from the Hurd-specific libc pieces
   (hurd/ and libhurduser).  The prefix's installed headers are
   self-consistent (unlike the 3p source tree's include directory), and
   the static libc.a group already pulls in libhurduser.a. */
#include <hurd.h>
#include <mach.h>
#include <pthread.h>
#include <signal.h>
#include <stddef.h>
#include <stdio.h>
#include <stdlib.h>
#include <spawn.h>
#include <sys/file.h>
#include <sys/ioctl.h>
#include <sys/mman.h>
#include <sys/resource.h>
#include <sys/random.h>
#include <sys/sendfile.h>
#include <sys/socket.h>
#include <sys/stat.h>
#include <sys/time.h>
#include <sys/types.h>
#include <sys/uio.h>
#include <sys/un.h>
#include <sys/utsname.h>
#include <sys/wait.h>
#include <termios.h>
#include <time.h>
#include <unistd.h>
#include <utime.h>

/* unistd.h on Hurd does not declare dup3 without a feature macro; the
   prototype is stable, so declare it directly. <sys/socket.h> guards
   accept4 (and unistd.h pipe2) the same way; declare both directly for
   the same reason (keeping the C file's feature level identical to
   types_hurd.go's matters more than the macros). */
extern int dup3(int, int, int);
extern int accept4(int, struct sockaddr *, socklen_t *, int);
extern int pipe2(int *, int);

/* POSIX_SPAWN_SETSID is guarded by __USE_GNU in <spawn.h>; the value is
   taken from the installed header so the feature macro is not needed
   here (keeping the C file's feature level identical to types_hurd.go's
   matters more than one literal). */
#define GO_HURD_POSIX_SPAWN_SETSID 0x80

/* The syscall expression must be evaluated exactly once. The original
   ternary form, ((r) == -1 ? -(long) errno : (long) (r)), evaluated the
   syscall twice on success: once for the -1 test and once for the result,
   so every write(), read() and pipe() through these wrappers executed
   twice (observed as doubled program output). Routing through a helper
   pins single evaluation while keeping the -errno convention. */
static inline long hurd_result(long r) {
	return r == -1 ? -(long) errno : r;
}

#define HURD_ERR(r) (hurd_result(r))

/* Unlike most libc calls, posix_spawn and its attribute helpers return the
   error number directly instead of setting errno and returning -1. Hurd
   errno values are positive Mach-style codes, so they can be returned to Go
   unchanged after negation. Some Hurd spawn paths can still produce a
   negative sentinel, so fall back to errno and then EIO to preserve the
   -errno convention used by every helper in this file. */
static inline long hurd_spawn_error(int r) {
	if (r > 0) return r;
	if (errno > 0) return errno;
	return EIO;
}

/* Whole-path lookups ride in dir_lookup's inline string_t (1024 bytes on
   Hurd, hurd/hurd_types.h), so libc silently truncates any longer path
   and mis-resolves it: ENOENT when the cut lands mid-component, or a
   match against a different directory whose name shares the truncated
   prefix.  The *at() family sends one component per RPC and has no such
   limit, so resolve all but the final tail component-by-component here
   and let the caller finish with an *at call on (dirfd, tail).

   On success *dirfd_out is a directory fd covering *tail_out (a pointer
   into path) and *owned_out tells the caller to close it; when the path
   is short enough the fd is STARTFD itself and nothing needs closing.
   Magic double-slash prefixes cannot be walked component-wise (the
   second slash names a translator above the root) and fail with EINVAL.
   A tail that still exceeds the limit is a single over-long component
   that no dir_lookup can carry: fail with ENAMETOOLONG. */
#define GO_HURD_LOOKUP_MAX 1023

static int go_hurd_split_path(int startfd, const char *path, int *dirfd_out,
			      const char **tail_out, int *owned_out) {
	int fd = startfd, owned = 0;
	const char *p = path;

	*dirfd_out = startfd;
	*tail_out = path;
	*owned_out = 0;
	if (strlen(path) <= GO_HURD_LOOKUP_MAX)
		return 0;
	if (path[0] == '/' && path[1] == '/') {
		errno = EINVAL;
		return -1;
	}
	if (path[0] == '/') {
		fd = open("/", O_RDONLY | O_DIRECTORY | O_CLOEXEC);
		if (fd < 0)
			return -1;
		owned = 1;
		p = path;
		while (*p == '/')
			p++;
	} else {
		fd = openat(startfd, ".", O_RDONLY | O_DIRECTORY | O_CLOEXEC, 0);
		if (fd < 0)
			return -1;
		owned = 1;
	}
	while (strlen(p) > GO_HURD_LOOKUP_MAX) {
		const char *slash;
		size_t len;
		char name[1024];
		int nfd, saved;
		while (*p == '/')
			p++;
		if (strlen(p) <= GO_HURD_LOOKUP_MAX)
			break;
		slash = strchr(p, '/');
		if (slash == NULL)
			break;
		len = (size_t) (slash - p);
		if (len > sizeof name - 1) {
			close(fd);
			errno = ENAMETOOLONG;
			return -1;
		}
		memcpy(name, p, len);
		name[len] = 0;
		nfd = openat(fd, name, O_RDONLY | O_DIRECTORY | O_CLOEXEC, 0);
		if (nfd < 0) {
			saved = errno;
			close(fd);
			errno = saved;
			return -1;
		}
		close(fd);
		fd = nfd;
		p = slash;
	}
	while (*p == '/')
		p++;
	if (p[0] == '\0')
		p = ".";
	else if (strlen(p) > GO_HURD_LOOKUP_MAX) {
		close(fd);
		errno = ENAMETOOLONG;
		return -1;
	}
	*dirfd_out = fd;
	*tail_out = p;
	*owned_out = owned;
	return 0;
}

long go_hurd_open(const char *path, int flags, unsigned mode) {
	int dfd, owned;
	const char *tail;
	long r;
	int saved;
	if (go_hurd_split_path(AT_FDCWD, path, &dfd, &tail, &owned) < 0)
		return -(long) errno;
	r = openat(dfd, tail, flags, mode);
	saved = errno;
	if (owned)
		close(dfd);
	errno = saved;
	return HURD_ERR(r);
}

long go_hurd_close(int fd) { return HURD_ERR(close(fd)); }

long go_hurd_read(int fd, void *buf, unsigned long n) {
	return HURD_ERR(read(fd, buf, n));
}

long go_hurd_write(int fd, const void *buf, unsigned long n) {
	return HURD_ERR(write(fd, buf, n));
}

long go_hurd_pread(int fd, void *buf, unsigned long n, long off) {
	return HURD_ERR(pread(fd, buf, n, off));
}

long go_hurd_pwrite(int fd, const void *buf, unsigned long n, long off) {
	return HURD_ERR(pwrite(fd, buf, n, off));
}

long go_hurd_lseek(int fd, long off, int whence) {
	return HURD_ERR(lseek(fd, off, whence));
}

long go_hurd_pipe(int fds[2]) { return HURD_ERR(pipe(fds)); }

long go_hurd_pipe2(int fds[2], int flags) { return HURD_ERR(pipe2(fds, flags)); }

long go_hurd_dup(int fd) { return HURD_ERR(dup(fd)); }

long go_hurd_dup2(int oldfd, int newfd) { return HURD_ERR(dup2(oldfd, newfd)); }

long go_hurd_dup3(int oldfd, int newfd, int flags) {
	return HURD_ERR(dup3(oldfd, newfd, flags));
}

long go_hurd_fcntl(int fd, int cmd, long arg) {
	return HURD_ERR(fcntl(fd, cmd, arg));
}

long go_hurd_fcntl_ptr(int fd, int cmd, void *arg) {
	return HURD_ERR(fcntl(fd, cmd, arg));
}

long go_hurd_flock(int fd, int how) {
	return HURD_ERR(flock(fd, how));
}

long go_hurd_ioctl(int fd, unsigned long req, unsigned long arg) {
	return HURD_ERR(ioctl(fd, req, arg));
}

long go_hurd_fstat(int fd, struct stat *st) { return HURD_ERR(fstat(fd, st)); }

long go_hurd_stat(const char *path, struct stat *st) {
	int dfd, owned;
	const char *tail;
	long r;
	int saved;
	if (go_hurd_split_path(AT_FDCWD, path, &dfd, &tail, &owned) < 0)
		return -(long) errno;
	r = fstatat(dfd, tail, st, 0);
	saved = errno;
	if (owned)
		close(dfd);
	errno = saved;
	return HURD_ERR(r);
}

long go_hurd_lstat(const char *path, struct stat *st) {
	int dfd, owned;
	const char *tail;
	long r;
	int saved;
	if (go_hurd_split_path(AT_FDCWD, path, &dfd, &tail, &owned) < 0)
		return -(long) errno;
	r = fstatat(dfd, tail, st, AT_SYMLINK_NOFOLLOW);
	saved = errno;
	if (owned)
		close(dfd);
	errno = saved;
	return HURD_ERR(r);
}

long go_hurd_fstatat(int dirfd, const char *path, struct stat *st, int flags) {
	int dfd, owned;
	const char *tail;
	long r;
	int saved;
	if (go_hurd_split_path(dirfd, path, &dfd, &tail, &owned) < 0)
		return -(long) errno;
	r = fstatat(dfd, tail, st, flags);
	saved = errno;
	if (owned)
		close(dfd);
	errno = saved;
	return HURD_ERR(r);
}

long go_hurd_rename(const char *oldpath, const char *newpath) {
	int ofd, nfd, oowned, nowned;
	const char *otail, *ntail;
	long r;
	int saved;
	if (go_hurd_split_path(AT_FDCWD, oldpath, &ofd, &otail, &oowned) < 0)
		return -(long) errno;
	if (go_hurd_split_path(AT_FDCWD, newpath, &nfd, &ntail, &nowned) < 0) {
		saved = errno;
		if (oowned)
			close(ofd);
		errno = saved;
		return -(long) errno;
	}
	r = renameat(ofd, otail, nfd, ntail);
	saved = errno;
	if (oowned)
		close(ofd);
	if (nowned)
		close(nfd);
	errno = saved;
	return HURD_ERR(r);
}

long go_hurd_mkdir(const char *path, unsigned mode) {
	int dfd, owned;
	const char *tail;
	long r;
	int saved;
	if (go_hurd_split_path(AT_FDCWD, path, &dfd, &tail, &owned) < 0)
		return -(long) errno;
	r = mkdirat(dfd, tail, mode);
	saved = errno;
	if (owned)
		close(dfd);
	errno = saved;
	return HURD_ERR(r);
}

long go_hurd_mknod(const char *path, unsigned mode, unsigned long dev) {
	return HURD_ERR(mknod(path, mode, (dev_t)dev));
}

long go_hurd_mkfifo(const char *path, unsigned mode) {
	int dfd, owned;
	const char *tail;
	long r;
	int saved;
	if (go_hurd_split_path(AT_FDCWD, path, &dfd, &tail, &owned) < 0)
		return -(long) errno;
	r = mkfifoat(dfd, tail, mode);
	saved = errno;
	if (owned)
		close(dfd);
	errno = saved;
	return HURD_ERR(r);
}

long go_hurd_rmdir(const char *path) {
	int dfd, owned;
	const char *tail;
	long r;
	int saved;
	if (go_hurd_split_path(AT_FDCWD, path, &dfd, &tail, &owned) < 0)
		return -(long) errno;
	r = unlinkat(dfd, tail, AT_REMOVEDIR);
	saved = errno;
	if (owned)
		close(dfd);
	errno = saved;
	return HURD_ERR(r);
}

long go_hurd_unlink(const char *path) {
	int dfd, owned;
	const char *tail;
	long r;
	int saved;
	if (go_hurd_split_path(AT_FDCWD, path, &dfd, &tail, &owned) < 0)
		return -(long) errno;
	r = unlinkat(dfd, tail, 0);
	saved = errno;
	if (owned)
		close(dfd);
	errno = saved;
	return HURD_ERR(r);
}

long go_hurd_link(const char *oldpath, const char *newpath) {
	int ofd, nfd, oowned, nowned;
	const char *otail, *ntail;
	long r;
	int saved;
	if (go_hurd_split_path(AT_FDCWD, oldpath, &ofd, &otail, &oowned) < 0)
		return -(long) errno;
	if (go_hurd_split_path(AT_FDCWD, newpath, &nfd, &ntail, &nowned) < 0) {
		saved = errno;
		if (oowned)
			close(ofd);
		errno = saved;
		return -(long) errno;
	}
	r = linkat(ofd, otail, nfd, ntail, 0);
	saved = errno;
	if (oowned)
		close(ofd);
	if (nowned)
		close(nfd);
	errno = saved;
	return HURD_ERR(r);
}

long go_hurd_symlink(const char *target, const char *linkpath) {
	int dfd, owned;
	const char *tail;
	long r;
	int saved;
	if (go_hurd_split_path(AT_FDCWD, linkpath, &dfd, &tail, &owned) < 0)
		return -(long) errno;
	r = symlinkat(target, dfd, tail);
	saved = errno;
	if (owned)
		close(dfd);
	errno = saved;
	return HURD_ERR(r);
}

long go_hurd_readlink(const char *path, char *buf, unsigned long n) {
	int dfd, owned;
	const char *tail;
	long r;
	int saved;
	if (go_hurd_split_path(AT_FDCWD, path, &dfd, &tail, &owned) < 0)
		return -(long) errno;
	r = readlinkat(dfd, tail, buf, n);
	saved = errno;
	if (owned)
		close(dfd);
	errno = saved;
	return HURD_ERR(r);
}

long go_hurd_chdir(const char *path) {
	int dfd, owned, fd;
	const char *tail;
	long r;
	int saved;
	if (go_hurd_split_path(AT_FDCWD, path, &dfd, &tail, &owned) < 0)
		return -(long) errno;
	fd = openat(dfd, tail, O_RDONLY | O_DIRECTORY | O_CLOEXEC, 0);
	saved = errno;
	if (owned)
		close(dfd);
	if (fd < 0) {
		errno = saved;
		return -(long) errno;
	}
	r = fchdir(fd);
	saved = errno;
	close(fd);
	errno = saved;
	return HURD_ERR(r);
}

long go_hurd_fchdir(int fd) { return HURD_ERR(fchdir(fd)); }

long go_hurd_getcwd(char *buf, unsigned long n) {
	char *r = getcwd(buf, n);
	return r == NULL ? -(long) errno : (long) (unsigned long) r;
}

long go_hurd_chmod(const char *path, unsigned mode) {
	int dfd, owned;
	const char *tail;
	long r;
	int saved;
	if (go_hurd_split_path(AT_FDCWD, path, &dfd, &tail, &owned) < 0)
		return -(long) errno;
	r = fchmodat(dfd, tail, mode, 0);
	saved = errno;
	if (owned)
		close(dfd);
	errno = saved;
	return HURD_ERR(r);
}

long go_hurd_fchmod(int fd, unsigned mode) { return HURD_ERR(fchmod(fd, mode)); }

long go_hurd_chown(const char *path, int uid, int gid) {
	int dfd, owned;
	const char *tail;
	long r;
	int saved;
	if (go_hurd_split_path(AT_FDCWD, path, &dfd, &tail, &owned) < 0)
		return -(long) errno;
	r = fchownat(dfd, tail, uid, gid, 0);
	saved = errno;
	if (owned)
		close(dfd);
	errno = saved;
	return HURD_ERR(r);
}

long go_hurd_fchown(int fd, int uid, int gid) {
	return HURD_ERR(fchown(fd, uid, gid));
}

long go_hurd_lchown(const char *path, int uid, int gid) {
	int dfd, owned;
	const char *tail;
	long r;
	int saved;
	if (go_hurd_split_path(AT_FDCWD, path, &dfd, &tail, &owned) < 0)
		return -(long) errno;
	r = fchownat(dfd, tail, uid, gid, AT_SYMLINK_NOFOLLOW);
	saved = errno;
	if (owned)
		close(dfd);
	errno = saved;
	return HURD_ERR(r);
}

long go_hurd_truncate(const char *path, long length) {
	int dfd, owned, fd;
	const char *tail;
	long r;
	int saved;
	if (go_hurd_split_path(AT_FDCWD, path, &dfd, &tail, &owned) < 0)
		return -(long) errno;
	fd = openat(dfd, tail, O_WRONLY | O_CLOEXEC, 0);
	saved = errno;
	if (owned)
		close(dfd);
	if (fd < 0) {
		errno = saved;
		return -(long) errno;
	}
	r = ftruncate(fd, length);
	saved = errno;
	close(fd);
	errno = saved;
	return HURD_ERR(r);
}

long go_hurd_ftruncate(int fd, long length) {
	return HURD_ERR(ftruncate(fd, length));
}

long go_hurd_umask(unsigned mode) { return (long) umask(mode); }

long go_hurd_getpid(void) { return (long) getpid(); }

long go_hurd_getppid(void) { return (long) getppid(); }

long go_hurd_getpgid(int pid) { return HURD_ERR(getpgid(pid)); }

long go_hurd_getpgrp(void) { return (long) getpgrp(); }

long go_hurd_tcgetpgrp(int fd) { return HURD_ERR(tcgetpgrp(fd)); }

long go_hurd_tcsetpgrp(int fd, int pgid) {
	return HURD_ERR(tcsetpgrp(fd, pgid));
}

long go_hurd_getuid(void) { return (long) getuid(); }

long go_hurd_geteuid(void) { return (long) geteuid(); }

long go_hurd_getgid(void) { return (long) getgid(); }

long go_hurd_getegid(void) { return (long) getegid(); }

long go_hurd_getgroups(int size, gid_t *gids) {
	return HURD_ERR(getgroups(size, gids));
}

long go_hurd_setgroups(int n, const gid_t *gids) {
	return HURD_ERR(setgroups(n, gids));
}

/* A freshly exec'd child has not registered its message port with the
   proc server yet.  For such a task glibc's kill finds no message port,
   falls back to the task port (sysdeps/mach/hurd/kill.c kill_port), and
   has no task-level operation matching signal 0, so it reports EPERM
   even though the caller owns the process.  A live task the caller may
   signal answers proc_pid2task with a valid task port, so use that to
   restore the expected "process exists and may be signaled" result for
   the zero signal.  Zombies already answer kill(pid, 0) with success and
   never reach this path. */
long go_hurd_kill(int pid, int sig) {
	long r = HURD_ERR(kill(pid, sig));
	process_t proc;
	task_t task;
	error_t err;

	if (r != -EPERM || sig != 0)
		return r;
	proc = getproc();
	if (proc == MACH_PORT_NULL)
		return r;
	err = __proc_pid2task(proc, pid, &task);
	if (err == KERN_SUCCESS)
		__mach_port_deallocate(__mach_task_self(), task);
	__mach_port_deallocate(__mach_task_self(), proc);
	if (err == KERN_SUCCESS)
		return 0;
	return r;
}

long go_hurd_wait4(int pid, int *status, int options, struct rusage *ru) {
	return HURD_ERR(wait4(pid, status, options, ru));
}

long go_hurd_gettimeofday(struct timeval *tv, void *tz) {
	return HURD_ERR(gettimeofday(tv, tz));
}

long go_hurd_getpagesize(void) { return (long) getpagesize(); }

long go_hurd_getrandom(void *buf, unsigned long n, unsigned flags) {
	return HURD_ERR(getrandom(buf, n, flags));
}

long go_hurd_gethostname(char *buf, unsigned long n) {
	return HURD_ERR(gethostname(buf, n));
}

long go_hurd_uname(struct utsname *buf) { return HURD_ERR(uname(buf)); }

long go_hurd_utimensat(int dirfd, const char *path,
                       const struct timespec times[2], int flags) {
	int dfd, owned;
	const char *tail;
	long r;
	int saved;
	if (go_hurd_split_path(dirfd, path, &dfd, &tail, &owned) < 0)
		return -(long) errno;
	r = utimensat(dfd, tail, times, flags);
	saved = errno;
	if (owned)
		close(dfd);
	errno = saved;
	return HURD_ERR(r);
}

long go_hurd_getrusage(int who, struct rusage *ru) {
	return HURD_ERR(getrusage(who, ru));
}

/* A priority of -1 is valid, so getpriority cannot use the usual -errno
   result convention. Clear errno before the call and report an error only
   when libc both returns -1 and sets errno. */
long go_hurd_getpriority(int which, int who, int *prio) {
	int r;

	errno = 0;
	r = getpriority(which, who);
	if (r == -1 && errno != 0)
		return -(long) errno;
	*prio = r;
	return 0;
}

long go_hurd_setpriority(int which, int who, int prio) {
	return HURD_ERR(setpriority(which, who, prio));
}

long go_hurd_getrlimit(int resource, struct rlimit *lim) {
	return HURD_ERR(getrlimit(resource, lim));
}

long go_hurd_setrlimit(int resource, const struct rlimit *lim) {
	return HURD_ERR(setrlimit(resource, lim));
}

/* getdirentries(3) is an always-failing stub in Hurd glibc (E18 in
   stuff/GOHURD.md), but readdir over fdopendir is real. Hurd DIR streams
   position by entry index (telldir returns one, seekdir consumes it), and
   closedir closes the fd it was handed, so each call dups the fd and seeks
   to the resume index handed in through *base. The caller (syscall) owns
   the position and forgets it on close/dup, so a fresh open of a recycled
   fd number starts at the beginning; a helper-side fd-keyed cache was
   tried first and broke re-reads, because recycled fd numbers inherited
   the previous stream's index and returned zero entries. */

long go_hurd_getdirentries(int fd, char *buf, unsigned long n, long *base) {
	int fdn;
	DIR *dir;
	char *p, *end;
	struct dirent *de;
	long next;
	int saved;
	int stopped = 0;

	if (n < sizeof(struct dirent))
		return -(long) EINVAL;

	fdn = dup(fd);
	if (fdn < 0)
		return -(long) errno;
	dir = fdopendir(fdn);
	if (dir == NULL) {
		saved = errno;
		close(fdn);
		return -(long) saved;
	}

	next = (base != NULL && *base > 0) ? *base : 0;
	if (next > 0)
		seekdir(dir, next);

	p = buf;
	end = buf + n;
	errno = 0;
	while ((de = readdir(dir)) != NULL) {
		size_t namelen = 0;
		size_t reclen;
		struct dirent *out;
		size_t i;

		while (de->d_name[namelen] != '\0')
			namelen++;
		reclen = (offsetof(struct dirent, d_name) + namelen + 1 + 7)
		    & ~(size_t) 7;
		if (p + reclen > end) {
			/* readdir has already consumed this entry. Hurd's telldir
			   returns the index of the next entry, so rewind to the
			   entry that did not fit instead of silently skipping it. */
			next = telldir(dir);
			if (next > 0) {
				next--;
				seekdir(dir, next);
			}
			stopped = 1;
			break;
		}
		out = (struct dirent *) p;
		out->d_ino = de->d_ino;
		out->d_reclen = (unsigned short) reclen;
		out->d_type = de->d_type;
		out->d_namlen = (unsigned char) namelen;
		for (i = 0; i <= namelen; i++)
			out->d_name[i] = de->d_name[i];
		for (i = namelen + 1;
		     i < reclen - offsetof(struct dirent, d_name); i++)
			out->d_name[i] = '\0';
		p += reclen;
		errno = 0;
	}

	if (!stopped)
		next = telldir(dir);
	saved = errno;
	closedir(dir); /* closes fdn */

	if (saved != 0 && p == buf)
		return -(long) saved;

	if (base != NULL)
		*base = next;
	return p - buf;
}

long go_hurd_socket(int domain, int typ, int proto) {
	return HURD_ERR(socket(domain, typ, proto));
}

long go_hurd_bind(int fd, const struct sockaddr *sa, socklen_t len) {
	return HURD_ERR(bind(fd, sa, len));
}

long go_hurd_connect(int fd, const struct sockaddr *sa, socklen_t len) {
	return HURD_ERR(connect(fd, sa, len));
}

long go_hurd_listen(int fd, int n) { return HURD_ERR(listen(fd, n)); }

long go_hurd_accept(int fd, struct sockaddr *sa, socklen_t *len) {
	return HURD_ERR(accept(fd, sa, len));
}

long go_hurd_accept4(int fd, struct sockaddr *sa, socklen_t *len, int flags) {
	return HURD_ERR(accept4(fd, sa, len, flags));
}

long go_hurd_getsockname(int fd, struct sockaddr *sa, socklen_t *len) {
	return HURD_ERR(getsockname(fd, sa, len));
}

long go_hurd_getpeername(int fd, struct sockaddr *sa, socklen_t *len) {
	return HURD_ERR(getpeername(fd, sa, len));
}

long go_hurd_setsockopt(int fd, int level, int name, const void *val,
                        socklen_t len) {
	return HURD_ERR(setsockopt(fd, level, name, val, len));
}

long go_hurd_getsockopt(int fd, int level, int name, void *val,
                        socklen_t *len) {
	return HURD_ERR(getsockopt(fd, level, name, val, len));
}

long go_hurd_sendto(int fd, const void *buf, unsigned long n, int flags,
                    const struct sockaddr *to, socklen_t len) {
	return HURD_ERR(sendto(fd, buf, n, flags, to, len));
}

long go_hurd_recvfrom(int fd, void *buf, unsigned long n, int flags,
                      struct sockaddr *from, socklen_t *len) {
	return HURD_ERR(recvfrom(fd, buf, n, flags, from, len));
}

long go_hurd_shutdown(int fd, int how) { return HURD_ERR(shutdown(fd, how)); }

long go_hurd_mmap(void *addr, unsigned long length, int prot, int flags, int fd, long offset) {
	void *r = mmap(addr, length, prot, flags, fd, offset);
	if (r == MAP_FAILED) return -(long) errno;
	return (long) r;
}

long go_hurd_munmap(void *addr, unsigned long length) {
	return HURD_ERR(munmap(addr, length));
}

long go_hurd_openat(int dirfd, const char *path, int flags, unsigned mode) {
	int dfd, owned;
	const char *tail;
	long r;
	int saved;
	if (go_hurd_split_path(dirfd, path, &dfd, &tail, &owned) < 0)
		return -(long) errno;
	r = openat(dfd, tail, flags, mode);
	saved = errno;
	if (owned)
		close(dfd);
	errno = saved;
	return HURD_ERR(r);
}

long go_hurd_unlinkat(int dirfd, const char *path, int flags) {
	int dfd, owned;
	const char *tail;
	long r;
	int saved;
	if (go_hurd_split_path(dirfd, path, &dfd, &tail, &owned) < 0)
		return -(long) errno;
	r = unlinkat(dfd, tail, flags);
	saved = errno;
	if (owned)
		close(dfd);
	errno = saved;
	return HURD_ERR(r);
}

long go_hurd_mkdirat(int dirfd, const char *path, unsigned mode) {
	int dfd, owned;
	const char *tail;
	long r;
	int saved;
	if (go_hurd_split_path(dirfd, path, &dfd, &tail, &owned) < 0)
		return -(long) errno;
	r = mkdirat(dfd, tail, mode);
	saved = errno;
	if (owned)
		close(dfd);
	errno = saved;
	return HURD_ERR(r);
}

long go_hurd_fchmodat(int dirfd, const char *path, unsigned mode, int flags) {
	int dfd, owned;
	const char *tail;
	long r;
	int saved;
	if (go_hurd_split_path(dirfd, path, &dfd, &tail, &owned) < 0)
		return -(long) errno;
	r = fchmodat(dfd, tail, mode, flags);
	saved = errno;
	if (owned)
		close(dfd);
	errno = saved;
	return HURD_ERR(r);
}

long go_hurd_fchownat(int dirfd, const char *path, int uid, int gid, int flags) {
	int dfd, owned;
	const char *tail;
	long r;
	int saved;
	if (go_hurd_split_path(dirfd, path, &dfd, &tail, &owned) < 0)
		return -(long) errno;
	r = fchownat(dfd, tail, uid, gid, flags);
	saved = errno;
	if (owned)
		close(dfd);
	errno = saved;
	return HURD_ERR(r);
}

long go_hurd_renameat(int olddirfd, const char *oldpath, int newdirfd, const char *newpath) {
	int ofd, nfd, oowned, nowned;
	const char *otail, *ntail;
	long r;
	int saved;
	if (go_hurd_split_path(olddirfd, oldpath, &ofd, &otail, &oowned) < 0)
		return -(long) errno;
	if (go_hurd_split_path(newdirfd, newpath, &nfd, &ntail, &nowned) < 0) {
		saved = errno;
		if (oowned)
			close(ofd);
		errno = saved;
		return -(long) errno;
	}
	r = renameat(ofd, otail, nfd, ntail);
	saved = errno;
	if (oowned)
		close(ofd);
	if (nowned)
		close(nfd);
	errno = saved;
	return HURD_ERR(r);
}

long go_hurd_linkat(int olddirfd, const char *oldpath, int newdirfd, const char *newpath, int flags) {
	int ofd, nfd, oowned, nowned;
	const char *otail, *ntail;
	long r;
	int saved;
	if (go_hurd_split_path(olddirfd, oldpath, &ofd, &otail, &oowned) < 0)
		return -(long) errno;
	if (go_hurd_split_path(newdirfd, newpath, &nfd, &ntail, &nowned) < 0) {
		saved = errno;
		if (oowned)
			close(ofd);
		errno = saved;
		return -(long) errno;
	}
	r = linkat(ofd, otail, nfd, ntail, flags);
	saved = errno;
	if (oowned)
		close(ofd);
	if (nowned)
		close(nfd);
	errno = saved;
	return HURD_ERR(r);
}

long go_hurd_symlinkat(const char *target, int dirfd, const char *linkpath) {
	int dfd, owned;
	const char *tail;
	long r;
	int saved;
	if (go_hurd_split_path(dirfd, linkpath, &dfd, &tail, &owned) < 0)
		return -(long) errno;
	r = symlinkat(target, dfd, tail);
	saved = errno;
	if (owned)
		close(dfd);
	errno = saved;
	return HURD_ERR(r);
}

long go_hurd_readlinkat(int dirfd, const char *path, char *buf, unsigned long n) {
	int dfd, owned;
	const char *tail;
	long r;
	int saved;
	if (go_hurd_split_path(dirfd, path, &dfd, &tail, &owned) < 0)
		return -(long) errno;
	r = readlinkat(dfd, tail, buf, n);
	saved = errno;
	if (owned)
		close(dfd);
	errno = saved;
	return HURD_ERR(r);
}

long go_hurd_faccessat(int dirfd, const char *path, int mode, int flags) {
	int dfd, owned;
	const char *tail;
	long r;
	int saved;
	if (go_hurd_split_path(dirfd, path, &dfd, &tail, &owned) < 0)
		return -(long) errno;
	r = faccessat(dfd, tail, mode, flags);
	saved = errno;
	if (owned)
		close(dfd);
	errno = saved;
	return HURD_ERR(r);
}

long go_hurd_fsync(int fd) { return HURD_ERR(fsync(fd)); }

long go_hurd_writev(int fd, const struct iovec *iov, int count) {
	return HURD_ERR(writev(fd, iov, count));
}

long go_hurd_socketpair(int domain, int typ, int proto, int fds[2]) {
	return HURD_ERR(socketpair(domain, typ, proto, fds));
}

long go_hurd_sendfile(int outfd, int infd, long *offset, unsigned long count) {
	return HURD_ERR(sendfile(outfd, infd, offset, count));
}

long go_hurd_recvmsg(int fd, struct msghdr *msg, int flags) {
	return HURD_ERR(recvmsg(fd, msg, flags));
}

long go_hurd_sendmsg(int fd, const struct msghdr *msg, int flags) {
	return HURD_ERR(sendmsg(fd, msg, flags));
}

long go_hurd_execve(const char *path, char *const argv[], char *const envp[]) {
	execve(path, argv, envp);
	return -(long) errno;
}

/* glibc's Hurd posix_spawn implementation copies the process descriptor
   table with several alloca calls in the calling thread. The table grows
   with the number of open descriptors, so the required C stack is much
   larger than a Go goroutine stack. Run the spawn on a short-lived pthread
   with a stack large enough for those copies instead of overrunning the
   goroutine stack and corrupting neighboring goroutines.

   8 MiB, not the 256 KiB this used to be: the cmd/go battery process
   accumulates hundreds of open descriptors (every concurrently running
   tool's pipes), and spawni's alloca copies scale with the whole table.
   At 256 KiB the copy walked off the pthread stack into whatever mapping
   followed it, silently corrupting adjacent memory; the symptom was
   spawns failing with a garbage working directory once the table grew
   past a few hundred entries. */
#define GO_HURD_SPAWN_STACK_SIZE (8 * 1024 * 1024)

struct go_hurd_spawn_request {
	const char *path;
	char *const *argv;
	char *const *envp;
	const int *fds;
	unsigned long nfds;
	const char *dir;
	unsigned long setsid;
	unsigned long setpgid;
	unsigned long pgid;
	unsigned long ctty;
	sigset_t sigmask;
	long result;
};

static long go_hurd_fork_exec_impl(struct go_hurd_spawn_request *request) {
	posix_spawn_file_actions_t fa;
	posix_spawnattr_t sa;
	pid_t pid = -1;
	int nfds = (int) request->nfds;
	int ctty = (int) request->ctty;
	int dirfd = -1;
	int orig_dirfd = -1;
	int *lifted = NULL;
	int r, i;
	short flags = POSIX_SPAWN_SETSIGMASK;

	r = posix_spawn_file_actions_init(&fa);
	if (r != 0) return -hurd_spawn_error(r);
	r = posix_spawnattr_init(&sa);
	if (r != 0) {
		posix_spawn_file_actions_destroy(&fa);
		return -hurd_spawn_error(r);
	}
	r = posix_spawnattr_setsigmask(&sa, &request->sigmask);
	if (r != 0) goto fail;

	/* Open the working directory before queuing any file actions.
	   Wire pass 2 below dup2's onto child slots in [0, nfds) and
	   lifts threatened sources to scratch slots above every source;
	   the fchdir action reads child slot dirfd at spawn time, so
	   dirfd must be unambiguously above that range (or lifted into
	   it) or a dup2 onto the same number replaces the directory with
	   the dup2 source (spawni then fails ENOTDIR). Opening it here,
	   before the lifts are queued, also keeps it out of the scratch
	   arithmetic: scratch starts above max(source, dirfd). */
	if (request->dir != NULL) {
		/* go_hurd_open returns -errno on failure (the file's
		   convention); plain open() thresholds long paths at
		   libc's dir_lookup inline limit (1023 bytes, see
		   go_hurd_split_path). */
		dirfd = (int) go_hurd_open(request->dir,
					   O_RDONLY | O_DIRECTORY | O_CLOEXEC,
					   0);
		orig_dirfd = dirfd;
		if (dirfd < 0) {
			r = -dirfd;
			goto fail;
		}
	}
	if (nfds > 0) {
		lifted = malloc((size_t) nfds * sizeof(int));
		if (lifted == NULL) {
			r = ENOMEM;
			goto fail;
		}
	}
	{
		/* Two-pass wiring (mirrors the cred path): lift only the
		   sources pass 2 would clobber before reading them, i.e.
		   slots whose source sits below its target index
		   (fds[i] in [0,i)) and whose source slot does not keep
		   its own descriptor (fds[fds[i]] != fds[i]); a source at
		   or above its target is only overwritten after its own
		   wire step, and an identity source slot is written
		   exactly once, with itself, so every slot sourcing it
		   sees the right contents at any wire order. Identity
		   sources matter beyond thrift: a wide spawn whose many
		   slots share one low identity source (the cmd/go
		   battery passing one descriptor to hundreds of child
		   slots) would otherwise lift hundreds of times, pushing
		   scratch targets past RLIMIT_NOFILE, where spawni's
		   EXPAND_DTABLE refuses to grow (verified in-guest:
		   expand_to past the 1024 soft limit wedged the spawn).
		   Lifting every in-range source instead would also expand
		   the child descriptor table to ~2*nfds on every spawn,
		   and glibc spawni's EXPAND_DTABLE alloca copies grow the
		   stack quadratically in that width: a few hundred
		   lifted identities already overflow even an 8 MiB
		   stack (verified in-guest), so minimality here is a
		   correctness requirement, not a tuning choice. */
		int maxfd = nfds;
		int scratch;
		int widest = nfds - 1;
		int nlifts = 0;
		for (i = 0; i < nfds; i++) {
			int src = request->fds[i];
			lifted[i] = -1;
			if (src > maxfd) maxfd = src;
			if (src >= 0 && src < i && request->fds[src] != src)
				nlifts++;
		}
		if (dirfd > maxfd) maxfd = dirfd;
		scratch = maxfd + 1;
		/* Pre-expand the child table with one sacrificial dup2
		   past the last scratch slot the lifts will occupy
		   (above every source, dirfd, and wire target, so it
		   cannot alias anything later actions read: a sacrificial
		   dup2 onto maxfd corrupts whichever source or dirfd
		   happens to live at maxfd, replacing it before its wire
		   step). glibc spawni grows its descriptor arrays with
		   EXPAND_DTABLE, which alloca-copies all four arrays on
		   every expansion and never reclaims the copies:
		   sequential targets retain O(n^2) stack (dies near
		   n=320 even on the 8 MiB spawn pthread stack; the
		   unbounded main-thread stack survives, which is why the
		   same sequence passes in a plain C program, and a
		   process that already holds ~900 descriptors never
		   expands at all, which masked this in early probes).
		   Expanding once to the final width makes every later
		   dup2 here allocation-free. */
		if (widest >= 0) {
			int src0 = -1;
			int expand_to = scratch + nlifts;
			if (dirfd >= 0 && dirfd < nfds) expand_to++;
			for (i = 0; i < nfds; i++) {
				if (request->fds[i] >= 0) {
					src0 = request->fds[i];
					break;
				}
			}
			if (src0 >= 0) {
				r = posix_spawn_file_actions_adddup2(&fa, src0, expand_to);
				if (r != 0) goto fail;
			}
		}
		for (i = 0; i < nfds; i++) {
			int src = request->fds[i];
			if (src < 0 || src >= i || request->fds[src] == src) continue;
			r = posix_spawn_file_actions_adddup2(&fa, src, scratch);
			if (r != 0) goto fail;
			lifted[i] = scratch++;
		}
		/* The directory descriptor itself: if it sits in the
		   target range, a wire dup2 onto its slot would replace
		   it before the fchdir action reads it. Lift it above
		   the scratch block so no wire step can touch it; the
		   fchdir action then names the lifted slot. Slots at or
		   above nfds keep the original number, which no wire
		   step targets. */
		if (dirfd >= 0 && dirfd < nfds) {
			r = posix_spawn_file_actions_adddup2(&fa, dirfd, scratch);
			if (r != 0) goto fail;
			dirfd = scratch++;
		}
		for (i = 0; i < nfds; i++) {
			if (request->fds[i] < 0) continue;
			int src = lifted[i] >= 0 ? lifted[i] : request->fds[i];
			r = posix_spawn_file_actions_adddup2(&fa, src, i);
			if (r != 0) goto fail;
		}
	}
	/* A descriptor of -1 marks a slot that must be closed in the child.
	   The copies above are made first, because a slot may also be the
	   source of a copy, and closing it early would invalidate the source. */
	for (i = 0; i < nfds; i++) {
		if (request->fds[i] >= 0) continue;
		/* A slot that is already closed in the parent is closed in the
		   child as well, and Hurd's spawn implementation fails the
		   spawn when asked to close a descriptor that is not open. */
		if (fcntl(i, F_GETFD) == -1 && errno == EBADF) continue;
		r = posix_spawn_file_actions_addclose(&fa, i);
		if (r != 0) goto fail;
	}
	if (ctty >= 0) {
		r = posix_spawn_file_actions_addtcsetpgrp_np(&fa, ctty);
		if (r != 0) goto fail;
	}
	/* Session and process-group attributes apply on every path,
	   dir or no dir: posix_spawn reads them from sa regardless of
	   file actions, and skipping them on the dir path lost Setsid
	   and Setpgid for Dir spawns. */
	if (request->setsid) flags |= GO_HURD_POSIX_SPAWN_SETSID;
	if (request->setpgid) {
		flags |= POSIX_SPAWN_SETPGROUP;
		r = posix_spawnattr_setpgroup(&sa, (int) request->pgid);
		if (r != 0) goto fail;
	}
	if (flags) {
		r = posix_spawnattr_setflags(&sa, flags);
		if (r != 0) goto fail;
	}
	if (dirfd >= 0) {
		r = posix_spawn_file_actions_addfchdir_np(&fa, dirfd);
		if (r != 0) goto fail;
	}
	r = posix_spawn(&pid, request->path, &fa, &sa, request->argv,
	                request->envp);
	/* dirfd may have been lifted to a scratch slot number above;
	   close() here uses that same variable. The parent's real
	   descriptor is the one go_hurd_open returned (dirfd before
	   any lift), so closing after a lift closes a number the
	   parent never opened. Track the parent number separately:
	   it is restored from orig_dirfd before closing. */
	if (orig_dirfd >= 0) {
		close(orig_dirfd);
		orig_dirfd = -1;
	}
	free(lifted);
	lifted = NULL;
	if (r != 0) goto fail;
	posix_spawnattr_destroy(&sa);
	posix_spawn_file_actions_destroy(&fa);
	return pid;
fail:
	if (orig_dirfd >= 0) close(orig_dirfd);
	posix_spawnattr_destroy(&sa);
	posix_spawn_file_actions_destroy(&fa);
	return -hurd_spawn_error(r);
}

static void *go_hurd_fork_exec_worker(void *argp) {
	struct go_hurd_spawn_request *request = argp;
	request->result = go_hurd_fork_exec_impl(request);
	return NULL;
}

// posix_spawn-based process creation. Hurd glibc has no futex and HTL
// owns the thread machinery, so fork(2) from a multithreaded Go process
// is avoided entirely; posix_spawn(3) is libc's supported creation path.
// Returns the child pid on success, or -errno on failure.
long go_hurd_fork_exec(const struct go_hurd_spawn_request *requestp) {
	struct go_hurd_spawn_request request = *requestp;
	pthread_attr_t attr;
	pthread_t thread;
	sigset_t blocked, oldmask;
	int attr_initialized = 0;
	int r;

	request.result = -EIO;

	r = pthread_sigmask(SIG_SETMASK, NULL, &oldmask);
	if (r != 0) return -r;
	request.sigmask = oldmask;

	/* The helper is not a Go runtime thread and cannot safely run the Go
	   signal handler. Block signals while creating it so it inherits a
	   fully blocked mask. The spawn attributes restore the caller's mask
	   for the child, preserving normal process-creation semantics. */
	sigfillset(&blocked);
	r = pthread_sigmask(SIG_SETMASK, &blocked, NULL);
	if (r != 0) return -r;

	r = pthread_attr_init(&attr);
	if (r == 0) {
		attr_initialized = 1;
		r = pthread_attr_setstacksize(&attr, GO_HURD_SPAWN_STACK_SIZE);
		if (r == 0)
			r = pthread_create(&thread, &attr,
			                   go_hurd_fork_exec_worker, &request);
	}
	pthread_sigmask(SIG_SETMASK, &oldmask, NULL);
	if (r != 0) {
		if (attr_initialized) pthread_attr_destroy(&attr);
		return -r;
	}

	r = pthread_join(thread, NULL);
	pthread_attr_destroy(&attr);
	if (r != 0) return -r;
	return request.result;
}

/* ---- fork+exec for spawn features posix_spawn cannot express ----

   Hurd's posix_spawn has no actions or attributes for changing the child's
   credentials or its root directory, so SysProcAttr.Credential and Chroot
   take a fork+exec path.  Hurd fork is RPC-based, and glibc prepares the
   malloc state across fork (sysdeps/mach/hurd/_Fork.c), so fork+exec from
   a multithreaded process is the libc-supported route when the forkless
   spawn cannot express the request.

   Everything between fork and exec happens here in C: the forked child
   never returns to Go code, so it cannot touch the runtime's threads,
   stacks, or allocator.  The child-side ordering mirrors
   syscall/exec_libc.go's forkAndExecInChild (aix/solaris).  Signals are
   blocked around the fork so the child cannot run the Go signal handler
   before exec (issue 18600), and the caller's mask is restored for the
   new program, matching the spawn path's POSIX_SPAWN_SETSIGMASK.

   errpipe is the close-on-exec pipe the parent reads the child's failure
   from: a successful exec closes it (EOF means success), and any failure
   is reported by writing one long errno before _exit. */
struct go_hurd_spawn_cred_request {
	const char *path;
	char *const *argv;
	char *const *envp;
	int *fds;
	unsigned long nfds;
	const char *dir;
	const char *chroot;
	unsigned long setsid;
	unsigned long setpgid;
	unsigned long pgid;
	unsigned long foreground;
	long ctty;
	unsigned long have_cred;
	unsigned long uid;
	unsigned long gid;
	unsigned long no_set_groups;
	const unsigned int *groups;
	unsigned long ngroups;
	int errpipe;
	unsigned long noctty;
	unsigned long setctty;
};

static void go_hurd_cred_childerror(int pipefd, long err) {
	if (pipefd >= 0) {
		long w = write(pipefd, &err, sizeof(err));
		(void) w;
	}
	_exit(253);
}

static void go_hurd_spawn_cred_child(struct go_hurd_spawn_cred_request *r,
				     const sigset_t *oldmask) {
	int nextfd = (int) r->nfds;
	int pipefd = r->errpipe;
	int n = (int) r->nfds;
	int i;
	long err;

	for (i = 0; i < n; i++)
		if (r->fds[i] > nextfd)
			nextfd = r->fds[i];
	nextfd++;

	/* Move the error pipe above every descriptor slot before the shuffle
	   so the mapping below cannot clobber it (mirrors exec_libc.go). */
	if (pipefd >= 0 && pipefd < nextfd) {
		if (dup2(pipefd, nextfd) < 0 ||
		    fcntl(nextfd, F_SETFD, FD_CLOEXEC) < 0)
			_exit(253);
		pipefd = nextfd;
		nextfd++;
	}

	err = 0;
	if (r->setsid && setsid() < 0) {
		err = errno;
		goto childerror;
	}
	if (r->setpgid && setpgid(0, (pid_t) r->pgid) < 0) {
		err = errno;
		goto childerror;
	}
	/* Detach fd 0 from the controlling terminal (SysProcAttr.Noctty):
	   POSIX requires the child not acquire a ctty via fd 0. Runs
	   before the fd shuffle, while fd 0 still names the inherited
	   terminal; a session leader without Setsid keeps its session,
	   only the tty association is voided. ENOTTY (fd 0 is not a tty)
	   is success here, as is a negative errno: glibc-hurd's
	   TIOCNOTTY (implemented in the C library, not via __hurd_fail)
	   leaves a negative Mach error in errno when the device has no
	   tty association to void (verified in-guest on /dev/null:
	   errno=-303). Hurd errnos proper are never negative. */
	if (r->noctty && ioctl(0, TIOCNOTTY) < 0 && errno != ENOTTY && errno > 0) {
		err = errno;
		goto childerror;
	}
	if (r->foreground) {
		pid_t pgrp = (pid_t) r->pgid;
		if (pgrp == 0)
			pgrp = getpid();
		if (ioctl((int) r->ctty, TIOCSPGRP, &pgrp) < 0) {
			err = errno;
			goto childerror;
		}
	}
	/* Restore the mask after TIOCSPGRP: with signals still blocked,
	   tcsetpgrp from a background group cannot raise SIGTTOU against
	   the child (exec_libc.go's ordering). */
	if (pthread_sigmask(SIG_SETMASK, oldmask, NULL) != 0) {
		err = errno;
		goto childerror;
	}
	if (r->chroot != NULL && chroot(r->chroot) < 0) {
		err = errno;
		goto childerror;
	}
	if (r->have_cred) {
		if (!r->no_set_groups &&
		    setgroups((int) r->ngroups, r->groups) < 0) {
			err = errno;
			goto childerror;
		}
		if (setgid((gid_t) r->gid) < 0) {
			err = errno;
			goto childerror;
		}
		if (setuid((uid_t) r->uid) < 0) {
			err = errno;
			goto childerror;
		}
	}
	if (r->dir != NULL && chdir(r->dir) < 0) {
		err = errno;
		goto childerror;
	}

	/* Pass 1: lift slots whose source descriptor sits below its target
	   index so pass 2 cannot stomp on a source it still needs. */
	for (i = 0; i < n; i++) {
		if (r->fds[i] >= 0 && r->fds[i] < i) {
			if (nextfd == pipefd)
				nextfd++;
			if (dup2(r->fds[i], nextfd) < 0 ||
			    fcntl(nextfd, F_SETFD, FD_CLOEXEC) < 0) {
				err = errno;
				goto childerror;
			}
			r->fds[i] = nextfd;
			nextfd++;
		}
	}
	/* Pass 2: dup every slot down; dup2 clears close-on-exec on the
	   copy, and a slot equal to its own descriptor only needs the flag
	   cleared so it survives the exec. */
	for (i = 0; i < n; i++) {
		if (r->fds[i] < 0) {
			close(i);
			continue;
		}
		if (r->fds[i] == i) {
			if (fcntl(i, F_SETFD, 0) < 0) {
				err = errno;
				goto childerror;
			}
			continue;
		}
		if (dup2(r->fds[i], i) < 0) {
			err = errno;
			goto childerror;
		}
	}
	for (i = n; i < 3; i++)
		close(i);

	if (r->setctty) {
		if (ioctl((int) r->ctty, TIOCSCTTY, 0) < 0) {
			err = errno;
			goto childerror;
		}
	}

	execve(r->path, r->argv, r->envp);
	err = errno;

childerror:
	go_hurd_cred_childerror(pipefd, err);
}

/* Returns the child pid in the caller (parent), or -errno on failure.
   The child side never returns: it execs, or reports the failure on
   errpipe and exits. */
long go_hurd_fork_exec_cred(const struct go_hurd_spawn_cred_request *requestp) {
	struct go_hurd_spawn_cred_request request = *requestp;
	sigset_t blocked, oldmask;
	pid_t pid;
	int saved_errno;

	if (pthread_sigmask(SIG_SETMASK, NULL, &oldmask) != 0)
		return -errno;
	sigfillset(&blocked);
	if (pthread_sigmask(SIG_SETMASK, &blocked, NULL) != 0)
		return -errno;

	pid = fork();
	if (pid < 0) {
		saved_errno = errno;
		pthread_sigmask(SIG_SETMASK, &oldmask, NULL);
		return -(long) saved_errno;
	}
	if (pid > 0) {
		pthread_sigmask(SIG_SETMASK, &oldmask, NULL);
		return pid;
	}

	/* In the child: the only thread.  Signals stay blocked for the
	   whole setup; go_hurd_spawn_cred_child restores the caller's
	   mask before the exec. */
	go_hurd_spawn_cred_child(&request, &oldmask);
	/* Not reached. */
	return -EIO;
}
