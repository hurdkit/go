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
#include <pthread.h>
#include <signal.h>
#include <stddef.h>
#include <stdio.h>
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
   prototype is stable, so declare it directly. */
extern int dup3(int, int, int);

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

long go_hurd_open(const char *path, int flags, unsigned mode) {
	return HURD_ERR(open(path, flags, mode));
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
	return HURD_ERR(stat(path, st));
}

long go_hurd_lstat(const char *path, struct stat *st) {
	return HURD_ERR(lstat(path, st));
}

long go_hurd_fstatat(int dirfd, const char *path, struct stat *st, int flags) {
	return HURD_ERR(fstatat(dirfd, path, st, flags));
}

long go_hurd_rename(const char *oldpath, const char *newpath) {
	return HURD_ERR(rename(oldpath, newpath));
}

long go_hurd_mkdir(const char *path, unsigned mode) {
	return HURD_ERR(mkdir(path, mode));
}

long go_hurd_rmdir(const char *path) { return HURD_ERR(rmdir(path)); }

long go_hurd_unlink(const char *path) { return HURD_ERR(unlink(path)); }

long go_hurd_link(const char *oldpath, const char *newpath) {
	return HURD_ERR(link(oldpath, newpath));
}

long go_hurd_symlink(const char *target, const char *link) {
	return HURD_ERR(symlink(target, link));
}

long go_hurd_readlink(const char *path, char *buf, unsigned long n) {
	return HURD_ERR(readlink(path, buf, n));
}

long go_hurd_chdir(const char *path) { return HURD_ERR(chdir(path)); }

long go_hurd_fchdir(int fd) { return HURD_ERR(fchdir(fd)); }

long go_hurd_getcwd(char *buf, unsigned long n) {
	char *r = getcwd(buf, n);
	return r == NULL ? -(long) errno : (long) (unsigned long) r;
}

long go_hurd_chmod(const char *path, unsigned mode) {
	return HURD_ERR(chmod(path, mode));
}

long go_hurd_fchmod(int fd, unsigned mode) { return HURD_ERR(fchmod(fd, mode)); }

long go_hurd_chown(const char *path, int uid, int gid) {
	return HURD_ERR(chown(path, uid, gid));
}

long go_hurd_fchown(int fd, int uid, int gid) {
	return HURD_ERR(fchown(fd, uid, gid));
}

long go_hurd_lchown(const char *path, int uid, int gid) {
	return HURD_ERR(lchown(path, uid, gid));
}

long go_hurd_truncate(const char *path, long length) {
	return HURD_ERR(truncate(path, length));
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

long go_hurd_kill(int pid, int sig) { return HURD_ERR(kill(pid, sig)); }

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
	return HURD_ERR(utimensat(dirfd, path, times, flags));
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
	return HURD_ERR(openat(dirfd, path, flags, mode));
}

long go_hurd_unlinkat(int dirfd, const char *path, int flags) {
	return HURD_ERR(unlinkat(dirfd, path, flags));
}

long go_hurd_mkdirat(int dirfd, const char *path, unsigned mode) {
	return HURD_ERR(mkdirat(dirfd, path, mode));
}

long go_hurd_fchmodat(int dirfd, const char *path, unsigned mode, int flags) {
	return HURD_ERR(fchmodat(dirfd, path, mode, flags));
}

long go_hurd_fchownat(int dirfd, const char *path, int uid, int gid, int flags) {
	return HURD_ERR(fchownat(dirfd, path, uid, gid, flags));
}

long go_hurd_renameat(int olddirfd, const char *oldpath, int newdirfd, const char *newpath) {
	return HURD_ERR(renameat(olddirfd, oldpath, newdirfd, newpath));
}

long go_hurd_linkat(int olddirfd, const char *oldpath, int newdirfd, const char *newpath, int flags) {
	return HURD_ERR(linkat(olddirfd, oldpath, newdirfd, newpath, flags));
}

long go_hurd_symlinkat(const char *target, int dirfd, const char *linkpath) {
	return HURD_ERR(symlinkat(target, dirfd, linkpath));
}

long go_hurd_readlinkat(int dirfd, const char *path, char *buf, unsigned long n) {
	return HURD_ERR(readlinkat(dirfd, path, buf, n));
}

long go_hurd_faccessat(int dirfd, const char *path, int mode, int flags) {
	return HURD_ERR(faccessat(dirfd, path, mode, flags));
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
   goroutine stack and corrupting neighboring goroutines. */
#define GO_HURD_SPAWN_STACK_SIZE (256 * 1024)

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
	for (i = 0; i < nfds; i++) {
		if (request->fds[i] == i) continue;
		r = posix_spawn_file_actions_adddup2(&fa, request->fds[i], i);
		if (r != 0) goto fail;
	}
	if (request->dir != NULL) {
		r = posix_spawn_file_actions_addchdir_np(&fa, request->dir);
		if (r != 0) goto fail;
	}
	if (ctty >= 0) {
		r = posix_spawn_file_actions_addtcsetpgrp_np(&fa, ctty);
		if (r != 0) goto fail;
	}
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
	r = posix_spawn(&pid, request->path, &fa, &sa, request->argv,
	                request->envp);
	if (r != 0) goto fail;
	posix_spawnattr_destroy(&sa);
	posix_spawn_file_actions_destroy(&fa);
	return pid;
fail:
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
