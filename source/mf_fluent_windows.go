package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const mfPage = 7
const mfNav = 900
const mfLastAction = mfNav + 17
const mfTimer = 0x4D46

var mfInput, mfReport, mfStatus string
var mfOutput, mfLog string
var mfHistory []mfHistoryEntry

type mfHistoryEntry struct {
	Report string
	Log    string
	Date   time.Time
}

var mfBusy bool
var mfCancel context.CancelFunc
var mfStopping bool
var mfProgressFile string
var mfProgressPath = make(chan string, 1)
var mfProgress struct {
	Percent *int   `json:"percent"`
	Stage   string `json:"stage"`
	Detail  string `json:"detail"`
}
var mfResult = make(chan struct{ path, status, log string }, 1)

type mfOpenFile struct {
	Size                                             uint32
	Owner, Instance, Filter, Custom                  uintptr
	MaxCustom, FilterIndex                           uint32
	File                                             uintptr
	MaxFile                                          uint32
	FileTitle                                        uintptr
	MaxTitle                                         uint32
	InitialDir, Title                                uintptr
	Flags                                            uint32
	FileOffset, FileExtension                        uint16
	DefaultExt, CustomData, Hook, Template, Reserved uintptr
	ReservedInt, FlagsEx                             uint32
}

func mfPick(title, label, pattern, folder string) string {
	return mfFileDialog(title, label, pattern, folder, "")
}

