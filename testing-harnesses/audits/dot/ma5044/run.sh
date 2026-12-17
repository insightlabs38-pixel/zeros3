#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 8>resume-df103-current.lock;flock -w 7200 8
exec 9>native-stage-0329.lock;flock -w 7200 9
pin="$root/owner-df123124/upstream"
base="$pin/zeros3.go"
test "$(git hash-object "$base")" = 9ad1f5781e42094dc7573beacee8df0a469fac7a
test ! -f ma5044/run.exit || exit 0
for stage in ma5000 ma5002 ma5016 ma5032 ma5038; do
  python3 run-tools/inspect-checked-phases.py --owner owner-df123124 --require-run-pin --require stamp,owner-focus,owner-race,authority-focus,linux-amd64,linux-arm64 "$stage" >/dev/null
  grep -qx 0 "$stage/run.exit"
  test -s "$stage/accepted-phases.json"
done
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2000000000 --age-hours .12 >&2
# A clean full-package compile can exceed 500 MiB of disk churn.
# Do this only while the serial native locks are held.
if (( $(df -m . | awk 'NR==2{print $4}') < 600 )); then
 opts=()
 if [[ ! -e ma5044/raw/focus-binary.log.focus-binary.sha256 ]] &&
    ! compgen -G 'ma5044/raw/focus-binary.log.focus-binary.attempt.*' >/dev/null; then
     opts=(--large-first)
 fi
 python3 run-tools/cache-reclaim.py "$d/cache" --min-free 900000000 --age-hours 0 "${opts[@]}" >&2
