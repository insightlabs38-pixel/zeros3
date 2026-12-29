#!/usr/bin/env bash
# Reproduce one independently pinned native study, never an owner checkout or cumulative patch.
set -euo pipefail
if [[ $# != 7 ]]; then
  echo 'Usage: qualify-independent.sh OWNER_GO OWNER_BLOB CANDIDATE_DIR TEST_REGEX GUARD_GO HELPERS_GO OUTPUT_DIR' >&2
  exit 2
fi
base=$(realpath "$1"); expected="$2"; study=$(realpath "$3"); select="$4"
guard=$(realpath "$5"); helpers=$(realpath "$6"); mkdir -p "$7"; out=$(realpath "$7")
[[ "$(git hash-object "$base")" == "$expected" ]] || { echo "Owner blob mismatch"; exit 2; }
[[ -f "$study/native.patch" && -f "$study/regression_test.go" ]] || exit 2
[[ "$out" != "$study" && "$out" != "$(dirname "$base")" ]]
# Runners reconstruct the exact parent and producer fixtures first and hold
# the single stage lock. A completed prefix resumes only the missing gate.
if [[ -f "$out/qualification.exit" ]];then exit "$(cat "$out/qualification.exit")";fi
for stage in build panel producer-update race-build race;do
  if [[ -f "$out/$stage.exit" && "$(cat "$out/$stage.exit")" != 0 ]];then
    echo "Preserve explicit failed $stage receipt" >&2;exit 86
  fi
done
if [[ -f "$out/producer-update.exit" ]];then
  exec bash /tmp/zs-resume/recovery-support/resume-native-race-granular-20261229.sh "$base" "$expected" "$study" "$select" "$guard" "$helpers" "$out"
fi
build=$(mktemp -d "${TMPDIR:-/tmp}/zeros3-independent.XXXXXX")
trap 'rm -rf -- "$build"' EXIT
mkdir "$build/src" "$build/run"
# Only writes to private newly created scratch and explicit output.
cp "$base" "$build/src/zeros3.go"
(cd "$build/src";patch --fuzz=0 -p1 < "$study/native.patch") > "$out/apply.txt"
cp "$guard" "$build/src/producer_guard_test.go"
cp "$helpers" "$build/src/owner_helpers_test.go"
cp "$study/regression_test.go" "$build/src/regression_test.go"
[[ ! -f "$study/stock_oracle_test.go" ]] || cp "$study/stock_oracle_test.go" "$build/src/"
[[ ! -f "$study/large_holdout_test.go" ]] || cp "$study/large_holdout_test.go" "$build/src/"
export GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS="${GOMAXPROCS:-2}" GOGC="${GOGC:-35}" GOTMPDIR="$build/run"
cd "$build/src"
run(){ local id=$1; shift; set +e; "$@" > "$out/$id.txt" 2>&1; local x=$?; set -e; echo "$x" > "$out/$id.exit"; return "$x"; }
go version > "$out/go-version.txt"
sha256sum "$base" "$study/native.patch" "$guard" "$helpers" "$study/regression_test.go" > "$out/inputs.sha256"
[[ ! -f "$study/stock_oracle_test.go" ]] || sha256sum "$study/stock_oracle_test.go" >> "$out/inputs.sha256"
[[ ! -f "$study/large_holdout_test.go" ]] || sha256sum "$study/large_holdout_test.go" >> "$out/inputs.sha256"
git hash-object zeros3.go > "$out/pre-engine.txt"
run build go test -c -o "$build/test" *.go
run panel env GOGC=90 "$build/test" -test.run "$select" -test.v -test.timeout=15m
# A misspelled selector or entirely skipped panel is never qualification.
if ! grep -q '^=== RUN ' "$out/panel.txt" || ! grep -q '^--- PASS: ' "$out/panel.txt";then
  echo 125 > "$out/panel.exit"; echo 125 > "$out/qualification.exit"; exit 125
fi
run producer-update env ZEROS3_PRODUCER_UPDATE=1 GOGC=90 "$build/test" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=10m
if ! grep -q '^--- PASS: TestDF45ProducerIdentity ' "$out/producer-update.txt";then
  echo 125 > "$out/producer-update.exit";echo 125 > "$out/qualification.exit";exit 125
fi
rm "$build/test"
git hash-object zeros3.go > "$out/final-engine.txt"
# Persist a verified exact source prefix before the longest gate. A prefix
# never counts as acceptance: qualification.exit is emitted only after race.
diff -u --label a/zeros3.go "$base" --label b/zeros3.go zeros3.go > "$out/candidate.patch" || [[ $? = 1 ]]
mkdir "$build/replay"; cp "$base" "$build/replay/zeros3.go"
(cd "$build/replay";patch --fuzz=0 -p1 < "$out/candidate.patch";cmp zeros3.go "$build/src/zeros3.go";git hash-object zeros3.go;sha256sum zeros3.go) > "$out/prefix-replay.txt"
run race-build go test -race -c -o "$build/test" *.go
run race env GOGC=90 "$build/test" -test.run "$select|^TestDF45ProducerIdentity$" -test.v -test.timeout=15m
# Match every top-level normal PASS in race; producer-only success is not
# a substitute for the candidate's actual regression test.
while IFS= read -r name;do
  if ! grep -Fq -- "--- PASS: $name " "$out/race.txt";then
    echo 125 > "$out/race.exit";echo 125 > "$out/qualification.exit";exit 125
  fi
done < <(sed -n 's/^--- PASS: \([^ ]*\) .*/\1/p' "$out/panel.txt")
if ! grep -q '^--- PASS: TestDF45ProducerIdentity ' "$out/race.txt";then
  echo 125 > "$out/race.exit";echo 125 > "$out/qualification.exit";exit 125
fi
# The verified normal/producer prefix replay must remain exact after race.
cmp "$build/replay/zeros3.go" zeros3.go
test "$(git hash-object zeros3.go)" = "$(cat "$out/final-engine.txt")"
cp "$out/prefix-replay.txt" "$out/replay.txt"
echo 0 > "$out/qualification.exit"
