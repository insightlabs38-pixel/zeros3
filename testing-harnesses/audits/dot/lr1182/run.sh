#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; root="$PWD"; d="$(dirname "$root")"
exec 7>resume-df123124-queue.lock; flock -w 1800 7
exec 8>resume-df103-current.lock; flock -w 1800 8
exec 9>native-stage-0329.lock; flock -w 1800 9
base="$root/owner-df123124/upstream/zeros3.go"
test "$(git hash-object "$base")" = 9ad1f5781e42094dc7573beacee8df0a469fac7a
mkdir -p lr1182/raw
t="$(mktemp -d /tmp/zs-json-prevalidate.XXXXXX)"
trap 'rm -rf -- "$t"' EXIT
export GO111MODULE=off GOCACHE="$d/cache" GOTOOLCHAIN=local GOMAXPROCS=2 PATH="$d/toolchain/go/bin:$PATH" GOFLAGS="-p=1 -buildvcs=false"
python3 - "$base" "$t/owner_subset.go" <<'PY'
from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
out=['package main','import ("errors";"fmt";"io";"net/http")']
for part in ('type syncChunkDescriptor struct','type syncObjectDescriptor struct','func readPeerBody('):
    i=s.index(part);j=s.index('\n}',i)+2
    out.append(s[i:j])
for part in ('const maxPeerResponseBytes =','var errPeerResponseTooLarge ='):
    i=s.index(part)
    out.append(s[i:s.index('\n',i)])
b.write_text('\n\n'.join(out)+'\n')
PY
cp lr1182/probe_test.go "$t"
. ./run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr1182/probe_test.go "$t/owner_subset.go" |cut -d' ' -f1 |tr '\n' ';')"
out="$root/lr1182/raw"
(cd "$t"
 run_phase go-capability "$out/go-capability.log" bash -c 'go version; go env GOEXPERIMENT; go list -e -f "{{.ImportPath}} gofiles={{len .GoFiles}} error={{.Error}}" encoding/json/v2'
 run_phase decode-experiment "$out/decode-experiment.log" env GOEXPERIMENT=jsonv2 go test -v -count=3 -benchtime=80ms -run '^TestLR1182' -bench '^BenchmarkLR1182$'
)
