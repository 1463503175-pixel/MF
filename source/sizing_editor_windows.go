//go:build windows

package main

import (
	"fmt"
	"strconv"
	"strings"
)

func (a *state) editorMembers() []string {
	idx := int(send(a.ctl("finegroups"), LB_GETCURSEL, 0, 0))
	if idx < 0 || idx >= len(a.namedVisible) {
		return nil
	}
	name := a.namedVisible[idx].Name
	if i, ok := parseBucketMarker(name); ok {
		if i < len(a.sizeBuckets) {
			return a.sizeBuckets[i].Members
		}
		return nil
	}
	return []string{name}
}
func (a *state) restoreEditorDraft() {
	idx := int(send(a.ctl("finegroups"), LB_GETCURSEL, 0, 0))
	if idx < 0 || idx >= len(a.namedVisible) {
		return
	}
	key := a.namedVisible[idx].Name
	if value, ok := a.sizeDrafts[key]; ok {
		set(a.ctl("finegroupmm"), value)
	}
	a.sizeEditorKey = key
}
func (a *state) rememberSizeDraft() {
	if a.busy || a.sizeEditorKey == "" {
		return
	}
	if a.sizeDrafts == nil {
		a.sizeDrafts = map[string]string{}
	}
	a.sizeDrafts[a.sizeEditorKey] = read(a.ctl("finegroupmm"))
}
func (a *state) saveAllNamedDrafts() {
	if a.busy || a.snapshot == nil {
		return
	}
	drafts := map[string]float64{}
	for key, text := range a.sizeDrafts {
		mm, e := strconv.ParseFloat(strings.TrimSpace(text), 64)
		if e != nil || !usableMM(mm) {
			alert("尺寸无效：" + key + "；请输入0.35–500 mm。未保存任何尺寸。")
			return
		}
		names := []string{key}
		if i, ok := parseBucketMarker(key); ok {
			if i >= len(a.sizeBuckets) {
				alert("分组已变化，请重新审核")
				return
			}
			names = a.sizeBuckets[i].Members
		}
		for _, name := range names {
			if old, ok := drafts[name]; ok && old != mm {
				alert("整组与单项存在不同待保存值，请先应用其中一项。未保存。")
				return
			}
			drafts[name] = mm
		}
	}
	active, paused := map[string]float64{}, map[string]float64{}
	for name, mm := range a.selectedNamed {
		active[name] = mm
	}
	for name, mm := range a.pausedNamedSizes {
		paused[name] = mm
	}
	for name, mm := range drafts {
		setBucketSizePreservingSelection(active, paused, []string{name}, mm)
	}
	recommended := map[string]float64{}
	for _, ad := range a.advice {
		recommended[ad.Name] = ad.MM
	}
	for _, n := range a.namedRows {
		mm := active[n.Name]
		if !usableMM(mm) {
			mm = paused[n.Name]
		}
		if !usableMM(mm) {
			mm = recommended[n.Name]
		}
		if !usableMM(mm) {
			alert("无法启用全部尺寸：" + n.Name + "没有有效尺寸，请先设置。未更改选择。")
			return
		}
		active[n.Name] = mm
		delete(paused, n.Name)
	}
	a.selectedNamed, a.pausedNamedSizes = active, paused
	refreshBucketSummaries(a.sizeBuckets, a.selectedNamed, a.pausedNamedSizes, a.advice)
	if err := a.persistNamedChoices(); err != nil {
		a.redrawNamedRows()
		a.message("全部尺寸已在内存启用，但磁盘保存失败：" + err.Error())
		return
	}
	a.sizeDrafts = map[string]string{}
	a.planCustomized = true
	a.invalidatePreparedAfterEdit()
	a.redrawNamedRows()
	a.message(fmt.Sprintf("已启用全部 %d 个命名的尺寸（包含筛选隐藏项）；尺寸各自保留，发布后才写入Meshing。", len(a.selectedNamed)))
}
func (a *state) syncSendEditor() {
	members := a.editorMembers()
	known := map[string]bool{}
	for _, n := range a.namedRows {
		if n.SendToSolver != nil && n.GeometryScope {
			known[n.Name] = *n.SendToSolver
		}
	}
	first := false
	count := 0
	mixed := false
	for _, name := range members {
		v, ok := a.namedSend[name]
		if !ok {
			v, ok = known[name]
		}
		if !ok {
			enabled(a.ctl("finesend"), false)
			set(a.ctl("finesend"), "发送状态未取得")
			send(a.ctl("finesend"), BM_SETCHECK, 2, 0)
			return
		}
		if count == 0 {
			first = v
		} else if v != first {
			mixed = true
		}
		count++
	}
	check := uintptr(0)
	if first {
		check = 1
	}
	if mixed || count == 0 {
		check = 2
	}
	send(a.ctl("finesend"), BM_SETCHECK, check, 0)
	set(a.ctl("finesend"), "发送给求解器")
	if mixed {
		set(a.ctl("finesend"), "发送给求解器（混合）")
	}
	enabled(a.ctl("finesend"), count > 0 && !a.busy)
}
func (a *state) toggleSendSelection() {
	if a.busy {
		return
	}
	value := send(a.ctl("finesend"), BM_GETCHECK, 0, 0) == 1
	members := a.editorMembers()
	for _, name := range members {
		if !value && (strings.EqualFold(name, "inlet") || strings.EqualFold(name, "outlet")) {
			alert("inlet/outlet保留发送给求解器。请逐项修改其他辅助命名。")
			a.syncSendEditor()
			return
		}
	}
	if a.namedSend == nil {
		a.namedSend = map[string]bool{}
	}
	for _, name := range members {
		a.namedSend[name] = value
	}
	if err := a.persistNamedChoices(); err != nil {
		a.syncSendEditor()
		a.invalidatePreparedAfterEdit()
		a.message("发送选项已在内存修改，但磁盘保存失败：" + err.Error())
		return
	}
	a.syncSendEditor()
	a.invalidatePreparedAfterEdit()
	a.message("发送选项已保存为AM方案；发布后才写入Meshing。")
}
func (a *state) restoreSendChoices() {
	a.namedSend = map[string]bool{}
	v, e := readNamedProfiles(a.ws.path("group_preferences_v1.json"))
	if e != nil || a.snapshot == nil {
		return
	}
	p, ok := v.Profiles[namedPrefsKey(a.snapshot.Project, a.snapshot.Fingerprint)]
	if !ok {
		return
	}
	for _, n := range a.namedRows {
		if c, ok := p.Selections[n.Name]; ok && n.GeometryScope && n.SendToSolver != nil && c.SendToSolver != nil && namedScopeKey(c.Scope) == namedScopeKey(n.IDs) {
			a.namedSend[n.Name] = *c.SendToSolver
		}
	}
}
func (a *state) syncGlobalEditor() {
	if a.snapshot == nil {
		return
	}
	actual := displayedGlobalMM(a.snapshot, 0)
	if actual > 0 {
		set(a.ctl("globalmm"), strconv.FormatFloat(actual, 'f', -1, 64))
	} else {
		set(a.ctl("globalmm"), "自动/未取得")
	}
}

func (a *state) acceptPublishedSend() {
	rows, ok := a.report()["solver_transfer"].([]any)
	if !ok {
		return
	}
	for _, entry := range rows {
		r, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		name, _ := r["name"].(string)
		value, ok := r["send_to_solver"].(bool)
		if !ok {
			continue
		}
		for i := range a.namedRows {
			if a.namedRows[i].Name == name {
				v := value
				a.namedRows[i].SendToSolver = &v
			}
		}
		if a.snapshot != nil {
			for i := range a.snapshot.Named {
				if a.snapshot.Named[i].Name == name {
					v := value
					a.snapshot.Named[i].SendToSolver = &v
				}
			}
		}
	}
	a.namedSend = map[string]bool{}
	a.persistNamedChoices()
	a.syncSendEditor()
}
