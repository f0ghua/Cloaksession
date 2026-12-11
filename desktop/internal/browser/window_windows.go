package browser

import (
	"context"
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

var browserUser32 = syscall.NewLazyDLL("user32.dll")

type nativeRect struct{ left, top, right, bottom int32 }
type nativeMonitorInfo struct {
	size          uint32
	monitor, work nativeRect
	flags         uint32
}

func init() {
	browserWindowPlacement = placeBrowserWindow
}

func placeBrowserWindow(ctx context.Context, c *cdpClient) error {
	var appWindow uintptr
	findApp := syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		var pid uint32
		browserUser32.NewProc("GetWindowThreadProcessId").Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		if pid == uint32(os.Getpid()) {
			var class [64]uint16
			browserUser32.NewProc("GetClassNameW").Call(hwnd, uintptr(unsafe.Pointer(&class[0])), uintptr(len(class)))
			if syscall.UTF16ToString(class[:]) == "wailsWindow" {
				appWindow = hwnd
				return 0
			}
		}
		return 1
	})
	browserUser32.NewProc("EnumWindows").Call(findApp, 0)
	if appWindow == 0 {
		return nil
	}
	processes, err := c.request(ctx, "SystemInfo.getProcessInfo", nil, "")
	if err != nil {
		return err
	}
	var browserPID uint32
	for _, value := range array(processes["processInfo"]) {
		process := obj(value)
		if str(process, "type") == "browser" {
			browserPID = uint32(number(process, "id", 0))
			break
		}
	}
	if browserPID == 0 {
		return fmt.Errorf("browser process ID unavailable")
	}
	var windows []uintptr
	callback := syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		var pid uint32
		browserUser32.NewProc("GetWindowThreadProcessId").Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		if pid != browserPID {
			return 1
		}
		var class [64]uint16
		browserUser32.NewProc("GetClassNameW").Call(hwnd, uintptr(unsafe.Pointer(&class[0])), uintptr(len(class)))
		name := syscall.UTF16ToString(class[:])
		if pid == browserPID && name == "Chrome_WidgetWin_1" {
			if visible, _, _ := browserUser32.NewProc("IsWindowVisible").Call(hwnd); visible != 0 {
				windows = append(windows, hwnd)
			}
		}
		return 1
	})
	browserUser32.NewProc("EnumWindows").Call(callback, 0)
	// Headless browsers have no native windows to place.
	if len(windows) == 0 {
		return nil
	}
	monitor, _, _ := browserUser32.NewProc("MonitorFromWindow").Call(appWindow, 2)
	info := nativeMonitorInfo{size: uint32(unsafe.Sizeof(nativeMonitorInfo{}))}
	if ok, _, err := browserUser32.NewProc("GetMonitorInfoW").Call(monitor, uintptr(unsafe.Pointer(&info))); ok == 0 {
		return fmt.Errorf("read Cloaksession monitor: %w", err)
	}
	x, y, width, height := browserBounds(int(info.work.left), int(info.work.top), int(info.work.right), int(info.work.bottom))
	if width < 1 || height < 1 {
		return fmt.Errorf("invalid browser monitor work area")
	}
	for _, hwnd := range windows {
		// Restore before resizing so persisted maximized bounds cannot win.
		browserUser32.NewProc("ShowWindow").Call(hwnd, 9)
		for range 2 {
			// The first move may trigger a mixed-DPI WM_DPICHANGED resize.
			if ok, _, err := browserUser32.NewProc("SetWindowPos").Call(hwnd, 0, uintptr(x), uintptr(y), uintptr(width), uintptr(height), 0x0004|0x0010); ok == 0 {
				return fmt.Errorf("place browser window: %w", err)
			}
		}
	}
	return nil
}
