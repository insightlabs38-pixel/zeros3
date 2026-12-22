#!/bin/bash
# Cumulative distro trees: T00 = every package at its noble release version; T<k> = T<k-1> with package k
# upgraded to its noble-updates version (old files removed, new deb extracted), as dpkg would leave the files.
# usage: mk_distro_trees.sh DEBDIR OUTDIR PKG...
set -euo pipefail
debs=$1; out=$2; shift 2
rm -rf "$out"; mkdir -p "$out/T00"
# versions ordered by dpkg's own comparison (sort -V misorders Debian revisions)
ver() {
  local fs=("$debs"/"$1"_*.deb) out=() f g
  for f in "${fs[@]}"; do # insertion sort by dpkg --compare-versions
    local placed=() done=0
    for g in "${out[@]}"; do
      if [ $done = 0 ] && dpkg --compare-versions "$(dpkg-deb -f "$f" Version)" lt "$(dpkg-deb -f "$g" Version)"; then placed+=("$f"); done=1; fi
      placed+=("$g")
    done
    [ $done = 0 ] && placed+=("$f")
    out=("${placed[@]}")
  done
  printf '%s\n' "${out[@]}"
}
for p in "$@"; do
  old=$(ver "$p" | head -1)
  dpkg-deb -x "$old" "$out/T00"
done
k=0
for p in "$@"; do
  old=$(ver "$p" | head -1); new=$(ver "$p" | tail -1)
  [ "$old" = "$new" ] && continue
  prev=$(printf '%s/T%02d' "$out" $k); k=$((k+1)); cur=$(printf '%s/T%02d' "$out" $k)
  cp -al "$prev" "$cur"
  dpkg-deb --fsys-tarfile "$old" | tar -t | grep -v '/$' | sed 's#^\./##' | while read -r f; do rm -f "$cur/$f"; done
  dpkg-deb -x "$new" "$cur"
  echo "$cur $(basename "$old") -> $(basename "$new")"
done
