package main

import (
	"bytes"
	"net/http/httptest"
	"strings"
	"testing"
)

func sampleProcs() []Proc {
	return []Proc{
		{PID: 1, PPID: 0, Name: "systemd"},
		{PID: 10, PPID: 1, Name: "node"},
		{PID: 11, PPID: 10, Name: "node"},
		{PID: 12, PPID: 11, Name: "worker"},
		{PID: 20, PPID: 1, Name: "bash"},
	}
}

type fakeSource struct {
	procs []Proc
	err   error
}

func (f fakeSource) Snapshot() ([]Proc, error) { return f.procs, f.err }

func TestParsePPID(t *testing.T) {
	cases := []struct {
		stat string
		want int
	}{
		{"10 (node) S 1 10 10 0 -1", 1},
		{"42 (a b) S 7 42 42 0 -1", 7},
		{"42 (odd) name) R 3 42 42 0 -1", 3},
	}
	for _, tc := range cases {
		got, err := parsePPID(tc.stat)
		if err != nil {
			t.Fatalf("parsePPID(%q): %v", tc.stat, err)
		}
		if got != tc.want {
			t.Errorf("parsePPID(%q) = %d, want %d", tc.stat, got, tc.want)
		}
	}
}

func TestParsePPIDRejectsMalformed(t *testing.T) {
	if _, err := parsePPID("no parens here"); err == nil {
		t.Fatal("expected an error for a stat line without a comm field")
	}
}

func TestParsePPIDRejectsShortLine(t *testing.T) {
	if _, err := parsePPID("10 (node) S"); err == nil {
		t.Fatal("expected an error when the stat line stops early")
	}
}

func TestBuildTreeLinksChildren(t *testing.T) {
	roots := BuildTree(sampleProcs())
	if len(roots) != 1 || roots[0].Proc.PID != 1 {
		t.Fatalf("roots = %v, want a single root pid 1", pids(roots))
	}
	if got := len(roots[0].Children); got != 2 {
		t.Fatalf("root children = %d, want 2", got)
	}
	if got := roots[0].Children[0].Children[0].Children[0].Proc.Name; got != "worker" {
		t.Errorf("deepest name = %q, want worker", got)
	}
}

func pids(nodes []*Node) []int {
	out := make([]int, len(nodes))
	for i, node := range nodes {
		out[i] = node.Proc.PID
	}
	return out
}

func TestFilterKeepsAncestors(t *testing.T) {
	roots := Filter(BuildTree(sampleProcs()), "node", -1)
	if len(roots) != 1 || roots[0].Proc.Name != "systemd" {
		t.Fatalf("roots = %v, want the systemd ancestor", pids(roots))
	}
	child := roots[0].Children[0]
	if child.Proc.PID != 10 || len(child.Children) != 1 {
		t.Fatalf("child = %d with %d children, want pid 10 with 1", child.Proc.PID, len(child.Children))
	}
	if got := child.Children[0].Children; len(got) != 0 {
		t.Errorf("worker should be pruned, got %d children", len(got))
	}
}

func TestFilterDepthLimit(t *testing.T) {
	roots := Filter(BuildTree(sampleProcs()), "", 0)
	if len(roots) != 1 || len(roots[0].Children) != 0 {
		t.Fatalf("depth 0 should keep only the root, got %d roots", len(roots))
	}
	roots = Filter(BuildTree(sampleProcs()), "", 1)
	if got := len(roots[0].Children); got != 2 {
		t.Errorf("depth 1 children = %d, want 2", got)
	}
}

func TestFilterNegativeDepthIsUnlimited(t *testing.T) {
	roots := Filter(BuildTree(sampleProcs()), "", -1)
	if len(roots) != 1 {
		t.Fatalf("roots = %d, want 1", len(roots))
	}
	worker := roots[0].Children[0].Children[0].Children[0]
	if worker.Proc.Name != "worker" {
		t.Errorf("deepest node = %q, want worker", worker.Proc.Name)
	}
}

func TestRenderIndentation(t *testing.T) {
	roots := Filter(BuildTree(sampleProcs()), "node", -1)
	var buf bytes.Buffer
	if err := Render(&buf, roots); err != nil {
		t.Fatalf("render: %v", err)
	}
	want := "systemd (1)\n`- node (10)\n   `- node (11)\n"
	if buf.String() != want {
		t.Errorf("render output %q, want %q", buf.String(), want)
	}
}

func TestTreeHandlerJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/?name=node&depth=1", nil)
	TreeHandler(fakeSource{procs: sampleProcs()}).ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "\"pid\": 10") {
		t.Errorf("body missing pid 10: %s", body)
	}
	if strings.Contains(body, "\"pid\": 11") {
		t.Errorf("body should stop at depth 1: %s", body)
	}
}

func TestTreeHandlerRejectsBadDepth(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/?depth=deep", nil)
	TreeHandler(fakeSource{procs: sampleProcs()}).ServeHTTP(rec, req)
	if rec.Code != 400 {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}
