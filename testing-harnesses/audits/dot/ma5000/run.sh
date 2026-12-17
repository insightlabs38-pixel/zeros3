#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 8>resume-df103-current.lock;flock -w 7200 8
exec 9>native-stage-0329.lock;flock -w 7200 9
pin="$root/owner-df123124/upstream"
base="$pin/zeros3.go"
test "$(git hash-object "$base")" = 9ad1f5781e42094dc7573beacee8df0a469fac7a
test ! -f ma5000/run.exit || exit 0
python3 run-tools/inspect-checked-phases.py --owner owner-df123124 --require-run-pin --require owner-focus,owner-race ma4990 >/dev/null
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2000000000 --age-hours .12 >&2
# A clean full-package compile can exceed 500 MiB of disk churn.
# Do this only while the serial native locks are held.
if (( $(df -m . | awk 'NR==2{print $4}') < 600 )); then
 opts=()
 if [[ ! -e ma5000/raw/focus-binary.log.focus-binary.sha256 ]] &&
    ! compgen -G 'ma5000/raw/focus-binary.log.focus-binary.attempt.*' >/dev/null; then
     opts=(--large-first)
 fi
 python3 run-tools/cache-reclaim.py "$d/cache" --min-free 900000000 --age-hours 0 "${opts[@]}" >&2
