#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(cat ma3712/run.exit)" = 0
test ! -f ma3756/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2350000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma3756/{src,tmp,raw}
btmp=$(mktemp -d /tmp/zeros3-build.XXXXXX);trap 'rm -rf -- "$btmp"' EXIT
export TMPDIR="$r/ma3756/tmp" GOTMPDIR="$btmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
base=ma3662/upstream/zeros3.go
test "$(git hash-object "$base")" = eef6ce19277b07e3c3f2ecfdd416d5a4ce0cad5d
cp "$base" ma3756/src/zeros3.go
patch --batch --fuzz=0 --quiet ma3756/src/zeros3.go <ma3712/sealed-df106-107-qualified-reconstruction-composition.patch
test "$(git hash-object ma3756/src/zeros3.go)" = "$(cat ma3712/raw/engine.blob)"
for f in "$r"/ma3662/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" "ma3756/src/";done
fixture="testing-harnesses/testdata/b2-seek/text.l9.gz"
fixture_sha=a6aa5fa67ead06932039ab37368b85cbb878ae8a
resident="$r/ma3662/upstream/$fixture"
if [[ ! -f "$resident" || "$(git hash-object "$resident")" != "$fixture_sha" ]];then
 resident="$r/ma3756/tmp/restart-header.gz"
 if [[ ! -f "$resident" || "$(git hash-object "$resident")" != "$fixture_sha" ]];then
  staged="$(mktemp "$r/ma3756/tmp/vector.XXXXXX")"
  curl -fsS --retry 2 --connect-timeout 10 --max-time 45 \
   "https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/4064266c79cff4e8998e370d24894d95fe975aaa/$fixture" >"$staged"
  test "$(git hash-object "$staged")" = "$fixture_sha"
  mv -- "$staged" "$resident"
 fi
fi
test "$(git hash-object "$resident")" = "$fixture_sha"
mkdir -p "ma3756/src/$(dirname "$fixture")"
ln -sfn "$resident" "ma3756/src/$fixture"
printf '%s  %s\n' "$fixture_sha" "$fixture" >ma3756/raw/fixture.gitblob
fixture="testing-harnesses/z4/testdata/a3-structured/lab-structured.json"
fixture_sha=6e18fcc038df106061bf72dc41c5cfa9e8af53e8
resident="$r/ma3756/tmp/lab-structured.json"
if [[ ! -f "$resident" || "$(git hash-object "$resident")" != "$fixture_sha" ]];then
 staged="$(mktemp "$r/ma3756/tmp/vector.XXXXXX")"
 curl -fsS --retry 2 --connect-timeout 10 --max-time 45 \
  "https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/4064266c79cff4e8998e370d24894d95fe975aaa/$fixture" >"$staged"
 test "$(git hash-object "$staged")" = "$fixture_sha"
 mv -- "$staged" "$resident"
fi
test "$(git hash-object "$resident")" = "$fixture_sha"
mkdir -p "ma3756/src/$(dirname "$fixture")"
ln -sfn "$resident" "ma3756/src/$fixture"
printf '%s  %s\n' "$fixture_sha" "$fixture" >>ma3756/raw/fixture.gitblob
cd ma3756/src
g1='TestDF106(FrameOpsSizedExactly|RawFramesExecutedInPlace)|TestDF107(ZipSeekExact|ZipSeekIntegrity|RestartHeaders|ZipSeekFeature|ZipConcurrentFirstTouch|ZipDeclaredSizeHint)|TestB8(ZipExact|CanonicalCrossFormat)'
g2='TestB8(OnlineMaintenance|ConcurrentReads)|TestRep(ReconstructFraming|WriterFailureIsNotCorruption|FailureAfterOutputStartsDoesNotPanic|SharedChildAcrossFormatsAndRootLifecycle|SnapshotRetainsRepresentation|CopyObjectAndMultipart|PackedCopyFallback|ConcurrentReadsMixedTiers|StreamWriterBatching)|TestAuthority(RepFormAcrossStructuralKinds|PlannerRepGroupsExact|NestedRangeExecution|PartialReadBinding|ProgramCacheBound)'
rg='TestDF106RawFramesExecutedInPlace|TestDF107(ZipSeekIntegrity|ZipConcurrentFirstTouch|ZipDeclaredSizeHint)|TestB8ConcurrentReads|TestRep(ConcurrentReadsMixedTiers|WriterFailureIsNotCorruption)|TestAuthority(NestedRangeExecution|ProgramCacheBound)'
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3662/owner-root.json zeros3.go);$GOMAXPROCS"
run_executable_phase build ../raw/build.log ../tmp/normal env GOMAXPROCS=4 go test -c -o ../tmp/normal
run_executable_phase race-build ../raw/race-build.log ../tmp/race env GOMAXPROCS=4 go test -race -c -o ../tmp/race
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ../tmp/{normal,race} ../raw/fixture.gitblob)"
run_phase reconstruct ../raw/reconstruct.log ../tmp/normal -test.v -test.short -test.run "^($g1)$" -test.count=1 -test.timeout=380s
run_phase adjacent ../raw/adjacent.log ../tmp/normal -test.v -test.short -test.run "^($g2)$" -test.count=1 -test.timeout=460s
run_phase race ../raw/race.log ../tmp/race -test.v -test.short -test.run "^($rg)$" -test.count=1 -test.timeout=520s
expected=(10 16 9)
names=(reconstruct adjacent race)
for i in 0 1 2;do
 f="../raw/${names[i]}.log"
 used="$(grep -Ec '^--- (PASS|SKIP): Test' "$f")"
 test "$used" = "${expected[i]}"
 printf '%s expected=%s pass=%s skip=%s\n' "${names[i]}" "$used" "$(grep -c '^--- PASS:' "$f" || true)" "$(grep -c '^--- SKIP:' "$f" || true)"
done >../raw/summary.txt
printf '0\n' >../run.exit
