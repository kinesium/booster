package takeover

/*
#include <errno.h>
#include <signal.h>
#include <stdlib.h>
#include <sys/resource.h>
#include <unistd.h>

static struct rlimit files_at_start;
static int files_known;

__attribute__((constructor)) static void keep_files_at_start(void) {
	files_known = getrlimit(RLIMIT_NOFILE, &files_at_start) == 0;
}

static int become(const char *program, char **args, char **env) {
	struct sigaction quiet = {.sa_handler = SIG_DFL}, handler;
	struct rlimit files_now;
	int handled = sigaction(SIGURG, &quiet, &handler) == 0;
	int raised = files_known && getrlimit(RLIMIT_NOFILE, &files_now) == 0 &&
		setrlimit(RLIMIT_NOFILE, &files_at_start) == 0;
	execve(program, args, env);
	int why = errno;
	if (raised) setrlimit(RLIMIT_NOFILE, &files_now);
	if (handled) sigaction(SIGURG, &handler, NULL);
	return why;
}
*/
import "C"

import (
	"strings"
	"syscall"
	"unsafe"
)

// Become makes this process the program; it returns only when that failed.
// Unlike syscall.Exec it does not wait for Go's own preemption signals, which can
// last for ever (docs/stack.md, Another build takes over).
func Become(program string, args, env []string) error {
	for _, s := range append(append([]string{program}, args...), env...) {
		if strings.IndexByte(s, 0) >= 0 {
			return syscall.EINVAL
		}
	}
	path := C.CString(program)
	defer C.free(unsafe.Pointer(path))
	argv, freeArgs := cStrings(args)
	defer freeArgs()
	envp, freeEnv := cStrings(env)
	defer freeEnv()
	return syscall.Errno(C.become(path, argv, envp))
}

func cStrings(all []string) (list **C.char, free func()) {
	list = (**C.char)(C.calloc(C.size_t(len(all)+1), C.size_t(unsafe.Sizeof(*list))))
	each := unsafe.Slice(list, len(all)+1)
	for i, s := range all {
		each[i] = C.CString(s)
	}
	return list, func() {
		for _, s := range each {
			C.free(unsafe.Pointer(s))
		}
		C.free(unsafe.Pointer(list))
	}
}
