#!/bin/bash
# fetch_tars.sh URL TAG_REGEX N OUTDIR: the last N tags (by creator date) matching TAG_REGEX, one `git archive` tar each
# (NNN-tag.tar), and dates.tsv (tar, tag, unix creator date). Public repositories only; read-only clone.
set -euo pipefail
url=$1; re=$2; n=$3; out=$4
mkdir -p "$out"; out=$(cd "$out" && pwd); bare="$out/.git-bare"
[ -d "$bare" ] || git clone -q --bare "$url" "$bare"
git -C "$bare" for-each-ref --sort=creatordate --format='%(refname:short) %(creatordate:unix)' refs/tags \
  | grep -E "^($re) " | tail -n "$n" > "$out/.tags"
: > "$out/dates.tsv"; i=0
while read -r tag date; do
  f=$(printf '%03d-%s.tar' $i "$(echo "$tag" | tr '/' '_')")
  [ -s "$out/$f" ] || git -C "$bare" archive --format=tar -o "$out/$f" "$tag"
  printf '%s\t%s\t%s\n' "$f" "$tag" "$date" >> "$out/dates.tsv"; i=$((i+1))
done < "$out/.tags"
rm -rf "$bare" "$out/.tags"
