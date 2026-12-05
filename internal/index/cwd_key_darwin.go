// File metadata checks adapted from AgentsView, Copyright (c) 2026 Kenn Software LLC.
// SPDX-License-Identifier: MIT

package index

import (
	"os"
	"syscall"
)

func fileCWDIdentity(_ string, info os.FileInfo) (int64, uint64, bool) {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, 0, false
	}
	return stat.Ctimespec.Nano(), stat.Ino, true
}
