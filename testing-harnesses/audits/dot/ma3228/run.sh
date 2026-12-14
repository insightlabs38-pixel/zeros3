#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3228/run.exit || exit 0
. ./run-tools/run_phase.sh
for stage in ma3209 ma3215;do test "$(cat "$stage/run.exit")" = 0;done
test "$(git hash-object ma3209/src/zeros3.go)" = "$(cat ma3209/raw/engine.blob)"
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2600000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3228/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
owner="$r/ma3121/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3228/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3228/src/$n";done
test ! -L ma3228/src/zeros3.go
python3 ma3228/generate.py ma3209/src/zeros3.go ma3228/tmp/unstamped.go
python3 ma3228/build-test.py ma3209/src/zeros3.go ma3228/tmp/unstamped.go ma3215/ma3215_test.go ma3228/src/audit_small_pin_test.go
cp ma3228/native_test.go ma3228/src/audit_fresh_root_transition_test.go
cp ma3209/native_test.go ma3228/src/audit_point_walk_test.go
gofmt -w ma3228/tmp/unstamped.go ma3228/src/audit_*_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma3228/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma3228/raw/engine.blob ]] || [[ "$(git hash-object ma3228/src/zeros3.go)" != "$(cat ma3228/raw/engine.blob)" ]];then
 cp ma3228/tmp/unstamped.go ma3228/src/zeros3.go
 rm -f ma3228/raw/stamp.log.stamp.sha256
 (cd ma3228/src; python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma3228/src/zeros3.go >ma3228/raw/engine.blob
fi
old=ma3228/sealed-df9596-bounded-pin-point-proof.patch
back=ma3228/reverse-df9596-bounded-pin-point-proof.patch
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma3228/src/zeros3.go || [[ $? == 1 ]]) >"$old"
(diff -u --label a/zeros3.go --label b/zeros3.go ma3228/src/zeros3.go "$owner" || [[ $? == 1 ]]) >"$back"
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <"$old" >ma3228/raw/reapply.log
cmp "$tmp/zeros3.go" ma3228/src/zeros3.go
patch --batch --fuzz=0 "$tmp/zeros3.go" <"$back" >>ma3228/raw/reapply.log
cmp "$tmp/zeros3.go" "$owner"
printf 'MA3228 exact forward and inverse\n' >>ma3228/raw/reapply.log
cd ma3228/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*_test.go);$GOMAXPROCS"
targets='^(TestMA3228(FailureParity|DeriveDeltaBetweenRoutingAndProof)|TestMA3209PointLengthUsesWalkedRoot|TestAuthority(CopyAndRestoreOfBodyOnlyContent|GCFailsClosedOnMissingBase)|TestDF45ProducerIdentity)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=440s
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -count=1 -timeout=510s
run_phase timing ../raw/timing.log go test -short -v -run '^TestMA3228ThresholdTrace$' -count=1 -timeout=250s
python3 ../../run-tools/compare-heldout-pairs.py ../raw/timing.log --tag MA3228_RESULT --counts 180 --metrics alloc,cpu_ns,elapsed_ns --proof exact,pieces --arms 1,2 >../raw/paired.json
for p in focus race;do
 test "$(grep -c 'MA3228 exact fresh delta proof then full bytes' "../raw/$p.log")" = 2
 grep -q '^--- PASS: TestMA3228FailureParity' "../raw/$p.log"
done
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
file ../tmp/build-{amd64,arm64} >../raw/build-artifacts.txt
sha256sum ../tmp/build-{amd64,arm64} >>../raw/build-artifacts.txt
printf '0\n' >../run.exit
