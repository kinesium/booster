package ptyhost

import (
	"fmt"
	"os"
	"slices"

	"golang.org/x/sys/unix"
)

// lostRace is for macOS: Linux gives each open a number of its own.
func lostRace(error) bool { return false }

// terminalOf is the path of a PTY master's terminal, asked of the kernel.
func terminalOf(master *os.File) (string, error) {
	n, err := unix.IoctlGetUint32(int(master.Fd()), unix.TIOCGPTN)
	return fmt.Sprintf("/dev/pts/%d", n), err
}

// isOver reports that a program has run to its end, whether its output was read or not.
func isOver(pid int) bool {
	all, _ := processes()
	return slices.ContainsFunc(all, func(p process) bool { return p.pid == pid && p.ended() })
}
