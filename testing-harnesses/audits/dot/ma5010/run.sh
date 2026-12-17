#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; root="$PWD"; d="$(dirname "$root")"
exec 8>resume-df103-current.lock; flock -w 3200 8
exec 9>native-stage-0329.lock; flock -w 3200 9
base="$root/owner-df123124/upstream"
test "$(git hash-object "$base/zeros3.go")" = 9ad1f5781e42094dc7573beacee8df0a469fac7a
test "$(git hash-object "$base/go.mod")" = 09e4dd65a72eddfb3bb72c77194adda5226883e4
test ! -f ma5010/run.exit || exit 0
out="$root/ma5010"
mkdir -p "$out"/{raw,tmp,stores}
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 1000000000 --age-hours .12 >&2
if (( $(df -m . | awk 'NR==2{print $4}') < 620 )); then
 python3 run-tools/cache-reclaim.py "$d/cache" --min-free 850000000 --age-hours 0 >&2
fi
. ./run-tools/native-build-room.sh
native_build_room 760
. ./run-tools/run_phase.sh
. ./run-tools/select-test-output.sh
export PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GO111MODULE=on GOTOOLCHAIN=local GOFLAGS="-p=1 -buildvcs=false" GOMAXPROCS=2
t="$(mktemp -d /tmp/zs-remote-economics-followup.XXXXXX)"
trap 'rm -rf -- "$t"' EXIT
mkdir -p "$t/buildtmp"
export TMPDIR="$t/buildtmp" GOTMPDIR="$t/buildtmp"
for f in "$base"/*;do
 case "${f##*/}" in zeros3.go) ;; *) ln -s "$f" "$t/${f##*/}";; esac
done
cp "$base/zeros3.go" "$t/zeros3.go"
cp "$out/check.go" "$t/zeros3_ma5010_test.go"
findmnt -no FSTYPE -T "$out/stores" > "$out/raw/storage-fstype.txt"
grep -qx ext4 "$out/raw/storage-fstype.txt"
(cd "$t"
 original="$(go version);$(sha256sum zeros3.go zeros3_ma5010_test.go go.mod "$root/owner-df123124/manifest.json")"
 for p in focus race;do
  if (( $(df -m "$out/stores"|awk 'NR==2{print $4}') < 460 )); then
   python3 "$root/run-tools/cache-reclaim.py" "$d/cache" --min-free 730000000 --age-hours 0 >&2
   (cd "$root"; . ./run-tools/native-build-room.sh; native_build_room 730)
  fi
  args=('-ldflags=-s -w');if [[ "$p" == race ]];then args+=(-race);fi
  exe="$(AUDIT_PREARM_TEST_SCRATCH=1 select_test_output "$out/tmp/owner-$p.test" "$out/raw/$p-binary.log" "$p-binary")"
  laneKey="$original"
  if [[ "$p" == race ]]; then
   source_scope="$t/scope-source"; scoped="$t/focused-race"
   mkdir -p "$source_scope"
   for f in "$t"/*; do
    if [[ -f "$f" ]]; then ln -s "$f" "$source_scope/$(basename "$f")";fi
   done
   python3 "$root/run-tools/focused-test-registration.py" "$source_scope" "$scoped" \
     TestMA5010RemoteCleaningRepeatedLimit TestMA5012ProtectedRemoteRewrite >"$out/raw/race-registration.json"
   sha256sum "$out/raw/race-registration.json" | cut -d' ' -f1 >"$out/raw/race-registration.sha256"
   python3 - "$out/raw/race-registration.json" >"$out/raw/race-registration-summary.json" <<'REGISTRATION'
import json,sys
d=json.load(open(sys.argv[1]));d["transformed_files"]=len(d.pop("files"));print(json.dumps(d,sort_keys=True))
REGISTRATION
   laneKey="$original;focused-registration $(cat "$out/raw/race-registration.sha256")"
   (cd "$scoped"; export AUDIT_INPUT_KEY="$laneKey"
    run_executable_phase "$p-binary" "$out/raw/$p-binary.log" "$exe" bash "$root/run-tools/with-native-receipt-room.sh" "$d/cache" "$out/stores" env GOGC=30 GOMEMLIMIT=1800MiB go test "${args[@]}" -c -o "$exe" .
   )
   "$exe" -test.list '^Test(MA5010RemoteCleaningRepeatedLimit|MA5012ProtectedRemoteRewrite)$' |grep '^Test'|sort >"$out/raw/race-registered-groups.txt"
   printf '%s\n' TestMA5010RemoteCleaningRepeatedLimit TestMA5012ProtectedRemoteRewrite|sort|cmp - "$out/raw/race-registered-groups.txt"
  else
   export AUDIT_INPUT_KEY="$original"
   run_executable_phase "$p-binary" "$out/raw/$p-binary.log" "$exe" bash "$root/run-tools/with-native-receipt-room.sh" "$d/cache" "$out/stores" env GOGC=30 GOMEMLIMIT=1800MiB go test "${args[@]}" -c -o "$exe" .
  fi
  if (( $(df -m "$out/stores"|awk 'NR==2{print $4}') < 390 )); then
   python3 "$root/run-tools/cache-reclaim.py" "$d/cache" --min-free 620000000 --age-hours 0 >&2
   (cd "$root"; . ./run-tools/native-build-room.sh; native_build_room 620)
  fi
  export AUDIT_INPUT_KEY="$laneKey;$(sha256sum "$exe")"
  run_phase "owner-$p" "$out/raw/owner-$p.log" env TMPDIR="$out/stores" "$exe" -test.v -test.count=1 -test.run '^Test(MA5010RemoteCleaningRepeatedLimit|MA5012ProtectedRemoteRewrite)$'
 done
)
printf '0\n' >"$out/run.exit"
