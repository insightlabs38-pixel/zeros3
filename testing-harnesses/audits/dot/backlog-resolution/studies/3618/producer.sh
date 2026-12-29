#!/usr/bin/env bash
set -euo pipefail
base=/workspace/scratch/59970b1bf780
dir="$base/zs-bcj-cross3618";mkdir -p "$dir"
go="$base/zs-dot.xdz0Ui/toolchain/go/bin/go"
export GOTOOLCHAIN=local GOPROXY=off CGO_ENABLED=0 GOOS=linux GOMAXPROCS=2
for arch in arm64 riscv64;do
 export GOARCH="$arch" GOCACHE="$dir/cache-$arch"
 "$go" build -p=2 -trimpath -o "$dir/gofmt-$arch-a" cmd/gofmt
 "$go" build -p=2 -trimpath -o "$dir/gofmt-$arch-b" cmd/gofmt
 cmp "$dir/gofmt-$arch-a" "$dir/gofmt-$arch-b"
 rm -rf "$GOCACHE"
done
"$go" version >"$dir/go-version.txt"
