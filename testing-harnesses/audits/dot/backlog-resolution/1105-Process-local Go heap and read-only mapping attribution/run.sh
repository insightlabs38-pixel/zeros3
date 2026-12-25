#!/bin/bash
set -euo pipefail
W="$1";G="$2";Q="$W/pressure1105-study";export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOCACHE=/tmp/zs135-gocache
B=/tmp/zs-pressure1105; go build -o "$B" "$Q/probe.go"
{ go version; for trial in 0 1 2; do for mode in heap mmap read; do echo "TRIAL $trial $mode"; "$B" "$mode" "$W/ext94/exact-image-cache/imageA.ext4.gz"; done; done; } > "$Q/panel.txt"; rm -f "$B"
