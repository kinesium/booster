// Package scope gives the programs of each session a group of their own in the
// system, with a limit on the memory that they take together. A command that
// takes more is ended by the kernel, alone: the core, the window and the other
// sessions are in other groups. On Linux the group is a scope of the user's
// systemd (scope_linux.go). macOS has no such group, so a session there has no
// limit (scope_other.go).
package scope

import "math"

// NoLimit is the share of the memory that means no limit.
const NoLimit = 100

// swapPart is the part of the limit that a session may have in the swap beside
// it: enough for an agent that rests, and too little for a command that grows to
// fill the swap, which makes the whole machine slow before anything is ended.
const swapPart = 8

// scaleOf is a share of the memory, in percent, as systemd takes it: a part of
// the largest uint32.
func scaleOf(percent int) uint32 {
	return uint32(uint64(min(max(percent, 1), NoLimit)) * math.MaxUint32 / 100)
}
