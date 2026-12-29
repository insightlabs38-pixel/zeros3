#!/usr/bin/env bash
# Compile each exact existing source once; separate independent test processes.
# No source changes or cumulative integration. Keep every result independently.
set -uo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-array2093-vendor"
export GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35
exec 9>/tmp/native-stage-0329.lock;flock 9
root=$PWD
outdir(){ case "$1" in 3911|3913) printf '%s/studies/%s/out' "$root" "$1";; *) printf '%s/studies/%s/out/native' "$root" "$1";; esac; }
regex(){ case "$1" in
3910) echo '^TestBacklogNativePageProjection3910$';;
3911) echo '^TestBacklogSelectiveIdentityAliasHistory3911$';;
3913) echo '^TestBacklogNativeParquetCDC3913$';;
3916) echo '^TestBacklogNativePredicateAdmission3916$';;
3918) echo '^TestBacklogNativeHostExtentImport3918$';;
3920) echo '^TestBacklogNativeSQLiteQuery3920$';;
*) return 2;;esac;}
run_case() (
 set -e
 n=$1;bin=$2;build=$3
 out=$(outdir "$n");mkdir -p "$out"
 cp "$build/build.txt" "$out/build.txt";cp "$build/build.exit" "$out/build.exit";cp "$build/go-version.txt" "$out/go-version.txt";cp "$build/inputs.sha256" "$out/inputs.sha256"
 work=$(mktemp -d "$TMPDIR/sharedcase-$n.XXXXXX");trap 'rm -rf "$work"' EXIT
 mkdir "$work/inputs" "$work/ranges"
 case "$n" in
 3910)
  python studies/3909/producer.py "$work/inputs" >"$work/producer.json";cmp studies/3909/out/producer.json "$work/producer.json"
  export ZS3910_INPUT="$work/inputs" ZS3910_OUTPUT="$work/ranges";;
 3911) :;;
 3913)
  python studies/3912/experiment.py "$work/inputs" >"$work/producer.json";cmp studies/3912/out/result.json "$work/producer.json"
  export ZS3913_INPUT="$work/inputs";;
 3916)
  python studies/3916/admission.py "$work/inputs" >"$work/producer.json";cmp studies/3916/out/plan.json "$work/producer.json"
  export ZS3916_INPUT="$work/inputs" ZS3916_OUTPUT="$work/ranges";;
 3918)
  python studies/3918/producer.py "$work/inputs" >"$work/producer.json";cmp studies/3918/out/producer.json "$work/producer.json"
  export ZS3918_INPUT="$work/inputs";;
 3920)
  python studies/3919/experiment.py "$work/inputs" >"$work/producer.json";cmp studies/3919/out/result.json "$work/producer.json"
  export ZS3920_INPUT="$work/inputs" ZS3920_OUTPUT="$work/ranges";;
 esac
 status=0;GOGC=90 "$bin" -test.run "$(regex "$n")" -test.v -test.timeout=15m >"$out/panel.txt" 2>&1 || status=$?
 if [[ $status == 0 ]] && { ! grep -q '^=== RUN ' "$out/panel.txt" || ! grep -q '^--- PASS: ' "$out/panel.txt"; };then status=125;fi
 echo "$status" >"$out/panel.exit";echo "$status" >"$out/qualification.exit";test "$status" = 0
 case "$n" in
 3910)
  test -z "$(ls -A "$work/inputs")"
  python studies/3910/receive.py studies/3909/out/producer.json studies/3909/out/result.json "$work/ranges" >studies/3910/out/receiver.json
  python studies/3910/receive.py studies/3909/out/producer.json studies/3909/out/result.json "$work/ranges" >studies/3910/out/receiver-replay.json
  cmp studies/3910/out/receiver.json studies/3910/out/receiver-replay.json;;
 3916)
  test -z "$(ls -A "$work/inputs")"
  python studies/3916/receive.py studies/3916/out/plan.json "$work/ranges" >studies/3916/out/receiver.json
  python studies/3916/receive.py studies/3916/out/plan.json "$work/ranges" >studies/3916/out/receiver-replay.json
  cmp studies/3916/out/receiver.json studies/3916/out/receiver-replay.json;;
 3918) test -z "$(ls -A "$work/inputs")";;
 3920)
  test -z "$(ls -A "$work/inputs")"
  python studies/3920/receive.py studies/3919/out/result.json "$work/ranges" >studies/3920/out/receiver.json
  python studies/3920/receive.py studies/3919/out/result.json "$work/ranges" >studies/3920/out/receiver-replay.json
  cmp studies/3920/out/receiver.json studies/3920/out/receiver-replay.json;;
 esac
 echo 0 >studies/"$n"/out/qualification.exit
)
compile() (
 set -e
 dir=$1;source=$2;shift 2;mkdir -p "$dir/src" "$dir/run"
 cp "$source" "$dir/src/zeros3.go";cp owner_helpers1467_test.go "$dir/src/owner_helpers_test.go"
 for n in "$@";do cp "studies/$n/regression_test.go" "$dir/src/ref_$n"_test.go;done
 go version >"$dir/go-version.txt";sha256sum "$source" owner_helpers1467_test.go >"$dir/inputs.sha256"
 for n in "$@";do sha256sum "studies/$n/regression_test.go" >>"$dir/inputs.sha256";done
 cd "$dir/src"
 status=0;GOTMPDIR="$dir/run" go test -c -o "$dir/test" *.go >"$dir/build.txt" 2>&1 || status=$?
 echo "$status" >"$dir/build.exit";test "$status" = 0
 cmp "$source" zeros3.go
)
group() (
 set -uo pipefail
 flavor=$1;shift;pending=()
 for n in "$@";do test -f "studies/$n/out/qualification.exit" || pending+=("$n");done
 (("${#pending[@]}"))||exit 0
 w=$(mktemp -d "$TMPDIR/shared-$flavor.XXXXXX");trap 'rm -rf "$w"' EXIT
 source="$w/zeros3.go";cp /tmp/zs-base235/zeros3.go "$source"
 if [[ $flavor == proof ]];then
  test "$(cat studies/3903/out/qualification.exit)" = 0 ||exit 2
  (cd "$w";patch --fuzz=0 -p1 <"$root/studies/3879/out/candidate.patch";patch --fuzz=0 -p1 <"$root/studies/3903/out/candidate.patch")||exit 2
  blob=7fdabaeac47ec8338754da81c4ca2636a8fb8e6f
 else blob=1baf52aba7b0f17a40d9b176629462465becff13;fi
 test "$(git hash-object "$source")" = "$blob" ||exit 2
 compile "$w/shared" "$source" "${pending[@]}"
 buildstatus=$?
 for n in "${pending[@]}";do
  test ! -f "studies/$n/out/qualification.exit"||continue
  build="$w/shared"
  if [[ $buildstatus != 0 ]];then
   out=$(outdir "$n");mkdir -p "$out";cp "$build/build.txt" "$out/shared-build-initial.txt";cp "$build/build.exit" "$out/shared-build-initial.exit"
   build="$w/individual-$n";compile "$build" "$source" "$n";status=$?
   if [[ $status != 0 ]];then cp "$build/build.txt" "$out/build.txt";cp "$build/build.exit" "$out/build.exit";echo "$status" >"studies/$n/out/qualification.exit";continue;fi
  fi
  run_case "$n" "$build/test" "$build";status=$?
  if [[ $status != 0 ]];then
   test -f "studies/$n/out/qualification.exit"||echo "$status" >"studies/$n/out/qualification.exit"
   echo "Preserved failure $n $status"
  fi
 done
)
group proof 3910 3916 3920
group stock 3911 3913 3918
