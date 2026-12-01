package main

import (
	"strings"
	"testing"
)

func TestR815UnappliedGlobalCannotLookPublished(t *testing.T) {
	s := &Snapshot{Mesh: map[string]any{"ElementSize": "12 [mm]"}}
	if reason := globalSizePublishIssue(s, "9"); !strings.Contains(reason, "应用全局") {
		t.Fatal("unapplied edit not explained", reason)
	}
	if reason := globalSizePublishIssue(s, "12"); reason != "" {
		t.Fatal(reason)
	}
	if reason := globalSizePublishIssue(s, "NaN"); reason == "" {
		t.Fatal("invalid input silently ignored")
	}
	s.Mesh["ElementSize"] = "0 [mm]"
	if reason := globalSizePublishIssue(s, "自动/未取得"); reason != "" {
		t.Fatal("automatic global incorrectly blocked", reason)
	}
}
