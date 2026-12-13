#!/bin/sh
# build.sh SRC OUT: profiling binary of SRC/zeros3.go
set -e; d=$(mktemp -d); cp "$1/zeros3.go" "$1/go.mod" /tmp/df86/prof/prof.go "$d/"
sed -i 's/^func main() {$/func zeros3Main() {/' "$d/zeros3.go"
(cd "$d" && go build -o "$2" .); rm -r "$d"
