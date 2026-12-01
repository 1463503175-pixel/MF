//go:build windows

package main

import (
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

func TestNativeCallKeepsPointerAliveAcrossCallbackGC(t *testing.T) {
	var finalized atomic.Bool
	text := wide(strings.Repeat("native-text-", 32))
	runtime.SetFinalizer(text, func(*uint16) { finalized.Store(true) })
	var called bool
	callback := syscall.NewCallback(func(hwnd, arg uintptr) uintptr {
		called = true
		for i := 0; i < 8; i++ {
			runtime.GC()
			runtime.Gosched()
			time.Sleep(time.Millisecond)
		}
		return 0
	})
	call(usr.NewProc("EnumWindows"), callback, uintptr(unsafe.Pointer(text)))
	if !called {
		t.Fatal("native callback was not reached")
	}
	if finalized.Load() {
		t.Fatal("native argument was collected before Win32 returned")
	}
}

func TestNativePointerStructLayouts(t *testing.T) {
	if unsafe.Sizeof(wndClass{}) != 80 || unsafe.Offsetof(wndClass{}.Name) != 64 {
		t.Fatal("WNDCLASSEXW ABI changed")
	}
	if unsafe.Sizeof(lvColumn{}) != 56 || unsafe.Offsetof(lvColumn{}.Text) != 16 {
		t.Fatal("LVCOLUMNW ABI changed")
	}
	if unsafe.Sizeof(lvItem{}) != 88 || unsafe.Offsetof(lvItem{}.Text) != 24 {
		t.Fatal("LVITEMW ABI changed")
	}
}
