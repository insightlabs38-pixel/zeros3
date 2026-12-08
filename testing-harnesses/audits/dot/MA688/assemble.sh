#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
export PATH="$d/toolchain/go/bin:$PATH" GOTOOLCHAIN=local GOCACHE="$d/cache" GOMAXPROCS=2 GOFLAGS="-p=1 -buildvcs=false"
printf '%s  %s\n' 6447a76ce30a1157efd4e10db0c859e9767ec2ea5e5c7bee94d5de5632d0a520 ma675/source/zeros3.go | sha256sum -c -
mkdir -p ma688/tmp
python3 ma670/prepare.py ma675/source/zeros3.go ma688/tmp/stock-writer.go
gofmt -w ma688/tmp/stock-writer.go
python3 ma674/prepare.py ma688/tmp/stock-writer.go ma688/tmp/typed-writer.go
gofmt -w ma688/tmp/typed-writer.go
python3 ma676/prepare.py ma688/tmp/typed-writer.go ma688/tmp/both-probes.go
gofmt -w ma688/tmp/both-probes.go
python3 ma679/prepare.py ma688/tmp/both-probes.go ma688/source/zeros3.go
gofmt -w ma688/source/zeros3.go
