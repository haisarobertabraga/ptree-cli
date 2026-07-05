package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
)

// Render writes one indented line per process.
func Render(w io.Writer, roots []*Node) error {
	for _, root := range roots {
		if err := renderNode(w, root, "", true, true); err != nil {
			return err
		}
	}
	return nil
}

func renderNode(w io.Writer, node *Node, prefix string, isLast, isRoot bool) error {
	line := prefix
	if !isRoot {
		if isLast {
			line += "`- "
		} else {
			line += "|- "
		}
	}
	if _, err := fmt.Fprintf(w, "%s%s (%d)\n", line, node.Proc.Name, node.Proc.PID); err != nil {
		return err
	}
	childPrefix := prefix
	if !isRoot {
		if isLast {
			childPrefix += "   "
		} else {
			childPrefix += "|  "
		}
	}
	for i, child := range node.Children {
		if err := renderNode(w, child, childPrefix, i == len(node.Children)-1, false); err != nil {
			return err
		}
	}
	return nil
}

type jsonNode struct {
	PID      int        `json:"pid"`
	PPID     int        `json:"ppid"`
	Name     string     `json:"name"`
	Children []jsonNode `json:"children,omitempty"`
}

func toJSON(nodes []*Node) []jsonNode {
	out := make([]jsonNode, 0, len(nodes))
	for _, node := range nodes {
		out = append(out, jsonNode{
			PID:      node.Proc.PID,
			PPID:     node.Proc.PPID,
			Name:     node.Proc.Name,
			Children: toJSON(node.Children),
		})
	}
	return out
}

// TreeHandler serves the filtered tree as JSON.
func TreeHandler(source Snapshotter) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		depth := -1
		if raw := query.Get("depth"); raw != "" {
			parsed, err := strconv.Atoi(raw)
			if err != nil {
				http.Error(w, "depth must be an integer", http.StatusBadRequest)
				return
			}
			depth = parsed
		}
		procs, err := source.Snapshot()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		roots := Filter(BuildTree(procs), query.Get("name"), depth)
		w.Header().Set("Content-Type", "application/json")
		encoder := json.NewEncoder(w)
		encoder.SetIndent("", "  ")
		encoder.Encode(toJSON(roots))
	})
}
