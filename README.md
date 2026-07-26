# ptree-cli

`ptree` renders the process table as a tree so the parent chain stays visible
when a process spawns helpers. It reads `/proc` directly and needs no daemon.

## Why

`ps` prints a flat list. When a runaway `node` forks workers two levels down,
the flat list hides the shape of the problem. `ptree` keeps the chain and lets
you cut it down by name and depth.

## Behaviour

- Roots are processes whose parent is missing from the table, usually pid 1.
- `--name` matches the `comm` field exactly, ignoring case.
- A matching process keeps its ancestors so the path stays readable.
- `--depth` counts edges below each root; `0` prints roots only.
- Children are sorted by pid, so repeated runs produce the same output.
- Processes that exit mid-scan are skipped instead of aborting the walk.
- `--http` serves the same filtered tree as JSON on the given address.

## Usage

    go build -o ptree .
    ./ptree --name node --depth 3

    systemd (1)
    `- node (4821)
       `- node (4830)
          `- worker (4833)

Serve it over HTTP:

    ./ptree --http 127.0.0.1:8080
    curl 'http://127.0.0.1:8080/?name=node&depth=2'

## Caveats

- Linux only; it expects a mounted `proc` filesystem.
- The output is a snapshot, and pids can be reused between scans.
- The kernel truncates `comm` to 15 characters, so long names never match.
- No cpu or memory sorting; the walk is purely structural.

## Tests

    go test ./...
