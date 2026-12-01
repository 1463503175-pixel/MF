package main

import (
	"encoding/json"
	"math"
	"os"
	"strings"
	"testing"
)

func TestR814VerifiedCylinderSeparatesThinAndHole(t *testing.T) {
	s := &Snapshot{GeometryUnit: "mm", Mesh: map[string]any{"ElementSize": "12 [mm]"}, Faces: []Face{
		{ID: 1, Area: 2 * math.Pi * 1 * 2, Type: "Cylinder", FullCircleRadii: []float64{1, 1}, BoundaryEdgeCount: 2},
		{ID: 2, Area: 2 * math.Pi * 50 * 1, Type: "Cylinder", FullCircleRadii: []float64{50, 50}, BoundaryEdgeCount: 2}}, Named: []Named{{Name: "AM_孔壁01", IDs: []int{1}}, {Name: "AM_侧面01", IDs: []int{2}}}}
	a := recommendNamedSizes(s, 12)
	by := map[string]NamedAdvice{}
	for _, x := range a {
		by[x.Name] = x
	}
	if by["AM_侧面01"].MM > 0.5 {
		t.Fatalf("thin side not recognized: %+v", a)
	}
	if by["AM_孔壁01"].MM < 1 {
		t.Fatalf("small hole unnecessarily tiny: %+v", a)
	}
	if len(groupAdvice(a, map[string]float64{"AM_孔壁01": 1, "AM_侧面01": 1})) != 2 {
		t.Fatal("different features merged")
	}
	s.GeometryUnit = "m"
	for i := range s.Faces {
		s.Faces[i].Area /= 1e6
		for j := range s.Faces[i].FullCircleRadii {
			s.Faces[i].FullCircleRadii[j] /= 1000
		}
	}
	b := recommendNamedSizes(s, 12)
	if a[0].MM != b[0].MM || a[1].MM != b[1].MM {
		t.Fatal("unit mismatch")
	}
}
func TestR814MixedSizeDoesNotPretendUniform(t *testing.T) {
	g := groupAdvice([]NamedAdvice{{Name: "A", MM: 11.7}, {Name: "B", MM: 12}}, nil)
	if len(g) != 1 || !strings.Contains(g[0].Label, "混合尺寸") {
		t.Fatalf("misleading header: %+v", g)
	}
}
func TestR814SendDraftSurvivesWithBoundarySizes(t *testing.T) {
	s := &Snapshot{Project: "P", Fingerprint: "G"}
	n := []Named{{Name: "inlet", IDs: []int{1}}}
	p, e := makeSavedNamedProfile(s, n, map[string]float64{"inlet": 2}, nil, map[string]bool{"inlet": true})
	if e != nil || p.Selections["inlet"].SendToSolver == nil {
		t.Fatal("lost transfer choice", e)
	}
	active, _, _, e := restoreSavedNamedProfile(p, s, n)
	if e != nil || active["inlet"] != 2 {
		t.Fatal("lost manual boundary size")
	}
}

func TestR814ActualGlobalSmallAndScientificQuantity(t *testing.T) {
	for raw, want := range map[string]float64{"0.4 [mm]": 0.4, "1e-3 [m]": 1, ".5 [mm]": 0.5} {
		s := &Snapshot{Mesh: map[string]any{"ElementSize": raw}}
		if got := displayedGlobalMM(s, 0); got != want {
			t.Fatalf("%s: got %g want %g", raw, got, want)
		}
	}
}

func TestR814ReportsActualGlobalAndTransferChanges(t *testing.T) {
	w := Workspace{Dir: t.TempDir()}
	r := Result{Phase: "set_global_size", Status: "ok", Summary: json.RawMessage(`{"global_size_before":"12 [mm]","global_size_after":"9 [mm]","solver_transfer":[{"name":"AM_圆柱面01","send_to_solver":true}]}`)}
	path, e := w.SaveHTMLReport(nil, r)
	if e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	for _, want := range []string{"12 [mm]", "9 [mm]", "AM_圆柱面01", "发送给求解器"} {
		if !strings.Contains(string(b), want) {
			t.Fatal("report missing", want)
		}
	}
}

func TestR814ThinGroupProtectsSmallestWidthAndWarnsBelowFloor(t *testing.T) {
	s := &Snapshot{GeometryUnit: "mm", Mesh: map[string]any{"ElementSize": "12mm"}, Named: []Named{{Name: "AM_薄侧面", IDs: []int{1, 2, 3}}}}
	for i, height := range []float64{1, 2, 3} {
		s.Faces = append(s.Faces, Face{ID: i + 1, Type: "Cylinder", Area: 2 * math.Pi * 50 * height, FullCircleRadii: []float64{50, 50}, BoundaryEdgeCount: 2})
	}
	a := recommendNamedSizes(s, 12)
	if a[0].MM > 0.5 {
		t.Fatal("minimum width lost", a)
	}
	s.Faces[0].Area = 2 * math.Pi * 50 * 0.1
	a = recommendNamedSizes(s, 12)
	if !strings.Contains(a[0].Reason, "下限") || a[0].Eligible {
		t.Fatal("hidden lower-limit conflict", a)
	}
}
