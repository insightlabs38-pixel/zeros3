#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
test "$(cat ma3984/run.exit)" = 0
test "$(cat ma4004/run.exit)" = 0
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3984/upstream/zeros3.go)" = f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e
test ! -f ma4018/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4018/{src,tmp,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
for f in "$PWD"/ma3984/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma4018/src/;done
# Root code is also an embed input; Go requires a regular file.
if [[ -L ma4018/src/zeros3.go ]];then rm -- ma4018/src/zeros3.go;fi
cp ma3984/upstream/zeros3.go ma4018/src/zeros3.go
test "$(git hash-object ma4018/src/zeros3.go)" = f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e
cp ma4018/ma4018_test.go ma4018/src/audit_history_prune_typed_test.go
cd ma4018/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3984/owner-root.json audit_history_prune_typed_test.go);$GOMAXPROCS;profile=$(sha256sum ../run.sh "$tmp/bin/go" | cut -d" " -f1)"
run_executable_phase profile-build "../raw/profile-build.log" "../tmp/profile.test" go test -c -o ../tmp/profile.test .
# Resumption keeps immutable process profiles locally when their hashes match.
for rep in 0 1; do
    arms=(setup stock no-zn7)
    if ((rep==1));then arms=(setup no-zn7 stock);fi
    for arm in "${arms[@]}";do
        name="$rep-$arm"
        mem="../tmp/$name.mem"
        cpu="../tmp/$name.cpu"
        receipt="../tmp/$name.sha256"
        done_log="../raw/$name.log"
        if [[ -f "$receipt" && -f "$done_log" ]] && sha256sum -c "$receipt" >/dev/null 2>&1;then continue;fi
        rm -f -- "$mem" "$cpu" "$receipt" "$done_log"
        MA4018_ARM="$arm" ../tmp/profile.test -test.run '^TestMA4018PlannerProfile$' -test.v -test.timeout=180s -test.memprofile="$mem" -test.cpuprofile="$cpu" >"$done_log" 2>&1
        test "$(grep -c 'MA4018 exact' "$done_log")" = 1
        sha256sum "$mem" "$cpu" "$done_log" ../tmp/profile.test >"$receipt"
    done
    for arm in stock no-zn7;do
        go tool pprof -top -alloc_space -nodecount=26 -unit=bytes -base "../tmp/$rep-setup.mem" ../tmp/profile.test "../tmp/$rep-$arm.mem" >"../raw/$rep-$arm.alloc.txt"
        go tool pprof -top -cum -alloc_space -nodecount=26 -unit=bytes -base "../tmp/$rep-setup.mem" ../tmp/profile.test "../tmp/$rep-$arm.mem" >"../raw/$rep-$arm.cumulative.txt"
        go tool pprof -top -nodecount=22 ../tmp/profile.test "../tmp/$rep-$arm.cpu" >"../raw/$rep-$arm.cpu.txt"
    done
done
printf '0\n' >../run.exit
