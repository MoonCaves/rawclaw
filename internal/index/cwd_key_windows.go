// File metadata checks adapted from AgentsView, Copyright (c) 2026 Kenn Software LLC.
// SPDX-License-Identifier: MIT

package index

import (
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

// FILE_BASIC_INFO returned by GetFileInformationByHandleEx.
type cwdFileBasicInfo struct {
	creation, access, write, change int64
	attributes                      uint32
	_                               uint32
}

func fileCWDIdentity(path string, _ os.FileInfo) (int64, uint64, bool) {
	file, err := os.Open(path)
	if err != nil {
		return 0, 0, false
	}
	defer file.Close()
	handle := windows.Handle(file.Fd())
	var basic cwdFileBasicInfo
	if err := windows.GetFileInformationByHandleEx(handle, windows.FileBasicInfo, (*byte)(unsafe.Pointer(&basic)), uint32(unsafe.Sizeof(basic))); err != nil || basic.change == 0 {
		return 0, 0, false
	}
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(handle, &info); err != nil {
		return 0, 0, false
	}
	id := uint64(info.FileIndexHigh)<<32 | uint64(info.FileIndexLow)
	// NTFS stores 100-nanosecond intervals since January 1601.
	const ntfsEpochOffset = int64(116444736000000000)
	return (basic.change - ntfsEpochOffset) * 100, id, true
}
