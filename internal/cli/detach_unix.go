//go:build unix

package cli

import (
	"os"
	"os/exec"
	"strconv"
	"syscall"
)

// detach configures cmd to run in its own session (setsid): the child leaves
// the parent's process group, so terminal signals (and any group signal aimed
// at the parent) can never reach it, and it survives the parent exiting. Pair
// with a bare exec.Command — never CommandContext, whose cancel would kill the
// child and defeat the detachment.
func detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}

// Lifted from gastownhall/beads internal/storage/dbproxy/util/flock.go L27-L48
// and internal/lockfile/lock_unix.go L14-L27 (MIT). Return the file directly
// so the caller can transfer ownership and close without explicitly unlocking.
func acquireAutosyncProcessLock(path string) (*os.File, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = file.Close()
		return nil, err
	}
	return file, nil
}

const autosyncLockFDEnv = "RAWCLAW_AUTOSYNC_LOCK_FD"

// Lifted from anchor-inference/daedalus desktop/lockpass_unix.go L18-L24.
// rawclaw: the hidden worker keeps the raw descriptor for its whole lifetime.
func passAutosyncLock(cmd *exec.Cmd, file *os.File) error {
	cmd.ExtraFiles = append(cmd.ExtraFiles, file)
	cmd.Env = append(cmd.Environ(), autosyncLockFDEnv+"="+strconv.Itoa(2+len(cmd.ExtraFiles)))
	return nil
}

// Lifted from anchor-inference/daedalus desktop/lockpass_unix.go L29-L36, L51-L55.
// rawclaw: this worker needs only CLOEXEC; it does not read or unlock the file.
func limitAutosyncLockToChild() {
	value := os.Getenv(autosyncLockFDEnv)
	if value == "" {
		return
	}
	_ = os.Unsetenv(autosyncLockFDEnv)
	fd, err := strconv.Atoi(value)
	if err != nil || fd < 3 {
		return
	}
	syscall.CloseOnExec(fd)
}
