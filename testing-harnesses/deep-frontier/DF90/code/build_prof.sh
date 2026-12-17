#!/bin/sh
# build_prof.sh SRC_ZEROS3_GO OUT: profiling binary of the given zeros3.go with the DF90 shim.
set -e; d=$(mktemp -d); cp "$1" "$d/zeros3.go"; cp "$(dirname "$0")/../../../../go.mod" "$d/"; cp "$(dirname "$0")/prof_shim.go.txt" "$d/prof.go"
sed -i 's/^func main() {$/func zeros3Main() {/' "$d/zeros3.go"
(cd "$d" && CGO_ENABLED=0 go build -o "$2" .); rm -r "$d"
