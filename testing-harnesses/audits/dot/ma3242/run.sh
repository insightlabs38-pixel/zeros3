#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3242/run.exit || exit 0
. ./run-tools/run_phase.sh
for stage in ma3236;do test "$(cat "$stage/run.exit")" = 0;done
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2600000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3242/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
owner="$r/ma3121/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3242/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3242/src/$n";done
test ! -L ma3242/src/zeros3.go
python3 ma3242/generate.py "$owner" ma3242/tmp/unstamped.go
python3 ma3242/build-test.py ma3236/ma3236_test.go ma3242/src/audit_cli_stats_test.go
cp ma3242/native_test.go ma3242/src/audit_stats_bucket_union_test.go
gofmt -w ma3242/tmp/unstamped.go ma3242/src/audit_*_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma3242/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma3242/raw/engine.blob ]] || [[ "$(git hash-object ma3242/src/zeros3.go)" != "$(cat ma3242/raw/engine.blob)" ]];then
 cp ma3242/tmp/unstamped.go ma3242/src/zeros3.go
 rm -f ma3242/raw/stamp.log.stamp.sha256
 (cd ma3242/src; python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma3242/src/zeros3.go >ma3242/raw/engine.blob
fi
old=ma3242/sealed-df9596-stats-no-duplicate-namespace.patch
back=ma3242/reverse-df9596-stats-no-duplicate-namespace.patch
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma3242/src/zeros3.go || [[ $? == 1 ]]) >"$old"
(diff -u --label a/zeros3.go --label b/zeros3.go ma3242/src/zeros3.go "$owner" || [[ $? == 1 ]]) >"$back"
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <"$old" >ma3242/raw/reapply.log
cmp "$tmp/zeros3.go" ma3242/src/zeros3.go
patch --batch --fuzz=0 "$tmp/zeros3.go" <"$back" >>ma3242/raw/reapply.log
cmp "$tmp/zeros3.go" "$owner"
printf 'MA3242 exact forward and inverse\n' >>ma3242/raw/reapply.log
cd ma3242/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*_test.go);$GOMAXPROCS"
targets='^(TestMA3242(LateNamespaceDamage|BucketUnionPreserved)|TestNamespaceGenerationDamage|TestDF45ProducerIdentity)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=330s
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -count=1 -timeout=380s
for p in focus race;do grep -q 'MA3242 exact late namespace failure' "../raw/$p.log";done
seed_key="$(sha256sum zeros3.go audit_cli_stats_test.go | sha256sum)"
export MA3242_FIXTURE="$r/ma3242/tmp/cli-store-${seed_key:0:16}"
run_phase seed ../raw/seed.log go test -v -run '^TestMA3242CLISeed$' -count=1 -timeout=270s
test -s "$MA3242_FIXTURE/FORMAT.json"
run_phase stock-amd64 ../raw/stock-amd64.log env GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o "../tmp/stock-amd64" "$owner"
test -x ../tmp/stock-amd64
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
run_phase cli ../raw/cli.log python3 ../cli.py ../tmp/stock-amd64 ../tmp/build-amd64 "$MA3242_FIXTURE"
test "$(grep -c 'MA3242 exact CLI scope=' ../raw/cli.log)" = 8
file ../tmp/build-{amd64,arm64} >../raw/build-artifacts.txt
sha256sum ../tmp/build-{amd64,arm64} >>../raw/build-artifacts.txt
printf '0\n' >../run.exit
