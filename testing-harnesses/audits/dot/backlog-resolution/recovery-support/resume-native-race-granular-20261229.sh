#!/usr/bin/env bash
# Resume only an independently qualified normal/producer prefix. The
# caller must hold the single native-stage lock and verify no active worker.
# Never call this on an explicit failed race/build result.
set -euo pipefail
if [[ $# != 7 && $# != 8 ]];then echo 'Usage: OWNER_GO OWNER_BLOB CANDIDATE_DIR TEST_REGEX GUARD_GO HELPERS_GO OUTPUT_DIR [--check]' >&2;exit 2;fi
base=$(realpath "$1");expected="$2";study=$(realpath "$3");select="$4";guard=$(realpath "$5");helpers=$(realpath "$6");out=$(realpath "$7");mode=${8:-}
[[ "$(git hash-object "$base")" == "$expected" ]] || { echo 'owner mismatch' >&2;exit 2; }
for n in build panel producer-update;do [[ -f "$out/$n.exit" && "$(cat "$out/$n.exit")" == 0 ]] || { echo "no successful $n prefix" >&2;exit 85; };done
for n in race-build race;do if [[ -f "$out/$n.exit" && "$(cat "$out/$n.exit")" != 0 ]];then echo "explicit failed $n preserved" >&2;exit 86;fi;done
grep -q '^--- PASS: TestDF45ProducerIdentity ' "$out/producer-update.txt" || exit 85
grep -q '^--- PASS: ' "$out/panel.txt" || exit 85
[[ -f "$out/final-engine.txt" && -f "$out/inputs.sha256" ]] || exit 85
final=$(cat "$out/final-engine.txt")
[[ "$final" =~ ^[0-9a-f]{40}$ ]] || exit 85
inputs=("$base" "$study/native.patch" "$guard" "$helpers" "$study/regression_test.go")
[[ ! -f "$study/stock_oracle_test.go" ]] || inputs+=("$study/stock_oracle_test.go")
[[ ! -f "$study/large_holdout_test.go" ]] || inputs+=("$study/large_holdout_test.go")
# Historic inputs may live in deleted temp paths; compare ordered content
# SHA, not their old filesystem names.
actual=$(sha256sum "${inputs[@]}"|awk '{print $1}')
recorded=$(awk '{print $1}' "$out/inputs.sha256")
[[ "$actual" == "$recorded" ]] || { echo 'prefix input hashes changed; refuse resumption' >&2;exit 86; }
build=$(mktemp -d "${TMPDIR:-/tmp}/zeros3-resume-stage.XXXXXX")
trap 'rm -rf -- "$build"' EXIT
mkdir "$build/src" "$build/run"
found=
# First try an already produced exact candidate patch; then retained
# post-producer scratch. Neither requires rerunning a completed panel.
if [[ -s "$out/candidate.patch" ]];then
 cp "$base" "$build/src/zeros3.go"
 if (cd "$build/src";patch --fuzz=0 -p1 < "$out/candidate.patch") >/dev/null 2>&1 && [[ "$(git hash-object "$build/src/zeros3.go")" == "$final" ]];then found=patch;fi
fi
if [[ -z "$found" ]];then
 shopt -s nullglob
 for f in "${TMPDIR:-/tmp}"/zeros3-independent.*/src/zeros3.go;do
  [[ "$(git hash-object "$f")" == "$final" ]] || continue
  cp "$f" "$build/src/zeros3.go";found=retained-source;break
 done
fi
[[ -n "$found" ]] || { echo 'exact post-producer source unavailable; preserve prefix logs and rematerialize instead' >&2;exit 85; }
[[ "$(git hash-object "$build/src/zeros3.go")" == "$final" ]] || exit 86
cp "$guard" "$build/src/producer_guard_test.go";cp "$helpers" "$build/src/owner_helpers_test.go";cp "$study/regression_test.go" "$build/src/regression_test.go"
[[ ! -f "$study/stock_oracle_test.go" ]] || cp "$study/stock_oracle_test.go" "$build/src/"
[[ ! -f "$study/large_holdout_test.go" ]] || cp "$study/large_holdout_test.go" "$build/src/"
if [[ "$mode" == --check ]];then printf 'prefix verified; %s exact final %s; no tests rerun\n' "$found" "$final";exit 0;fi
export GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS="${GOMAXPROCS:-2}" GOGC="${GOGC:-35}" GOTMPDIR="$build/run"
cd "$build/src"
run(){ local id=$1;shift;local stamp;stamp=$(date -u +%Y%m%dT%H%M%SZ);if [[ -f "$out/$id.txt" ]];then cp "$out/$id.txt" "$out/$id.interrupted-$stamp.txt";fi;set +e;"$@" >"$out/$id.txt" 2>&1;local x=$?;set -e;echo "$x" >"$out/$id.exit";return "$x"; }
if [[ ! -f "$out/race.exit" ]];then
  # A long interrupted focused race can resume independent top-level tests,
  # never a partial test. Only unit exit 0 tied to exact source/tests/toolchain
  # and explicit PASS is reusable. Retain all partial logs and failed units.
  binding=$(sha256sum "$out/final-engine.txt" "$out/inputs.sha256" "$out/go-version.txt"|awk '{print $1}'|sha256sum|awk '{print $1}')
  if [[ -f "$out/race-units-binding.txt" ]];then
    [[ "$(cat "$out/race-units-binding.txt")" == "$binding" ]] || exit 86
  else
    printf '%s\n' "$binding" >"$out/race-units-binding.txt"
  fi
  mapfile -t names < <(printf '%s\n' TestDF45ProducerIdentity; sed -n 's/^--- PASS: \([^ ]*\) .*/\1/p' "$out/panel.txt")
  for name in "${names[@]}";do
    [[ "$name" =~ ^Test[A-Za-z0-9_]+$ ]] || exit 86
    if [[ -f "$out/race-unit-$name.exit" ]];then
      [[ "$(cat "$out/race-unit-$name.exit")" == 0 ]] || exit 86
      grep -Fq -- "--- PASS: $name " "$out/race-unit-$name.txt" || exit 86
    fi
  done
  run race-build go test -race -c -o "$build/test" *.go
  for name in "${names[@]}";do
    if [[ -f "$out/race-unit-$name.exit" ]];then continue;fi
    if ! run "race-unit-$name" env GOGC=90 "$build/test" -test.run "^$name$" -test.v -test.timeout=15m;then
      cp "$out/race-unit-$name.exit" "$out/race.exit";exit 86
    fi
    grep -Fq -- "--- PASS: $name " "$out/race-unit-$name.txt" || { echo 125 >"$out/race.exit";exit 86; }
  done
  stamp=$(date -u +%Y%m%dT%H%M%SZ)
  if [[ -f "$out/race.txt" ]];then cp "$out/race.txt" "$out/race.interrupted-$stamp.txt";fi
  : >"$out/race.txt"
  for name in "${names[@]}";do cat "$out/race-unit-$name.txt" >>"$out/race.txt";done
  printf '%s\n' 'All independent exact-source focused race processes completed with zero exit status.' >>"$out/race.txt"
  echo 0 >"$out/race.exit"
fi
while IFS= read -r name;do grep -Fq -- "--- PASS: $name " "$out/race.txt" || exit 86;done < <(sed -n 's/^--- PASS: \([^ ]*\) .*/\1/p' "$out/panel.txt")
grep -q '^--- PASS: TestDF45ProducerIdentity ' "$out/race.txt" || exit 86
diff -u --label a/zeros3.go "$base" --label b/zeros3.go zeros3.go > "$out/candidate.patch" || [[ $? = 1 ]]
mkdir "$build/replay";cp "$base" "$build/replay/zeros3.go"
(cd "$build/replay";patch --fuzz=0 -p1 <"$out/candidate.patch";cmp zeros3.go "$build/src/zeros3.go";git hash-object zeros3.go;sha256sum zeros3.go) >"$out/replay.txt"
echo 0 >"$out/qualification.exit"
printf 'resumed only missing race/replay from %s exact source %s\n' "$found" "$final" >"$out/resumption.txt"
