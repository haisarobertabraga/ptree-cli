package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Proc is one entry from the process table.
type Proc struct {
	PID  int
	PPID int
	Name string
}

// Node links a process to its direct children.
type Node struct {
	Proc     Proc
	Children []*Node
}

// Snapshotter returns a flat process table.
type Snapshotter interface {
	Snapshot() ([]Proc, error)
}

// ProcFS reads processes from a mounted proc filesystem.
type ProcFS struct {
	Root string
}

func (p ProcFS) root() string {
	if p.Root == "" {
		return "/proc"
	}
	return p.Root
}

// Snapshot lists every numeric entry below the proc root.
func (p ProcFS) Snapshot() ([]Proc, error) {
	root := p.root()
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", root, err)
	}
	procs := make([]Proc, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}
		proc, err := readProc(root, pid)
		if err != nil {
			continue
		}
		procs = append(procs, proc)
	}
	sort.Slice(procs, func(i, j int) bool { return procs[i].PID < procs[j].PID })
	return procs, nil
}

func readProc(root string, pid int) (Proc, error) {
	dir := filepath.Join(root, strconv.Itoa(pid))
	comm, err := os.ReadFile(filepath.Join(dir, "comm"))
	if err != nil {
		return Proc{}, err
	}
	stat, err := os.ReadFile(filepath.Join(dir, "stat"))
	if err != nil {
		return Proc{}, err
	}
	ppid, err := parsePPID(string(stat))
	if err != nil {
		return Proc{}, err
	}
	return Proc{PID: pid, PPID: ppid, Name: strings.TrimSpace(string(comm))}, nil
}

// parsePPID reads the parent pid from a stat line. The comm field sits inside
// parentheses and may contain spaces, so scanning starts after the last ")".
func parsePPID(stat string) (int, error) {
	end := strings.LastIndex(stat, ")")
	if end < 0 || end+1 >= len(stat) {
		return 0, errors.New("malformed stat line")
	}
	fields := strings.Fields(stat[end+1:])
	if len(fields) < 2 {
		return 0, errors.New("short stat line")
	}
	return strconv.Atoi(fields[1])
}

// BuildTree links processes by parent pid and returns the sorted roots.
func BuildTree(procs []Proc) []*Node {
	nodes := make(map[int]*Node, len(procs))
	for _, proc := range procs {
		nodes[proc.PID] = &Node{Proc: proc}
	}
	roots := make([]*Node, 0, len(nodes))
	for _, proc := range procs {
		node := nodes[proc.PID]
		parent, ok := nodes[proc.PPID]
		if !ok || proc.PPID == proc.PID {
			roots = append(roots, node)
			continue
		}
		parent.Children = append(parent.Children, node)
	}
	sortNodes(roots)
	return roots
}

func sortNodes(nodes []*Node) {
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].Proc.PID < nodes[j].Proc.PID })
	for _, node := range nodes {
		sortNodes(node.Children)
	}
}

// Filter keeps matching processes plus the ancestors that lead to them.
// A negative maxDepth means no limit; zero keeps only the roots.
func Filter(roots []*Node, name string, maxDepth int) []*Node {
	needle := strings.ToLower(strings.TrimSpace(name))
	out := make([]*Node, 0, len(roots))
	for _, root := range roots {
		if kept := filterNode(root, needle, maxDepth, 0); kept != nil {
			out = append(out, kept)
		}
	}
	return out
}

func filterNode(node *Node, needle string, maxDepth, depth int) *Node {
	clone := &Node{Proc: node.Proc}
	if maxDepth < 0 || depth < maxDepth {
		for _, child := range node.Children {
			if kept := filterNode(child, needle, maxDepth, depth+1); kept != nil {
				clone.Children = append(clone.Children, kept)
			}
		}
	}
	matches := needle == "" || strings.ToLower(node.Proc.Name) == needle
	if matches || len(clone.Children) > 0 {
		return clone
	}
	return nil
}
