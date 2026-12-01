package main

import (
	"os"
	"path/filepath"
	"strings"
)

func h5Stem(name string) string {
	for _, suffix := range []string{".cas.h5", ".dat.h5"} {
		if strings.HasSuffix(strings.ToLower(name), suffix) {
			return name[:len(name)-len(suffix)]
		}
	}
	return name
}

func matchingSettings(selected string) string {
	dir := filepath.Dir(selected)
	stem := strings.ToLower(h5Stem(filepath.Base(selected)))
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	var match string
	for _, entry := range entries {
		name := strings.ToLower(entry.Name())
		if !entry.Type().IsRegular() || !strings.HasSuffix(name, ".set") ||
			(name != stem+".set" && !strings.HasPrefix(name, stem+"-")) {
			continue
		}
		if match != "" {
			return ""
		}
		match = filepath.Join(dir, entry.Name())
	}
	return match
}
