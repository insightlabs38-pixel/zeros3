#!/usr/bin/env bash
# Existing pre-pause matrix backlog: exact independent patches only.
set -uo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" ZS_GO_ROOT="$base/zs-dot.xdz0Ui/toolchain/go" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35
mkdir -p "$GOCACHE" "$TMPDIR"
exec 9>/tmp/native-stage-0329.lock;flock 9
test "$(git hash-object owner235/zeros3.go)" = 1baf52aba7b0f17a40d9b176629462465becff13 || exit 2
test "$(cat fixtures/mm4939/replay.exit)" = 0 || exit 2
test -f /tmp/zs-resume/owner235/zeros3.go || exit 2
cmp studies/4939/out/jan1-replay.json studies/4939/out/source.json || exit 2
cmp studies/4942/out/jan1-replay.json studies/4942/out/source.json || exit 2
cmp studies/4946/out/jan1-replay.json studies/4946/out/source.json || exit 2
cmp studies/4949/out/jan1-replay.json studies/4949/out/reference.json || exit 2
export ZS4939_ROOT="$r/fixtures/mm4939" ZS4942_ROOT="$r/fixtures/mm4942" ZS4946_ROOT="$r/fixtures/mm4946"
cache_guard(){ if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;echo "generated cache cleaned before $1";fi; }
run(){
 local n=$1 select=$2 external=$3;shift 3
 local out="studies/$n/out" w blob rc; local native="$out"
 test ! -f "$out/qualification.exit" || { echo "$n existing $(cat "$out/qualification.exit")";return; }
 local p
 for p in "$@";do test "$(cat studies/$p/out/qualification.exit)" = 0 || { echo "$n dependency $p not accepted";return; };done
 test "$(cat "$out/preflight.exit")" = 0 || { echo "$n preflight missing";return; }
 if test "$external" != none;then
  test "$(cat "$out/external-preflight.exit")" = 0 || { echo "$n external preflight missing";return; }
  native="$out/native";mkdir -p "$native"
 fi
 cache_guard "$n"
 w=$(mktemp -d "$TMPDIR/mm$n.XXXXXX");cp owner235/zeros3.go "$w/zeros3.go"
 for p in "$@";do (cd "$w";patch --fuzz=0 -p1 < "$r/studies/$p/out/candidate.patch") >/dev/null || { rm -rf "$w";echo "$n patch dependency failed";return; };done
 p=${*: -1};blob=$(cat "studies/$p/out/final-engine.txt")
 test "$(git hash-object "$w/zeros3.go")" = "$blob" || { echo "$n exact parent mismatch";rm -rf "$w";return; }
 local tool="studies/$n/materialize.py";if test "$n" = 4943;then tool="studies/$n/transform.py";fi
 python "$tool" "$w/zeros3.go" || { rm -rf "$w";return; }
 export ZS4940_EXPORT="$r/fixtures/mm-native-output-4940" ZS4943_EXPORT="$r/fixtures/mm-native-output-4943" ZS4944_EXPORT="$r/fixtures/mm-native-output-4944"
 mkdir -p "$ZS4940_EXPORT" "$ZS4943_EXPORT" "$ZS4944_EXPORT"
 if test -f "$native/qualification.exit";then
  rc=$(cat "$native/qualification.exit")
  if test "$rc" != 0;then echo "$n preserved failure $rc";rm -rf "$w";return;fi
  # If native source qualification is already complete, first try existing exports.
  # Missing external export files are regenerated from the exact final source only.
 else
  bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" "studies/$n" "$select" producer_guard235_test.go owner_helpers1467_test.go "$native" > "qualification$n-jan1.log" 2>&1
  rc=$?;echo "$rc" > "qualification$n-jan1.exit"
  if test "$rc" != 0;then echo "$n native result $rc";rm -rf "$w";return;fi
 fi
 if test "$external" != none;then
  local exportdir
  case "$n" in 4940)exportdir=$ZS4940_EXPORT;;4943)exportdir=$ZS4943_EXPORT;;4944)exportdir=$ZS4944_EXPORT;;esac
  check_external(){
   python "studies/$n/external.py" "$exportdir" > "$out/external-native.json" 2>"$out/external-native-error.txt" || return 1
   if test "$n" = 4943;then python studies/4940/external.py "$ZS4940_EXPORT" > "$out/external-general-native.json" 2>"$out/external-general-native-error.txt" || return 1;fi
  }
  if ! check_external;then
   cp "$out/external-native-error.txt" "$out/external-before-resume-error.txt"
   mkdir "$w/final";cp "$w/zeros3.go" "$w/final/zeros3.go";(cd "$w/final";patch --fuzz=0 -p1 <"$r/$native/candidate.patch") || { rm -rf "$w";return; }
   test "$(git hash-object "$w/final/zeros3.go")" = "$(cat "$native/final-engine.txt")" || { rm -rf "$w";return; }
   cp "studies/$n/regression_test.go" "$w/final/"
   if test -f "studies/$n/large_holdout_test.go";then cp "studies/$n/large_holdout_test.go" "$w/final/";fi
   (cd "$w/final";go test -v -run "$select" *.go) > "$out/external-resume.txt" 2>"$out/external-resume-error.txt" || { echo "$n external replay source test failed";rm -rf "$w";return; }
   check_external || { echo "$n external replay failed";rm -rf "$w";return; }
  fi
  cmp "$out/external-native.json" "$out/external-reference.json" || { echo "$n external exact reference mismatch";rm -rf "$w";return; }
  if test "$n" = 4943;then cmp "$out/external-general-native.json" studies/4940/out/external-reference.json || { echo "$n general external exact mismatch";rm -rf "$w";return; };fi
  echo 0 > "$out/external-native.exit"
  for p in "$native"/*;do test "$(basename "$p")" = qualification.exit || cp "$p" "$out/";done
  echo 0 > "$out/qualification.exit"
 fi
 rm -rf "$w";echo "$n exact native/external result 0"
}
run 4949 '^TestSparseTriangleTile(Archive4949|Limits4949|VerifiedView4949)$' none 4933 4934
run 4940 '^TestSparseFloatMatrixMarket(4940|Limits4940)$' external 4933 4937
run 4943 '^TestSparseFloatMatrixMarket(Symmetry4943|SymmetryLimits4943|4940|Limits4940)$' external 4933 4937 4940
run 4944 '^TestSparseFloatMatrixMarketCompact(4944|Limits4944)$' external 4933 4937 4940 4943
