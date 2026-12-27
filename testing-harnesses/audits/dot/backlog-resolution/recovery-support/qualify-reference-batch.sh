#!/bin/bash
# Compile multiple independent *test-only* references on one exact owner,
# then launch each selected panel in a separate process. No production patch
# stacking, no whole-engine combined qualification. Caller holds native lock.
set -euo pipefail
[[ $# = 5 ]] || { echo 'usage: BASE BLOB HELPERS SPEC_TSV BUILD_EVIDENCE_DIR' >&2;exit 2; }
base=$(realpath "$1");blob="$2";helpers=$(realpath "$3");spec=$(realpath "$4");mkdir -p "$5";shared=$(realpath "$5")
[[ "$(git hash-object "$base")" = "$blob" ]] || exit 2
build=$(mktemp -d "${TMPDIR:-/tmp}/zeros3-refbatch.XXXXXX");trap 'rm -rf -- "$build"' EXIT
mkdir "$build/src" "$build/run"; cp "$base" "$build/src/zeros3.go";cp "$helpers" "$build/src/owner_helpers_test.go"
cp "$spec" "$shared/spec.tsv"
dirs=();sels=();outs=();srcs=()
while IFS=$'\t' read -r dir selector out;do
 [[ -n "$dir" && -n "$selector" && -n "$out" ]]
 dir=$(realpath "$dir");mkdir -p "$out";out=$(realpath "$out")
 # Each source is a reviewed test-only file with no init side effects.
 source="$dir/regression_test.go";[[ -f "$source" && ! -f "$dir/native.patch" ]]
 if [[ -f "$out/qualification.exit" ]] || compgen -G "$out/*.exit" >/dev/null;then continue;fi
 if grep -Eq '^func init\(' "$source";then echo "init not allowed $source" >&2;exit 2;fi
 dirs+=("$dir");sels+=("$selector");outs+=("$out");srcs+=("$source")
 cp "$source" "$build/src/ref_$(basename "$dir")_test.go"
done < "$spec"
[[ ${#dirs[@]} -ge 1 ]] || exit 0
export GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS="${GOMAXPROCS:-2}" GOGC="${GOGC:-35}" GOTMPDIR="$build/run"
cd "$build/src";go version > "$shared/go-version.txt"
sha256sum "$base" "$helpers" "${srcs[@]}" > "$shared/inputs.sha256"
set +e;go test -c -o "$build/test" *.go > "$shared/build.txt" 2>&1;status=$?;set -e
echo "$status" > "$shared/build.exit"
if ((status!=0));then
 echo 'Shared reference build failed; individual sources not qualified, preserve shared diagnostics then isolate in normal harness.' >&2
 exit "$status"
fi
sha256sum "$build/test" > "$shared/binary.sha256"
for i in "${!dirs[@]}";do
 out="${outs[i]}";printf '%s\n' "$blob" > "$out/owner-blob.txt"
 cp "$shared/go-version.txt" "$out/go-version.txt"
 sha256sum "$base" "$helpers" "${srcs[i]}" > "$out/inputs.sha256"
 cp "$shared/inputs.sha256" "$out/shared-build-inputs.sha256"
 cp "$shared/binary.sha256" "$out/shared-binary.sha256"
 printf 'Source compiled with exact owner and listed test-only references; each case runs fresh process. Shared build receipt: %s\n' "$(basename "$shared")" > "$out/build.txt";echo 0 > "$out/build.exit"
 set +e;env GOGC=90 "$build/test" -test.run "${sels[i]}" -test.v -test.timeout=15m > "$out/panel.txt" 2>&1;status=$?;set -e
 if ((status==0)) && { ! grep -q '^=== RUN ' "$out/panel.txt" || ! grep -q '^--- PASS: ' "$out/panel.txt"; };then status=125;fi
 echo "$status" > "$out/panel.exit";echo "$status" > "$out/qualification.exit"
done
