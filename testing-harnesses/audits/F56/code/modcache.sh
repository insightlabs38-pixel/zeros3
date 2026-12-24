#!/bin/bash
# modcache.sh MODULE OUTDIR VERSION...: a CI-style dependency cache per version: the module's source from the Go module
# proxy, `go mod download` of what its go.mod lists into a fresh GOMODCACHE, then `tar -czf` of that cache with
# GNU tar and gzip (as actions/cache or a Dockerfile layer would make it). Nothing of the module is built or run.
set -eu
mod=$1; out=$2; shift 2
mkdir -p "$out"
for v in "$@"; do
  w=$(mktemp -d /tmp/f56mc.XXXX)
  esc=$(echo "$mod" | sed -E 's/([A-Z])/!\L\1/g')
  curl -sf --max-time 300 -o $w/src.zip "https://proxy.golang.org/$esc/@v/$v.zip"
  (cd $w && python3 -I -c "import zipfile; zipfile.ZipFile('src.zip').extractall('src')")
  d=$(find $w/src -maxdepth 6 -name go.mod -printf '%h\n' | awk '{print length, $0}' | sort -n | head -1 | cut -d' ' -f2)
  (cd "$d" && GOMODCACHE=$w/gomod GOTOOLCHAIN=local GOPROXY=https://proxy.golang.org GOFLAGS=-modcacherw timeout 900 go mod download 2>&1 | tail -2)
  (cd $w && tar -czf "$out/$(basename $mod)-$v.tar.gz" gomod)
  ls -l "$out/$(basename $mod)-$v.tar.gz" | awk '{print $5, $9}'
  chmod -R u+w $w; rm -rf $w
done
