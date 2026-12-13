#!/bin/sh
# build_prof.sh SRC OUT: profiling binary of SRC/zeros3.go with DF86's pprof shim (DF86_PPROF, DF86_CPUPROF).
set -e; d=$(mktemp -d); cp "$1/zeros3.go" "$1/go.mod" "$d/"; cp "$(dirname "$0")/pprof_shim.go.txt" "$d/prof.go"
sed -i 's/^func main() {$/func zeros3Main() {/' "$d/zeros3.go"
(cd "$d" && CGO_ENABLED=0 go build -o "$2" .); rm -r "$d"
