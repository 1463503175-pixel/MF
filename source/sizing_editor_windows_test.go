//go:build windows

package main

import (
	"os"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

func TestR814NewButtonsReachDispatcher(t *testing.T) {
	for _, id := range []int{ID_FINE_SAVE_ALL, ID_FINE_GLOBAL_APPLY} {
		if !isActionID(id) {
			t.Fatalf("button %d unreachable", id)
		}
	}
}

func TestR814NativeApplyEnablesOnlySelectedGroupAndSaveAllStaysLocal(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hwnd := call(create, 0, uintptr(unsafe.Pointer(wide("STATIC"))), uintptr(unsafe.Pointer(wide("AM sizing regression"))), WS_OVERLAPPEDWINDOW, 0, 0, 600, 400, 0, 0, 0, 0)
	if hwnd == 0 {
		t.Fatal("native test window unavailable")
	}
	defer call(usr.NewProc("DestroyWindow"), hwnd)
	old := ui.window
	ui.window = hwnd
	defer func() { ui.window = old }()
	a := &state{window: hwnd, ws: Workspace{Dir: t.TempDir()}, controls: map[string]uintptr{}, snapshot: &Snapshot{Project: "P", Fingerprint: "G"}, showAllNamed: true,
		namedRows:    []Named{{Name: "A", IDs: []int{1}}, {Name: "B", IDs: []int{2}}, {Name: "C", IDs: []int{3}}},
		namedVisible: []Named{{Name: "@@bucket:0"}}, sizeBuckets: []SizeBucket{{Members: []string{"A", "B"}, MM: 2}},
		selectedNamed: map[string]float64{"C": 9}, pausedNamedSizes: map[string]float64{"A": 1, "B": 2}, sizeDrafts: map[string]string{}}
	for _, def := range []struct{ name, class string }{{"finegroups", "LISTBOX"}, {"finegroupmm", "EDIT"}, {"finegroupactive", "BUTTON"}, {"finesend", "BUTTON"}, {"finegroupsave", "BUTTON"}, {"finebulkmm", "EDIT"}} {
		h := call(create, 0, uintptr(unsafe.Pointer(wide(def.class))), 0, WS_CHILD|BS_AUTOCHECKBOX, 0, 0, 100, 30, hwnd, 0, 0, 0)
		if h == 0 {
			t.Fatal("control", def.name)
		}
		a.controls[def.name] = h
	}
	addList(a.ctl("finegroups"), "group")
	send(a.ctl("finegroups"), LB_SETCURSEL, 0, 0)
	set(a.ctl("finegroupmm"), "3")
	a.saveBulkEditor()
	if a.selectedNamed["A"] != 3 || a.selectedNamed["B"] != 3 || a.selectedNamed["C"] != 9 {
		t.Fatal("group apply changed wrong state", a.selectedNamed)
	}
	if send(a.ctl("finegroupactive"), BM_GETCHECK, 0, 0) != 1 {
		t.Fatal("group checkbox not synchronized")
	}
	delete(a.selectedNamed, "B")
	a.pausedNamedSizes["B"] = 3
	a.sizeDrafts = map[string]string{"A": "4", "B": "5"}
	a.saveAllNamedDrafts()
	if a.selectedNamed["A"] != 4 || a.selectedNamed["B"] != 5 || a.selectedNamed["C"] != 9 || len(a.selectedNamed) != 3 {
		t.Fatal("one-click did not enable all sizes or changed existing values")
	}
	if !a.sizeBuckets[0].Mixed || !strings.Contains(a.sizeBuckets[0].Label, "混合尺寸") {
		t.Fatal("stale group summary", a.sizeBuckets[0])
	}
	active, paused, _, found, e := loadNamedPreferences(a.ws.path("group_preferences_v1.json"), a.snapshot, a.namedRows)
	if e != nil || !found || active["A"] != 4 || active["B"] != 5 || len(active) != 3 || len(paused) != 0 {
		t.Fatal("local persistence", active, paused, e)
	}
	if e := os.WriteFile(a.ws.path("group_preferences_v1.json"), []byte("broken-json"), 0644); e != nil {
		t.Fatal(e)
	}
	send(a.ctl("finegroups"), LB_SETCURSEL, 0, 0)
	set(a.ctl("finegroupmm"), "6")
	a.saveBulkEditor()
	if !strings.Contains(a.status, "磁盘保存失败") || strings.Contains(a.status, "已对") {
		t.Fatal("false saved message", a.status)
	}
	if _, e := os.Stat(a.ws.path("job.json")); !os.IsNotExist(e) {
		t.Fatal("local save submitted remote task")
	}
}

func TestR815GroupRowsExposePublishState(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hwnd := call(create, 0, uintptr(unsafe.Pointer(wide("LISTBOX"))), 0, WS_OVERLAPPEDWINDOW, 0, 0, 600, 200, 0, 0, 0, 0)
	if hwnd == 0 {
		t.Fatal("native list unavailable")
	}
	defer call(usr.NewProc("DestroyWindow"), hwnd)
	a := &state{controls: map[string]uintptr{"finegroups": hwnd}, showAllNamed: true, namedRows: []Named{{Name: "A", IDs: []int{1}}, {Name: "B", IDs: []int{2}}}, sizeBuckets: []SizeBucket{{Label: "尺寸组1 · 3 mm", MM: 3, Members: []string{"A", "B"}}}, selectedNamed: map[string]float64{}}
	for _, want := range []string{"未启用", "部分启用", "已启用"} {
		a.redrawNamedRows()
		var buf [1024]uint16
		send(hwnd, 0x189, 0, uintptr(unsafe.Pointer(&buf[0])))
		got := syscall.UTF16ToString(buf[:])
		if !strings.Contains(got, want) {
			t.Fatalf("group row %q missing %s", got, want)
		}
		if want == "未启用" {
			a.selectedNamed["A"] = 3
		} else {
			a.selectedNamed["B"] = 3
		}
	}
}
