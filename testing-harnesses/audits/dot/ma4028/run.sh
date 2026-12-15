#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
test "$(cat ma3984/run.exit)" = 0
test "$(cat ma4012/run.exit)" = 0
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3984/upstream/zeros3.go)" = f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e
test ! -f ma4028/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4028/{src,tmp,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
for f in "$PWD"/ma3984/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma4028/src/;done
# Root code is also an embed input; Go requires a regular file.
if [[ -L ma4028/src/zeros3.go ]];then rm -- ma4028/src/zeros3.go;fi
cp ma3984/upstream/zeros3.go ma4028/src/zeros3.go
test "$(git hash-object ma4028/src/zeros3.go)" = f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e
cp ma4028/ma4028_test.go ma4028/src/audit_history_prune_typed_test.go
cp ma4012/ma4012_test.go ma4028/src/zeros3_ma4012_probe_test.go
f=testing-harnesses/z4/testdata/a4-managed/lab-managed.json.gz
test "$(git hash-object "ma3984/upstream/$f")" = 835450741963d83580c19775d3ae8c379cb5f082
mkdir -p "ma4028/src/$(dirname "$f")"
ln -sfn "$PWD/ma3984/upstream/$f" "ma4028/src/$f"
python3 ma4012/acquire.py >&2
export MA4012_DATA="$PWD/ma4012/data"
cd ma4028/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3984/owner-root.json audit_history_prune_typed_test.go zeros3_ma4012_probe_test.go "$MA4012_DATA/roslyn-4.13.0.dll");$GOMAXPROCS;profile=$(sha256sum ../run.sh "$tmp/bin/go" | cut -d" " -f1)"
run_executable_phase profile-build "../raw/profile-build.log" "../tmp/profile.test" go test -c -o ../tmp/profile.test .
# Reuse finished exact profile receipts after interruption.
for fixture in clr dex; do
 for rep in 0 1; do
    for arm in setup decode; do
        name="$fixture-$rep-$arm"
        mem="../tmp/$name.mem"; cpu="../tmp/$name.cpu"
        receipt="../tmp/$name.sha256"; done_log="../raw/$name.log"
        if [[ -f "$receipt" && -f "$done_log" ]] && sha256sum -c "$receipt" >/dev/null 2>&1;then continue;fi
        rm -f -- "$mem" "$cpu" "$receipt" "$done_log"
        MA4028_FIXTURE="$fixture" MA4028_ARM="$arm" MA4028_PROFILE_CPU="$cpu" ../tmp/profile.test -test.run '^TestMA4028ManagedReplayProfile$' -test.v -test.timeout=180s -test.memprofilerate=65536 -test.memprofile="$mem" >"$done_log" 2>&1
        test "$(grep -c 'MA4028 exact' "$done_log")" = 1
        files=("$mem" "$done_log" ../tmp/profile.test)
        if [[ "$arm" == decode ]];then files+=("$cpu");fi
        sha256sum "${files[@]}" >"$receipt"
    done
    name="$fixture-$rep"
    go tool pprof -top -alloc_space -nodecount=26 -unit=bytes -base "../tmp/$name-setup.mem" ../tmp/profile.test "../tmp/$name-decode.mem" >"../raw/$name.alloc.txt"
    go tool pprof -top -cum -alloc_space -nodecount=26 -unit=bytes -base "../tmp/$name-setup.mem" ../tmp/profile.test "../tmp/$name-decode.mem" >"../raw/$name.cumulative.txt"
    go tool pprof -top -alloc_objects -nodecount=26 -base "../tmp/$name-setup.mem" ../tmp/profile.test "../tmp/$name-decode.mem" >"../raw/$name.objects.txt"
    go tool pprof -top -nodecount=22 ../tmp/profile.test "../tmp/$name-decode.cpu" >"../raw/$name.cpu.txt"
 done
done
printf '0\n' >../run.exit