func mfFileDialog(title, label, pattern, folder, filename string) string {
	buf := make([]uint16, 32768)
	filter := append(syscall.StringToUTF16(label), syscall.StringToUTF16(pattern)...)
	filter = append(filter, 0)
	t, d := wide(title), wide(folder)
	o := mfOpenFile{Owner: ui.window, File: uintptr(unsafe.Pointer(&buf[0])), MaxFile: uint32(len(buf)), Filter: uintptr(unsafe.Pointer(&filter[0])), Title: uintptr(unsafe.Pointer(t)), InitialDir: uintptr(unsafe.Pointer(d)), Flags: 0x81808}
	o.Size = uint32(unsafe.Sizeof(o))
	proc := "GetOpenFileNameW"
	ext := wide(strings.TrimPrefix(filepath.Ext(filename), "."))
	if filename != "" {
		copy(buf, syscall.StringToUTF16(filename))
		o.DefaultExt = uintptr(unsafe.Pointer(ext))
		o.Flags = 0x8080A
		proc = "GetSaveFileNameW"
	}
	ok, _, _ := syscall.NewLazyDLL("comdlg32.dll").NewProc(proc).Call(uintptr(unsafe.Pointer(&o)))
	runtime.KeepAlive(ext)
	runtime.KeepAlive(buf)
	runtime.KeepAlive(filter)
	runtime.KeepAlive(t)
	runtime.KeepAlive(d)
	if ok == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

func (a *state) initMF() {
	a.put("mfhome", button("选择 H5 分析…", 0, 0, 0, 0, mfNav+16))
	a.put("mfhomenewest", button("最近仿真报告", 0, 0, 0, 0, mfNav+17))
	a.put("navmf", button("仿真分析", 16, 386, 168, 36, mfNav))
	for i, item := range []struct{ key, label string }{
		{"mfselect", "选择 H5…"}, {"mfanalyze", "开始分析"}, {"mfopen", "打开报告"},
		{"mfexport", "从 Case 导出 .set"}, {"mfwrite", "复制 Fluent 导出命令"}, {"mfread", "复制读取 .set 命令"},
		{"mfcompare", "比较分析结果"},
		{"mfinputdir", "打开 H5 目录"}, {"mfoutchoose", "选择输出目录…"}, {"mfoutreset", "恢复默认"},
		{"mfoutopen", "打开报告目录"}, {"mfsaveas", "报告另存为…"}, {"mflog", "打开分析日志"},
		{"mfhistoryopen", "打开历史报告"}, {"mfhistoryimport", "添加已有报告…"},
	} {
		a.put(item.key, button(item.label, 0, 0, 0, 0, mfNav+1+i))
	}
	for _, key := range []string{"mfinput", "mfoutpath", "mfreportpath", "mfstatus"} {
		a.put(key, edit("", 0, 0, 0, 0))
		send(a.ctl(key), 0x00CF, 1, 0) // EM_SETREADONLY
	}
	a.put("mfhistory", combo(0, 0, 0, 0))
	mfOutput = strings.TrimSpace(readMFOutput(a))
	mfHistory, _ = readJSON[[]mfHistoryEntry](a.ws.path("mf_report_history.json"))
	a.refreshMFHistory()
	a.updateMF()
}

func (a *state) updateMF() {
	enabled(a.ctl("mfselect"), !mfBusy)
	for _, key := range []string{"mfanalyze", "mfexport", "mfwrite", "mfread"} {
		enabled(a.ctl(key), !mfBusy && mfInput != "")
	}
	enabled(a.ctl("mfopen"), mfReport != "")
	enabled(a.ctl("mfcompare"), !mfBusy)
	enabled(a.ctl("mfinputdir"), mfInput != "")
	enabled(a.ctl("mfoutchoose"), !mfBusy)
	enabled(a.ctl("mfoutreset"), !mfBusy && mfOutput != "")
	enabled(a.ctl("mfoutopen"), mfReport != "")
	enabled(a.ctl("mfsaveas"), mfReport != "" && !mfBusy)
	enabled(a.ctl("mflog"), mfLog != "")
	inputLabel := mfInput
	if inputLabel == "" {
		inputLabel = "请选择 H5 文件"
	}
	set(a.ctl("mfinput"), inputLabel)
	output := mfOutput
	if output == "" {
		output = "默认保存到 H5 同目录下的 MF分析结果"
		if mfInput != "" {
			output = filepath.Join(filepath.Dir(mfInput), "MF分析结果")
		}
	}
	set(a.ctl("mfoutpath"), output)
	reportLabel := mfReport
	if reportLabel == "" {
		reportLabel = "暂无当前报告"
	}
	set(a.ctl("mfreportpath"), reportLabel)
	visible(a.ctl("mfstatus"), a.page == mfPage && !mfBusy && mfStatus != "")
	set(a.ctl("mfstatus"), mfStatus)
	refresh()
}

func mfShell(verb, path string) uintptr {
	v, p := wide(verb), wide(path)
	r, _, _ := syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(ui.window, uintptr(unsafe.Pointer(v)), uintptr(unsafe.Pointer(p)), 0, 0, 1)
	return r
}

func (a *state) actMF(id int) {
	switch id {
	case mfNav:
		a.switchPage(mfPage)
	case mfNav + 17:
		if len(mfHistory) > 0 {
			mfOpenPath(mfHistory[0].Report)
		}
	case mfNav + 16, mfNav + 1:
		if id == mfNav+16 {
			a.switchPage(mfPage)
		}
		if mfBusy {
			return
		}
		if path := mfPick("选择 Fluent 保存解", "Fluent H5", "*.cas.h5;*.dat.h5", ""); path != "" {
			mfInput, mfReport, mfLog, mfStatus = path, "", "", "已选择保存解"
		}
	case mfNav + 2:
		if !mfBusy && mfInput != "" {
			a.runMF(mfInput, "", "")
		}
	case mfNav + 3:
		if mfReport != "" && mfShell("open", mfReport) <= 32 {
			alert("无法打开报告：" + mfReport)
		}
	case mfNav + 4:
		if mfBusy || mfInput == "" {
			return
		}
		if !confirm("从保存解导出 .set 需要另启兼容的 Fluent 2024 R2 会话及许可证。继续？") {
			return
		}
		if exe := mfPick("选择 Fluent 2024 R2", "Fluent", "fluent.exe", ""); exe != "" {
			a.runMF(mfInput, exe, "")
		}
	case mfNav + 5, mfNav + 6:
		if mfBusy || mfInput == "" {
			return
		}
		mfCommand(id == mfNav+6)
	case mfNav + 7:
		if mfBusy {
			return
		}
		before := mfPick("选择基准分析结果", "分析结果", "*.json;*.html;*.htm", "")
		if before == "" {
			return
		}
		if after := mfPick("选择待比较结果", "分析结果", "*.json;*.html;*.htm", filepath.Dir(before)); after != "" && !strings.EqualFold(before, after) {
			a.runMF(before, "", after)
		}
	case mfNav + 8:
		mfOpenPath(filepath.Dir(mfInput))
	case mfNav + 9:
		if mfBusy {
			return
		}
		if dir, err := chooseMFFolder(a.window, "选择 Fluent 分析报告输出目录"); err != nil {
			alert(err.Error())
		} else if dir != "" {
			a.saveMFOutput(dir)
		}
	case mfNav + 10:
		if !mfBusy {
			a.saveMFOutput("")
		}
	case mfNav + 11:
		if mfReport != "" {
			mfOpenPath(filepath.Dir(mfReport))
		}
	case mfNav + 12:
		if mfReport != "" && !mfBusy {
			if path := mfFileDialog("将当前报告另存为", "HTML 报告", "*.html", filepath.Dir(mfReport), filepath.Base(mfReport)); path != "" {
				if err := saveMFReportCopy(mfReport, path); err != nil {
					alert("另存失败：" + err.Error())
				} else {
					mfStatus = "报告副本已保存：" + path
				}
			}
		}
	case mfNav + 13:
		mfOpenPath(mfLog)
	case mfNav + 14:
		index := int(send(a.ctl("mfhistory"), CB_GETCURSEL, 0, 0))
		if index >= 0 && index < len(mfHistory) {
			entry := mfHistory[index]
			if _, err := os.Stat(entry.Report); err != nil {
				alert("历史报告无法访问：" + entry.Report)
				return
			}
			mfOpenPath(entry.Report)
		}
	case mfNav + 15:
		dir := mfOutput
		if mfInput != "" && dir == "" {
			dir = filepath.Join(filepath.Dir(mfInput), "MF分析结果")
		}
		if path := mfPick("添加已有 Fluent 报告", "HTML 报告", "*.html;*.htm", dir); path != "" {
			a.rememberMFReport(path, "")
		}
	}
	a.updateMF()
}

func mfOpenPath(path string) {
	if path != "" && path != "." && mfShell("open", path) <= 32 {
		alert("无法打开：" + path)
	}
}

func mfHistoryLabel(entry mfHistoryEntry) string {
	name := strings.TrimSuffix(filepath.Base(entry.Report), filepath.Ext(entry.Report))
	kind := "分析报告"
	if strings.HasPrefix(name, "偏流与压降对比") {
		kind, name = "对比报告", "模型对比"
	} else {
		name = strings.TrimPrefix(strings.TrimPrefix(name, "native_adaptive_"), "native_")
		if i := strings.LastIndex(name, "_"+entry.Date.Format("20060102")+"_"); i > 0 {
			name = name[:i]
		}
	}
	return entry.Date.Format("2006-01-02 15:04") + "  ·  " + kind + "  ·  " + name
}

func (a *state) refreshMFHistory() {
	list := a.ctl("mfhistory")
	send(list, 0x014B, 0, 0) // CB_RESETCONTENT
	for _, entry := range mfHistory {
		add(list, mfHistoryLabel(entry))
	}
	if len(mfHistory) == 0 {
		add(list, "暂无报告记录")
	}
	send(list, 0x014E, 0, 0) // CB_SETCURSEL
	enabled(list, len(mfHistory) != 0)
	enabled(a.ctl("mfhistoryopen"), len(mfHistory) != 0)
	enabled(a.ctl("mfhomenewest"), len(mfHistory) != 0)
}

func (a *state) rememberMFReport(path, log string) {
	entry := mfHistoryEntry{Report: path, Log: log, Date: time.Now()}
	for i, old := range mfHistory {
		if strings.EqualFold(old.Report, path) {
			if log == "" {
				entry.Log = old.Log
			}
			entry.Date = old.Date
			mfHistory = append(mfHistory[:i], mfHistory[i+1:]...)
			break
		}
	}
	mfHistory = append([]mfHistoryEntry{entry}, mfHistory...)
	if err := writeJSON(a.ws.path("mf_report_history.json"), mfHistory); err != nil {
		mfStatus += " · 历史记录保存失败：" + err.Error()
	}
	a.refreshMFHistory()
}

func readMFOutput(a *state) string {
	value, _ := readJSON[string](a.ws.path("mf_report_output.json"))
	return value
}

func (a *state) saveMFOutput(path string) {
	if err := writeJSON(a.ws.path("mf_report_output.json"), path); err != nil {
		alert("无法保存输出目录：" + err.Error())
		return
	}
	mfOutput = path
}

func saveMFReportCopy(source, destination string) error {
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(destination, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	closeErr := out.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(destination)
	}
	return err
}

func mfCommand(read bool) {
	dir := filepath.Dir(mfInput)
	verb := "write-settings"
	path := filepath.Join(dir, fmt.Sprintf("%s-%d.set", h5Stem(filepath.Base(mfInput)), time.Now().UnixNano()))
	if read {
		verb = "read-settings"
		path = matchingSettings(mfInput)
		if path == "" {
			path = mfPick("选择要读取的 .set", "Fluent 设置", "*.set", dir)
		}
		if path == "" {
			return
		}
		if _, err := verifySettingsChemkin(path); err != nil {
			alert(err.Error())
			return
		}
	}
	if strings.ContainsAny(path, "\"\r\n") {
		alert("路径包含不支持的字符。")
		return
	}
	command := fmt.Sprintf("/file/%s \"%s\"", verb, filepath.ToSlash(path))
	// CF_UNICODETEXT keeps the original Windows path characters.
	units := syscall.StringToUTF16(command)
	user := syscall.NewLazyDLL("user32.dll")
	kernel := syscall.NewLazyDLL("kernel32.dll")
	if ok, _, _ := user.NewProc("OpenClipboard").Call(ui.window); ok == 0 {
		alert("无法打开剪贴板")
		return
	}
	h, _, _ := kernel.NewProc("GlobalAlloc").Call(2, uintptr(len(units)*2))
	if h == 0 {
		user.NewProc("CloseClipboard").Call()
		alert("无法分配剪贴板内存")
		return
	}
	p, _, _ := kernel.NewProc("GlobalLock").Call(h)
	var copied uintptr
	if p != 0 {
		copy(unsafe.Slice((*uint16)(unsafe.Pointer(p)), len(units)), units)
		kernel.NewProc("GlobalUnlock").Call(h)
		if ok, _, _ := user.NewProc("EmptyClipboard").Call(); ok != 0 {
			copied, _, _ = user.NewProc("SetClipboardData").Call(13, h)
		}
	}
	user.NewProc("CloseClipboard").Call()
	if copied == 0 {
		kernel.NewProc("GlobalFree").Call(h)
		alert("复制失败")
		return
	}
	notice("已复制 Fluent 命令\n" + command)
}

func (a *state) runMF(input, executable, compare string) {
	timer := usr.NewProc("SetTimer")
	if call(timer, a.window, mfTimer, 200, 0) == 0 {
		alert("无法启动仿真分析状态监控。")
		return
	}
	mfBusy, mfStatus = true, "正在准备任务"
	mfProgressFile = ""
	mfProgress.Percent, mfProgress.Stage, mfProgress.Detail = nil, "", ""
	output := mfOutput
	ctx := context.Background()
	if executable == "" {
		ctx, mfCancel = context.WithCancel(ctx)
	}
	mfStopping = false
	a.updateMF()
	a.syncStopButton()
	a.refreshTaskCenterText()
	go func() {
		path, status, log := mfRunWorker(ctx, input, executable, compare, output)
		mfResult <- struct{ path, status, log string }{path, status, log}
	}()
}

func (a *state) pollMF() {
	select {
	case mfProgressFile = <-mfProgressPath:
	default:
	}
	select {
	case result := <-mfResult:
		call(usr.NewProc("KillTimer"), a.window, mfTimer)
		if mfCancel != nil {
			mfCancel()
			mfCancel = nil
		}
		mfStopping = false
		mfBusy, mfStatus = false, result.status
		a.syncStopButton()
		mfLog = result.log
		if result.path != "" {
			mfReport = result.path
			a.rememberMFReport(result.path, result.log)
		}
		a.updateMF()
		a.refreshTaskCenterText()
	default:
		if mfProgressFile != "" {
			data, err := os.ReadFile(mfProgressFile)
			next := mfProgress
			if err == nil && json.Unmarshal(data, &next) == nil && next.Percent != nil &&
				*next.Percent >= 0 && *next.Percent <= 100 &&
				(mfProgress.Percent == nil || *next.Percent != *mfProgress.Percent || next.Stage != mfProgress.Stage || next.Detail != mfProgress.Detail) {
				mfProgress = next
				a.refreshTaskCenterText()
				refresh()
			}
		}
	}
}

func mfRunWorker(ctx context.Context, input, executable, compare, output string) (path, status, log string) {
	self, err := os.Executable()
	if err != nil {
		return "", err.Error(), ""
	}
	base := filepath.Join(filepath.Dir(self), "fluent")
	if _, err = os.Stat(filepath.Join(base, "runtime", "python.exe")); err != nil {
		return "", "找不到同目录 fluent 运行环境", ""
	}
	jobs := filepath.Join(filepath.Dir(input), "MF分析结果")
	if output != "" && executable == "" {
		jobs = output
	}
	if err = os.MkdirAll(jobs, 0755); err != nil {
		return "", err.Error(), ""
	}
	job, err := os.MkdirTemp(jobs, "任务-")
	if err != nil {
		return "", err.Error(), ""
	}
	script := "af_h5_offline.py"
	args := []string{"--file", input, "--output-dir", filepath.Join(job, "index"), "--skip-pyfluent"}
	if executable != "" {
		script = "case_export.py"
		args = []string{"--file", input, "--output-dir", job, "--fluent", executable, "--copy-directory", filepath.Dir(input)}
	} else if compare != "" {
		script = "af_compare.py"
		args = []string{input, compare, job}
	}
	cmd := exec.CommandContext(ctx, filepath.Join(base, "runtime", "python.exe"), append([]string{"-X", "utf8", "-B", filepath.Join(base, "worker", "mf_worker.py"), script}, args...)...)
	cmd.Dir = job
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	progressPath := filepath.Join(job, "progress.json")
	mfProgressPath <- progressPath
	cmd.Env = append(os.Environ(), "PYTHONUTF8=1", "PYTHONIOENCODING=utf-8", "AUTOFLUENT_PROGRESS_FILE="+progressPath)
	log = filepath.Join(job, "分析日志.txt")
	out, err := cmd.Output()
	if e, ok := err.(*exec.ExitError); ok {
		out = append(append(out, '\n'), e.Stderr...)
	}
	_ = os.WriteFile(log, out, 0600)
	if err != nil {
		if ctx.Err() == context.Canceled {
			return "", "Fluent 分析已停止", log
		}
		return "", "处理失败，请查看分析日志", log
	}
	var reply map[string]any
	if json.Unmarshal(out, &reply) != nil || reply == nil {
		return "", "结果无法读取，请查看分析日志", log
	}
	if executable != "" {
		if p, ok := reply["case_directory_copy"].(string); ok && p != "" {
			return "", "已导出：" + p, log
		}
		return "", "请查看导出状态：" + log, log
	}
	if p, ok := reply["html_file"].(string); ok && p != "" {
		if fi, e := os.Stat(p); e == nil && fi.Mode().IsRegular() {
			return p, "报告已生成", log
		} else if e != nil {
			return "", "报告路径无法访问：" + e.Error(), log
		}
	}
	return "", "未找到报告，请查看分析日志", log
}

func (a *state) drawMF(dc uintptr, x, cw int) {
	solid(dc, x, 80, cw, 248, color(239, 246, 255), 20)
	textAt(dc, "Fluent 保存解分析", x+22, 93, cw-44, 34, 21, 700, navy)
	textAt(dc, "当前 H5 文件", x+22, 123, cw-44, 18, 11, 600, slate)
	textAt(dc, "工况文件默认使用 H5 所在目录。复制命令后到目标 Fluent 控制台执行。", x+22, 218, cw-44, 24, 12, 500, slate)
	solid(dc, x, 339, cw, 308, white, 18)
	textAt(dc, "报告输出", x+22, 349, cw-44, 26, 17, 700, navy)
	textAt(dc, "输出目录", x+22, 385, 88, 30, 12, 600, slate)
	textAt(dc, "当前报告", x+22, 432, 88, 30, 12, 600, slate)
	textAt(dc, "历史记录", x+22, 580, 88, 32, 12, 600, slate)
}