fi
. ./run-tools/native-build-room.sh
native_build_room 760
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
tooltmp="$(mktemp -d /tmp/zs-remote-due-names.XXXXXX)"
trap 'rm -rf -- "$tooltmp"' EXIT
export TMPDIR="$tooltmp" GOTMPDIR="$tooltmp"
mkdir -p ma5000/{stock,src,raw,tmp}
python3 ma5000/generate.py "$base" "$tooltmp/unstamped.go" "$tooltmp/stock_test.go"
gofmt -w "$tooltmp/stock_test.go"
cd ma5000/src;gofmt -w "$tooltmp/unstamped.go"
. ../../run-tools/stamp-df108-stable.sh
audit_df108_stamp "$tooltmp/unstamped.go" zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go)"
matrix="$tooltmp/full"
mkdir -p "$matrix"
for f in "$pin"/*;do
 case "${f##*/}" in zeros3.go) ;; *) ln -s "$f" "$matrix/${f##*/}";; esac
done
cp zeros3.go "$matrix/zeros3.go"
cp "$root/ma5000/check.go" "$matrix/zeros3_ma5000_test.go"
cp "$tooltmp/stock_test.go" "$matrix/zeros3_ma5000_stock_test.go"
out="$root/ma5000"
. "$root/run-tools/select-test-output.sh"
mkdir -p "$out/stores"
findmnt -no FSTYPE -T "$out/stores" > "$out/raw/storage-fstype.txt"
grep -qx ext4 "$out/raw/storage-fstype.txt"
export MA5000_FS="$out/stores"
(cd "$matrix"
 export GO111MODULE=on AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_ma5000_test.go zeros3_ma5000_stock_test.go);$(sha256sum "$root/owner-df123124/manifest.json")"
 tests='^Test(MA5000DueSignedLifecycle|DF38OnlineMaintenanceCollect|DF38CollectFailsClosed|DF118RetireGraceFromRetirement|DF118EconomicCleaner)$'
 original="$AUDIT_INPUT_KEY"
 for p in focus race;do
  if (( $(df -m "$out/stores"|awk 'NR==2{print $4}') < 460 )); then
   python3 "$root/run-tools/cache-reclaim.py" "$d/cache" --min-free 730000000 --age-hours 0 >&2
   (cd "$root"; . ./run-tools/native-build-room.sh; native_build_room 730)
  fi
  args=('-ldflags=-s -w');if [[ "$p" == race ]];then args+=(-race);fi
  phase="owner-$p"
  exe="$(AUDIT_PREARM_TEST_SCRATCH=1 select_test_output "$out/tmp/owner-$p.test" "$out/raw/$p-binary.log" "$p-binary")"
  laneKey="$original"
  if [[ "$p" == race ]]; then
   scoped="$tooltmp/focused-race"
   python3 "$root/run-tools/focused-test-registration.py" "$matrix" "$scoped" \
     TestMA5000DueSignedLifecycle TestDF38OnlineMaintenanceCollect TestDF38CollectFailsClosed \
     TestDF118RetireGraceFromRetirement TestDF118EconomicCleaner TestDF26SpaceGateAdmission TestTierPolicy_RuleResolution \
     >"$out/raw/race-registration.json"
   sha256sum "$out/raw/race-registration.json" | cut -d' ' -f1 >"$out/raw/race-registration.sha256"
   python3 - "$out/raw/race-registration.json" >"$out/raw/race-registration-summary.json" <<'REGISTRATION'
import json,sys
d=json.load(open(sys.argv[1]));d["transformed_files"]=len(d.pop("files"));print(json.dumps(d,sort_keys=True))
REGISTRATION
   laneKey="$original;focused-registration $(cat "$out/raw/race-registration.sha256")"
   (cd "$scoped"; export AUDIT_INPUT_KEY="$laneKey"
     run_executable_phase "$p-binary" "$out/raw/$p-binary.log" "$exe" bash "$root/run-tools/with-native-receipt-room.sh" "$d/cache" "$out/stores" env GOGC=30 GOMEMLIMIT=1800MiB go test "${args[@]}" -c -o "$exe" .
   )
   "$exe" -test.list "$tests" |grep '^Test'|sort >"$out/raw/race-registered-groups.txt"
   printf '%s\n' TestMA5000DueSignedLifecycle TestDF38OnlineMaintenanceCollect TestDF38CollectFailsClosed TestDF118RetireGraceFromRetirement TestDF118EconomicCleaner|sort|cmp - "$out/raw/race-registered-groups.txt"
  else
   export AUDIT_INPUT_KEY="$original"
   run_executable_phase "$p-binary" "$out/raw/$p-binary.log" "$exe" bash "$root/run-tools/with-native-receipt-room.sh" "$d/cache" "$out/stores" env GOGC=30 GOMEMLIMIT=1800MiB go test "${args[@]}" -c -o "$exe" .
  fi
  if (( $(df -m "$out/stores"|awk 'NR==2{print $4}') < 390 )); then
   python3 "$root/run-tools/cache-reclaim.py" "$d/cache" --min-free 620000000 --age-hours 0 >&2
   (cd "$root"; . ./run-tools/native-build-room.sh; native_build_room 620)
  fi
  export AUDIT_INPUT_KEY="$laneKey;$(sha256sum "$exe")"
  run_phase "$phase" "$out/raw/$phase.log" env TMPDIR="$out/stores" "$exe" -test.count=1 -test.v -test.run "$tests"
 done
 exe="$(select_test_output "$out/tmp/owner-focus.test" "$out/raw/focus-binary.log" focus-binary)"
 export AUDIT_INPUT_KEY="$original;$(sha256sum "$exe")"
 run_phase authority-focus "$out/raw/authority-focus.log" env TMPDIR="$out/stores" ZEROS3_G1_RETIRE_ALL=1 "$exe" -test.count=1 -test.v -test.run '^Test(DF26SpaceGateAdmission|TierPolicy_RuleResolution)$' 

)
. "$root/run-tools/select-cross-output.sh"
for a in amd64 arm64;do
 if (( $(df -m .|awk 'NR==2{print $4}') < 430 )); then
  # Keep already-fingerprinted executables. Only the rebuildable Go
  # cache is reclaimed, while both locks are held.
  python3 "$root/run-tools/cache-reclaim.py" "$d/cache" --min-free 620000000 --age-hours 0 >&2
 fi
 dst="../tmp/build-$a"
 artifact="$(AUDIT_PREARM_CROSS_SCRATCH=1 select_cross_output "$a" "$dst")"
 run_executable_phase "linux-$a" "../raw/linux-$a.log" "$artifact" env GOOS=linux GOARCH="$a" CGO_ENABLED=0 go build -o "$artifact" zeros3.go
 if [ "$artifact" != "$dst" ]; then
  if [ -L "$dst" ]; then test "$(readlink "$dst")" = "$artifact"; else ln -s "$artifact" "$dst"; fi
  test "$(sha256sum "$dst"|cut -d' ' -f1)" = "$(sha256sum "$artifact"|cut -d' ' -f1)"
 fi
done
diff -u --label a/zeros3.go --label b/zeros3.go "$base" zeros3.go >../candidate-remote-due-names.patch || test "$?" = 1
diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$base" >../reverse-remote-due-names.patch || test "$?" = 1
patch --batch -o "$tooltmp/forward" "$base" ../candidate-remote-due-names.patch
patch --batch -o "$tooltmp/inverse" zeros3.go ../reverse-remote-due-names.patch
cmp "$tooltmp/forward" zeros3.go;cmp "$tooltmp/inverse" "$base"
sha256sum ../tmp/build-{amd64,arm64} ../{candidate,reverse}-remote-due-names.patch >../raw/build-patches.sha256
printf '0\n' >../run.exit
