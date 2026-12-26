#!/usr/bin/env bash
# Reference-only dispatch for the explicitly listed immutable owner sources.
# Called under existing serial native lock. No candidate patches are combined.
# Every test runs in its own fresh process and receipt. If shared compilation
# fails, fall back to the original individual runner rather than blocking.
set -euo pipefail
rd=$(dirname "$(realpath "$0")")
single="$rd/qualify-reference.single-20261226T1617.sh"
expected="${2:-}"
family=""
suffixes=""
if [[ $# = 6 && "$expected" = 13e90f420eedb4c0e3563f9919cbaf2fcf467ae9 && "$(realpath "$1")" = /tmp/zs-base211/zeros3.go ]];then
 family=df211
 suffixes="1617 1644 1739 1916 1926 1900"
elif [[ $# = 6 && "$expected" = 57fb5ab3bb14a7bbd6c84ac480afda30296e8156 && "$(realpath "$1")" = /tmp/zs-base215/zeros3.go ]];then
 family=df215
 suffixes="1943 1941 1940 1938 1936 1935"
fi
if [[ -n "$family" && "$(realpath "$5")" = /tmp/zs-resume/owner_helpers1467_test.go ]];then
 row=""
 for suffix in $suffixes;do
  plan="$rd/reference-group-$family-20261226T${suffix}.tsv"
  group="/tmp/zs-resume/reference-group-$family-${suffix}"
  row=$(awk -F '\t' -v s="$(realpath "$3")" -v r="$4" -v o="$(realpath -m "$6")" '$2==s&&$3==r&&$4==o{print $1}' "$plan")
  [[ -z "$row" ]] || break
 done
 if [[ -n "$row" ]];then
  mkdir -p "$group"
  if [[ ! -f "$group/attempted" ]];then
   # Do not infer any result from a shared compiler failure.
   set +e
   bash "$rd/qualify-reference-group.sh" "$1" "$2" "$5" "$plan" "$group"
   x=$?
   set -e
   echo "$x" > "$group/attempted"
   if [[ "$(cat "$group/build.exit" 2>/dev/null)" = 0 ]];then
    while IFS=$'\t' read -r id study regex target envfile;do
     [[ -f "$target/qualification.exit" && -f "$target/panel.txt" ]] || continue
     # Validate the hashed exact inputs in the group receipt before emitting
     # the normal per-study inputs receipt; later edits cannot reuse this run.
     sha256sum "$1" "$5" "$study/regression_test.go" > "$target/inputs.sha256"
     [[ ! -f "$study/stock_oracle_test.go" ]] || sha256sum "$study/stock_oracle_test.go" >> "$target/inputs.sha256"
     if ! (while IFS= read -r line;do grep -Fxq "$line" "$group/input-sha256.txt" || exit 1;done < "$target/inputs.sha256");then
      # This branch is guarded in caller too; do not silently use stale data.
      continue
     fi
     cp "$group/input-sha256.txt" "$target/group-input-sha256.txt"
     cp "$group/go-version.txt" "$target/go-version.txt"
     cp "$group/build.txt" "$target/build.txt"
     cp "$group/build.exit" "$target/build.exit"
     cp "$target/qualification.exit" "$target/panel.exit"
    done < "$plan"
   fi
  fi
  target=$(realpath -m "$6")
  if [[ -f "$target/qualification.exit" && -f "$target/group-input-sha256.txt" && -f "$target/inputs.sha256" && "$(cat "$target/group-engine-blob.txt" 2>/dev/null)" = "$expected" ]] && sha256sum -c "$target/inputs.sha256" >/dev/null;then
   # Exact per-study result from the already-run reference test. A failing
   # native fixture remains a failing result and must be investigated,
   # rather than rerun without a changed input.
   x=$(cat "$target/qualification.exit")
   exit "$x"
  fi
 fi
fi
exec bash "$single" "$@"
