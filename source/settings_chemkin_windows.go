package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"unicode/utf8"
	"unsafe"
)

// Fluent may serialize the mixture name as either a symbol or a string.
var chemkinReference = regexp.MustCompile(`(?m)^[ \t]*\(chemkin-names[ \t]+\([ \t]*(?:"[^"\r\n]*"|[^\s()"]+)[ \t]*([^\r\n]*)`)
var settingsQuotedValue = regexp.MustCompile(`"([^"\r\n]*)"`)

func verifySettingsChemkin(path string) (bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return false, fmt.Errorf("无法读取 .set：%w", err)
	}
	refs := chemkinReference.FindAllSubmatch(data, -1)
	if len(refs) == 0 {
		return false, nil
	}
	var missing []string
	for _, group := range refs {
		for _, match := range settingsQuotedValue.FindAllSubmatch(group[1], -1) {
			if len(bytes.TrimSpace(match[1])) == 0 {
				continue
			}
			name := decodeSettingsPath(match[1])
			if !filepath.IsAbs(name) {
				missing = append(missing, name+"（相对路径，目标 Fluent 工作目录未知）")
				continue
			}
			info, statErr := os.Stat(name)
			if statErr != nil || !info.Mode().IsRegular() || info.Size() == 0 {
				missing = append(missing, name)
			}
		}
	}
	if len(missing) != 0 {
		return true, fmt.Errorf("此 .set 的 Chemkin 引用无法确认。请在原算例中确认机理文件，并重新导出 .set。\r\n\r\n%s", strings.Join(missing, "\r\n"))
	}
	return true, nil
}

func decodeSettingsPath(data []byte) string {
	if utf8.Valid(data) {
		return string(data)
	}
	decoded := make([]uint16, len(data))
	convert := syscall.NewLazyDLL("kernel32.dll").NewProc("MultiByteToWideChar")
	n, _, _ := convert.Call(0, 0, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), uintptr(unsafe.Pointer(&decoded[0])), uintptr(len(decoded)))
	if n == 0 {
		return string(data)
	}
	return syscall.UTF16ToString(decoded[:n])
}

func verifyChemkinReferences(path string) error {
	_, err := verifySettingsChemkin(path)
	return err
}
