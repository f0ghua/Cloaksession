package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"syscall"
	"unsafe"

	"github.com/wailsapp/wails/v2/pkg/options"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

var windowUser32 = syscall.NewLazyDLL("user32.dll")

type windowRect struct{ left, top, right, bottom int32 }
type windowPoint struct{ x, y int32 }
type windowMonitorInfo struct {
	size          uint32
	monitor, work windowRect
	flags         uint32
}

func configureStartupWindow(app *options.App) {
	// Capture the launcher's foreground window before Wails creates its own.
	foreground, _, _ := windowUser32.NewProc("GetForegroundWindow").Call()
	monitor, _, _ := windowUser32.NewProc("MonitorFromWindow").Call(foreground, 0)
	if monitor == 0 {
		var point windowPoint
		if ok, _, _ := windowUser32.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&point))); ok != 0 {
			// MonitorFromRect avoids passing a POINT by value on 32-bit Windows.
			rect := windowRect{point.x, point.y, point.x + 1, point.y + 1}
			monitor, _, _ = windowUser32.NewProc("MonitorFromRect").Call(uintptr(unsafe.Pointer(&rect)), 2)
		}
	}
	ready := app.OnDomReady
	app.StartHidden = true
	app.OnDomReady = func(ctx context.Context) {
		if err := placeStartupWindow(ctx, monitor); err != nil {
			log.Printf("startup window placement: %v", err)
		}
		wailsruntime.WindowShow(ctx)
		if ready != nil {
			ready(ctx)
		}
	}
}

func placeStartupWindow(ctx context.Context, monitor uintptr) error {
	var hwnd uintptr
	callback := syscall.NewCallback(func(candidate, _ uintptr) uintptr {
		var pid uint32
		windowUser32.NewProc("GetWindowThreadProcessId").Call(candidate, uintptr(unsafe.Pointer(&pid)))
		if pid == uint32(os.Getpid()) {
			var class [64]uint16
			windowUser32.NewProc("GetClassNameW").Call(candidate, uintptr(unsafe.Pointer(&class[0])), uintptr(len(class)))
			if syscall.UTF16ToString(class[:]) == "wailsWindow" {
				hwnd = candidate
				return 0
			}
		}
		return 1
	})
	windowUser32.NewProc("EnumWindows").Call(callback, 0)
	if hwnd == 0 {
		return fmt.Errorf("main window not found")
	}
	info := windowMonitorInfo{size: uint32(unsafe.Sizeof(windowMonitorInfo{}))}
	if ok, _, err := windowUser32.NewProc("GetMonitorInfoW").Call(monitor, uintptr(unsafe.Pointer(&info))); ok == 0 {
		return fmt.Errorf("read launch monitor: %w", err)
	}
	x, y, width, height := startupBounds(int(info.work.left), int(info.work.top), int(info.work.right), int(info.work.bottom))
	if width < 1 || height < 1 {
		return fmt.Errorf("invalid monitor work area")
	}
	// The existing 640x480 logical minimum can exceed a high-DPI work area.
	wailsruntime.WindowSetMinSize(ctx, 1, 1)
	setPos := windowUser32.NewProc("SetWindowPos")
	flags := uintptr(0x0004 | 0x0010) // preserve Z order and activation
	if ok, _, err := setPos.Call(hwnd, 0, uintptr(x), uintptr(y), uintptr(width), uintptr(height), flags); ok == 0 {
		return fmt.Errorf("position startup window: %w", err)
	}
	// Moving between differently scaled monitors triggers WM_DPICHANGED; apply
	// the final physical bounds again after that synchronous notification.
	if ok, _, err := setPos.Call(hwnd, 0, uintptr(x), uintptr(y), uintptr(width), uintptr(height), flags); ok == 0 {
		return fmt.Errorf("size startup window: %w", err)
	}
	getDPI := windowUser32.NewProc("GetDpiForWindow")
	if getDPI.Find() == nil {
		if dpi, _, _ := getDPI.Call(hwnd); dpi != 0 {
			wailsruntime.WindowSetMinSize(ctx, min(640, width*96/int(dpi)), min(480, height*96/int(dpi)))
		}
	}
	return nil
}
