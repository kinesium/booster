package ptyhost

import (
	"errors"
	"fmt"
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

// eredriveopen is EREDRIVEOPEN of xnu's sys/errno.h, which no header for
// programs has.
const eredriveopen = -6

// lostRace reports that the open of a PTY met another open of the same free
// number. The kernel repeats such an open by itself, and gives its own error to
// the program when that did not help for long, as under the load of this test.
func lostRace(err error) bool {
	var errno syscall.Errno
	return errors.As(err, &errno) && int(errno) == eredriveopen
}

// terminalOf is the path of a PTY master's terminal: the two ends have the same
// minor device number, which the terminal's name has as three digits.
func terminalOf(master *os.File) (string, error) {
	info, err := master.Stat()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("/dev/ttys%03d", unix.Minor(uint64(info.Sys().(*syscall.Stat_t).Rdev))), nil
}

// exiting is P_WEXIT of sys/proc.h.
const exiting = 0x2000

// isOver reports that a program has run to its end. One that leads its terminal's
// session stays on its way out until its output is read, and is no dead process
// before that.
func isOver(pid int) bool {
	info, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	return err == nil && info.Proc.P_flag&exiting != 0
}
