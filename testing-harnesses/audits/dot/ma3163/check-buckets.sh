#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=1 GOFLAGS="-p=1 -buildvcs=false"
mkdir -p ma3163/tmp
cd ma3163
python3 - <<'PY'
from pathlib import Path
s=Path("profile_test.go").read_text()
a=s.index("type ma3163Stack")
b=s.index("func ma3163ManifestStack",a)
c=s.index("//go:noinline\nfunc ma3163ProfileSizeClass",b)
d=s.index("func TestMA3163ReleaseAllocationAttribution",c)
unit=s[c:d]
old='''		first, _ := frames.Next()
		if strings.HasSuffix(first.Function, ".ma3163ProfileSizeClass") {
			combined += v.bytes - pre[k].bytes
		}'''
new='''        for {
            fr,more:=frames.Next()
            if strings.HasSuffix(fr.Function,".ma3163ProfileSizeClass"){
                combined+=v.bytes-pre[k].bytes
                break
            }
            if !more{break}
        }'''
assert unit.count(old)==1
Path("tmp/buckets_test.go").write_text('package main\nimport("runtime";"strings";"testing")\n'+s[a:b]+unit.replace(old,new))
PY
gofmt -w tmp/buckets_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum profile_test.go tmp/buckets_test.go);$GOMAXPROCS;profilerate=1"
run_phase buckets raw/buckets.log go test -v -run '^TestMA3163AggregatesSameStackSizeClasses$' -memprofilerate=1 -count=1 -timeout=60s tmp/buckets_test.go
grep -q 'MA3163 exact aggregated same-stack bytes=786432' raw/buckets.log