fi
. ./run-tools/native-build-room.sh
native_build_room 760
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
tooltmp="$(mktemp -d /tmp/zs-maintenance-verified-portfolio.XXXXXX)"
trap 'rm -rf -- "$tooltmp"' EXIT
export TMPDIR="$tooltmp" GOTMPDIR="$tooltmp"
mkdir -p ma5044/{stock,src,raw,tmp}
python3 ma5044/generate.py "$base" "$tooltmp/unstamped.go" "$tooltmp/original-due.go"
cd ma5044/src;gofmt -w "$tooltmp/unstamped.go"
. ../../run-tools/stamp-df108-stable.sh
audit_df108_stamp "$tooltmp/unstamped.go" zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go)"
matrix="$tooltmp/full"
mkdir -p "$matrix"
for f in "$pin"/*;do
 case "${f##*/}" in zeros3.go) ;; *) ln -s "$f" "$matrix/${f##*/}";; esac
done
cp zeros3.go "$matrix/zeros3.go"
for m in ma5000 ma5002 ma5004 ma5016 ma5032 ma5038; do
    cp "$root/$m/check.go" "$matrix/zeros3_${m}_test.go"
done
cp "$tooltmp/original-due.go" "$matrix/zeros3_ma5000_stock_test.go"
out="$root/ma5044"
. "$root/run-tools/select-test-output.sh"
mkdir -p "$out/stores"
findmnt -no FSTYPE -T "$out/stores" > "$out/raw/storage-fstype.txt"
grep -qx ext4 "$out/raw/storage-fstype.txt"
export MA5044_FS="$out/stores"
(cd "$matrix"
 export GO111MODULE=on AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_ma*_test.go);$(sha256sum "$root/owner-df123124/manifest.json")"
 tests='^Test(MA5000DueSignedLifecycle|MA5002CoalesceIdenticalSignedRoots|MA5016KeptSingletonLeavesNoRetirement|MA5032WideReaderAndRetire|MA5038RealUnlinkFailurePrefix|DF38CollectFailsClosed|DF43ProtectedSetValidatesEveryRoot|DF85CrashCuts|FB03_MaintCrashDuringIsolatedPass|Repack_KeepUnchangedChecksReplacement)$'
 selections=(TestMA5000DueSignedLifecycle TestMA5002CoalesceIdenticalSignedRoots TestMA5016KeptSingletonLeavesNoRetirement TestMA5032WideReaderAndRetire TestMA5038RealUnlinkFailurePrefix TestDF38CollectFailsClosed TestDF43ProtectedSetValidatesEveryRoot TestDF85CrashCuts TestFB03_MaintCrashDuringIsolatedPass TestRepack_KeepUnchangedChecksReplacement TestDF26SpaceGateAdmission TestTierPolicy_RuleResolution)
 scoped="$tooltmp/focused-both"
 python3 "$root/run-tools/focused-test-registration.py" "$matrix" "$scoped" "${selections[@]}" >"$out/raw/registration.json"
 sha256sum "$out/raw/registration.json" | cut -d' ' -f1 >"$out/raw/registration.sha256"
 python3 - "$out/raw/registration.json" >"$out/raw/registration-summary.json" <<'REGISTRATION'
import json,sys
d=json.load(open(sys.argv[1]));d["transformed_files"]=len(d.pop("files"));print(json.dumps(d,sort_keys=True))
REGISTRATION
 original="$AUDIT_INPUT_KEY;focused registrations $(cat "$out/raw/registration.sha256")"
 cd "$scoped"
 for p in focus race;do
  if (( $(df -m "$out/stores"|awk 'NR==2{print $4}') < 460 )); then
   python3 "$root/run-tools/cache-reclaim.py" "$d/cache" --min-free 730000000 --age-hours 0 >&2
   (cd "$root"; . ./run-tools/native-build-room.sh; native_build_room 730)
  fi
  args=('-ldflags=-s -w');if [[ "$p" == race ]];then args+=(-race);fi
  phase="owner-$p"
  exe="$(AUDIT_PREARM_TEST_SCRATCH=1 select_test_output "$out/tmp/owner-$p.test" "$out/raw/$p-binary.log" "$p-binary")"
  export AUDIT_INPUT_KEY="$original"
  run_executable_phase "$p-binary" "$out/raw/$p-binary.log" "$exe" bash "$root/run-tools/with-native-receipt-room.sh" "$d/cache" "$out/stores" env GOGC=30 GOMEMLIMIT=1800MiB go test "${args[@]}" -c -o "$exe" .
  "$exe" -test.list "$tests" |grep '^Test' |sort >"$out/raw/$p-registered-groups.txt"
  printf '%s\n' "${selections[@]:0:10}" |sort |cmp - "$out/raw/$p-registered-groups.txt"
  if (( $(df -m "$out/stores"|awk 'NR==2{print $4}') < 390 )); then
   python3 "$root/run-tools/cache-reclaim.py" "$d/cache" --min-free 620000000 --age-hours 0 >&2
   (cd "$root"; . ./run-tools/native-build-room.sh; native_build_room 620)
  fi
  read -r total free < <(df -B1 "$out/stores" | awk 'NR==2{print $2,$4}')
  floor=$((total/100))
  floor=$(( floor<(4<<20) ? (4<<20) : floor ))
  floor=$(( floor>(256<<20) ? (256<<20) : floor ))
  floor=$(( floor>total/4 ? total/4 : floor ))
  if (( free < floor+(65<<20) )); then
   printf 'Wide fixture preflight lacks headroom above unchanged ext4 floor (%s/%s)\n' "$free" "$floor" >&2
   exit 75
  fi
  export AUDIT_INPUT_KEY="$original;$(sha256sum "$exe")"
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
diff -u --label a/zeros3.go --label b/zeros3.go "$base" zeros3.go >../candidate-maintenance-verified-portfolio.patch || test "$?" = 1
diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$base" >../reverse-maintenance-verified-portfolio.patch || test "$?" = 1
patch --batch -o "$tooltmp/forward" "$base" ../candidate-maintenance-verified-portfolio.patch
patch --batch -o "$tooltmp/inverse" zeros3.go ../reverse-maintenance-verified-portfolio.patch
cmp "$tooltmp/forward" zeros3.go;cmp "$tooltmp/inverse" "$base"
sha256sum ../tmp/build-{amd64,arm64} ../{candidate,reverse}-maintenance-verified-portfolio.patch >../raw/build-patches.sha256
printf '0\n' >../run.exit
