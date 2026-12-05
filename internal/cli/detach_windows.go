//go:build windows

package cli

import (
	"os"
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

// detach configures cmd to run detached from the parent's console, so closing
// the invoking terminal (or the parent exiting) never takes the child with it
// — the Windows analogue of setsid.
// https://learn.microsoft.com/en-us/windows/win32/procthread/process-creation-flags
func detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: windows.DETACHED_PROCESS,
	}
}

// Lifted from davidmz/owysync internal/localfs/lock_windows.go L13-L28
// (MIT). A sharing mode of zero excludes another opener until the final handle
// closes. passAutosyncLock includes this file in the child’s inherited handles.
func acquireAutosyncProcessLock(path string) (*os.File, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(name, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil,
		windows.OPEN_ALWAYS, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(h), path), nil
}

// Lifted from anchor-inference/daedalus desktop/lockpass_windows.go L20-L33.
// rawclaw: detach has already set SysProcAttr. The worker never reads the handle.
func passAutosyncLock(cmd *exec.Cmd, file *os.File) error {
	handle := syscall.Handle(file.Fd())
	if err := syscall.SetHandleInformation(handle, syscall.HANDLE_FLAG_INHERIT, syscall.HANDLE_FLAG_INHERIT); err != nil {
		return err
	}
	cmd.SysProcAttr.AdditionalInheritedHandles = append(cmd.SysProcAttr.AdditionalInheritedHandles, handle)
	return nil
}

// Go passes only handles explicitly listed for each child.
func limitAutosyncLockToChild() {}
