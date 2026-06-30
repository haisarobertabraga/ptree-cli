package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "ptree:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	flags := flag.NewFlagSet("ptree", flag.ContinueOnError)
	name := flags.String("name", "", "keep only processes whose comm matches this name")
	depth := flags.Int("depth", -1, "maximum depth below each root; -1 means unlimited")
	addr := flags.String("http", "", "serve the tree as JSON on this address instead of printing")
	procRoot := flags.String("proc", "/proc", "path to the proc filesystem")
	if err := flags.Parse(args); err != nil {
		return err
	}
	source := ProcFS{Root: *procRoot}
	if *addr != "" {
		return http.ListenAndServe(*addr, TreeHandler(source))
	}
	procs, err := source.Snapshot()
	if err != nil {
		return err
	}
	return Render(os.Stdout, Filter(BuildTree(procs), *name, *depth))
}
