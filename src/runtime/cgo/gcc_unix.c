// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !goexperiment.cgobindings && unix

#include "libcgo.h"
#include "libcgo_unix.h"

// Platform-specific hooks.
void (*x_cgo_inittls)(void **tlsg, void **tlsbase) __attribute__((weak));
void (*x_cgo_threadentry_platform)(void) __attribute__((weak));

static void (*setg_gcc)(void*);

// _cgo_set_stacklo sets g->stacklo based on the stack size.
// This is common code called from x_cgo_init, which is itself
// called by rt0_go in the runtime package.
static void
_cgo_set_stacklo(G *g)
{
	uintptr bounds[2];

	x_cgo_getstackbound(bounds);

	g->stacklo = bounds[0];

	// Sanity check the results now, rather than getting a
	// morestack on g0 crash.
	if (g->stacklo >= g->stackhi) {
		fprintf(stderr, "runtime/cgo: bad stack bounds: lo=%p hi=%p\n", (void*)(g->stacklo), (void*)(g->stackhi));
		abort();
	}
}

void
x_cgo_init(G *g, void (*setg)(void*), void **tlsg, void **tlsbase)
{
	setg_gcc = setg;
	_cgo_set_stacklo(g);

	if (x_cgo_inittls) {
		x_cgo_inittls(tlsg, tlsbase);
	}
}

void*
threadentry(void *v)
{
	ThreadStart ts;

	ts = *(ThreadStart*)v;
	_cgo_tsan_acquire();
	free(v);
	_cgo_tsan_release();

	if (x_cgo_threadentry_platform != NULL) {
		x_cgo_threadentry_platform();
	}

	crosscall1(ts.fn, setg_gcc, ts.g);
	return NULL;
}

#ifdef __GNU__
/* GNU/Hurd: libcrt.a's startup code references these only weakly
   (#pragma weak or NULL-checked calls), so in a static cgo binary,
   where nothing else references them strongly, ld never extracts
   their members and the references stay NULL. The results:
   _hurdsig_init calls __pthread_getattr_np et al. through NULL
   during libc startup (SIGKILL before main), and main is never
   adopted as a pthread, so the signal thread is created suspended
   and _hurdsig_init spins forever in __swtch_pri. Anchoring the
   symbols forces the members out of libcrt.a. */
extern int __pthread_getattr_np(void *, void *);
extern int __pthread_attr_getstack(void *, void **, size_t *);
extern int __pthread_detach(void *);
extern void __pthread_initialize_minimal(void);
__attribute__((used))
static void *const _cgo_hurd_pthread_anchors[] = {
	(void *)&__pthread_getattr_np,
	(void *)&__pthread_attr_getstack,
	(void *)&__pthread_detach,
	(void *)&__pthread_initialize_minimal,
};
#endif
