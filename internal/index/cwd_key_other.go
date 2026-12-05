//go:build !darwin && !linux && !windows

// File metadata checks adapted from AgentsView, Copyright (c) 2026 Kenn Software LLC.
// SPDX-License-Identifier: MIT

package index

import "os"

// Without a reliable change time and file identity, read the transcript.
func fileCWDIdentity(string, os.FileInfo) (int64, uint64, bool) { return 0, 0, false }
