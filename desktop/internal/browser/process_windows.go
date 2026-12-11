//go:build windows

package browser

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
)

const createNoWindow = 0x08000000

func configureProcess(cmd *exec.Cmd) {
	// Suppress helper consoles without passing SW_HIDE to browser GUI windows.
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
}
func terminateProcess(cmd *exec.Cmd) { killProcess(cmd) }
func killProcess(cmd *exec.Cmd) {
	if cmd.Process != nil {
		command := exec.Command("taskkill", "/PID", strconv.Itoa(cmd.Process.Pid), "/T", "/F")
		configureProcess(command)
		_ = command.Run()
		_ = cmd.Process.Kill()
	}
}

func cleanSingletonLocks(string) error { return nil }

func openTemporaryRootLock(path string) (*os.File, error) {
	h, err := openExclusive(path, syscall.OPEN_ALWAYS)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(h), path), nil
}

func checkTemporarySingleton(dir string) error {
	// Chromium opens lockfile for writing with only FILE_SHARE_READ.
	h, err := openExclusive(filepath.Join(dir, "lockfile"), syscall.OPEN_EXISTING)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("cannot verify Chromium has released %s: %w", dir, err)
	}
	return syscall.CloseHandle(h)
}

func openExclusive(path string, mode uint32) (syscall.Handle, error) {
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return syscall.InvalidHandle, err
	}
	return syscall.CreateFile(name, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil, mode, syscall.FILE_ATTRIBUTE_NORMAL, 0)
}
