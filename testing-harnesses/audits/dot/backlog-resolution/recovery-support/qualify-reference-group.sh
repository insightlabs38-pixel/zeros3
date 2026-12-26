#!/usr/bin/env bash
# Build a single immutable owner source with multiple independent reference
# test sets. Each test suite gets a fresh process, output and exact receipt.
# Never use for native patches, producer changes or cumulative qualification.
set -euo pipefail
[[ $# = 5 ]] || { echo "Usage: $0 EXACT_GO EXPECTED_GIT_BLOB HELPERS_GO STUDIES_TSV GROUP_OUTPUT" >&2;exit 2; }
base=$(realpath "$1");expected="$2";helpers=$(realpath "$3");plan=$(realpath "$4")
mkdir -p "$5";out=$(realpath "$5")
[[ $(git hash-object "$base") = "$expected" ]] || { echo 'Exact source mismatch' >&2;exit 2; }
build=$(mktemp -d "${TMPDIR:-/tmp}/zs-reference-group.XXXXXX")
trap 'rm -rf -- "$build"' EXIT
mkdir "$build/src" "$build/run"
cp "$base" "$build/src/zeros3.go";cp "$helpers" "$build/src/owner_helpers_test.go"
declare -a names=() suites=() outputs=() envs=()
declare -A registered=()
: > "$out/input-sha256.txt";sha256sum "$base" "$helpers" "$plan" >> "$out/input-sha256.txt"
# TSV: unique simple ID, study directory, exact test regex, output directory,
# optional path to a plain KEY=VALUE env file (put '-' for none).
while IFS=$'\t' read -r id study regex target environ extra;do
 [[ -n "$id" && "$id" != \#* ]] || continue
 [[ "$id" =~ ^[A-Za-z0-9_]+$ && -n "$regex" && -n "$target" && -z "$extra" && ! ${registered[$id]+yes} ]] || { echo "Invalid or duplicate row $id" >&2;exit 2; }
 registered[$id]=1
 study=$(realpath "$study");mkdir -p "$target";target=$(realpath "$target")
 [[ "$study" != "$target" && "$target" != "$out" && -f "$study/regression_test.go" ]] || { echo "Invalid reference paths: $id" >&2;exit 2; }
 if [[ "$environ" != "-" ]];then environ=$(realpath "$environ");[[ -f "$environ" ]];fi
 cp "$study/regression_test.go" "$build/src/ref_${id}_test.go"
 sha256sum "$study/regression_test.go" >> "$out/input-sha256.txt"
 if [[ -f "$study/stock_oracle_test.go" ]];then
  cp "$study/stock_oracle_test.go" "$build/src/oracle_${id}_test.go"
  sha256sum "$study/stock_oracle_test.go" >> "$out/input-sha256.txt"
 fi
 if [[ "$environ" != "-" ]];then sha256sum "$environ" >> "$out/input-sha256.txt";fi
 names+=("$id");suites+=("$regex");outputs+=("$target");envs+=("$environ")
done < "$plan"
(( ${#names[@]} > 0 )) || { echo 'No reference rows' >&2;exit 2; }
export GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS="${GOMAXPROCS:-2}" GOGC="${GOGC:-35}" GOTMPDIR="$build/run"
cd "$build/src";go version > "$out/go-version.txt"
status=0
go test -c -o "$build/test" *.go > "$out/build.txt" 2>&1 || status=$?
echo "$status" > "$out/build.exit"
if [[ "$status" != 0 ]];then
 echo "Shared compilation failed. Inspect named source in $out/build.txt; do not infer any individual normal result." >&2
 exit "$status"
fi
git hash-object zeros3.go > "$out/engine-blob.txt"
sha256sum "$build/test" > "$out/binary-sha256.txt"
: > "$out/results.tsv"
overall=0
for i in "${!names[@]}";do
 id="${names[$i]}";target="${outputs[$i]}"
 declare -a args=()
 if [[ "${envs[$i]}" != "-" ]];then
  while IFS= read -r line || [[ -n "$line" ]];do
   [[ -z "$line" || "$line" == \#* ]] && continue
   key=${line%%=*}
   [[ "$line" == *=* && "$key" =~ ^ZEROS3_[A-Za-z0-9_]+$ ]] || { echo "Invalid fixture environment key $key in $id" >&2;exit 2; }
   args+=("$line")
  done < "${envs[$i]}"
 fi
 status=0
 env "${args[@]}" GOGC=90 "$build/test" -test.run "${suites[$i]}" -test.v -test.timeout=15m > "$target/panel.txt" 2>&1 || status=$?
 # A misspelled selector must not be counted as a successful empty run.
 if ! grep -q '^=== RUN ' "$target/panel.txt";then status=125;fi
 echo "$status" > "$target/qualification.exit"
 cp "$out/binary-sha256.txt" "$target/group-binary-sha256.txt"
 cp "$out/engine-blob.txt" "$target/group-engine-blob.txt"
 printf '%s\t%s\t%s\n' "$id" "$status" "${suites[$i]}" >> "$out/results.tsv"
 [[ "$status" == 0 ]] || overall=1
done
cmp "$base" zeros3.go
echo "$overall" > "$out/qualification.exit"
exit "$overall"
