#!/usr/bin/env bash
set -euo pipefail
work=$1; phase=$2
repo=https://github.com/logpai/loghub.git
if [ ! -f "$work/loghub.ref" ]; then
 [ "$phase" = dev ]
 git ls-remote "$repo" refs/heads/master | awk 'NR==1{print $1}' > "$work/loghub.ref"
fi
rev="$(cat "$work/loghub.ref")"
[[ "$rev" =~ ^[0-9a-f]{40}$ ]]
case "$phase" in
 dev) names=(OpenStack Linux Hadoop);;
 hold) test -s "$work/raw/freeze.json"; names=(HDFS Apache OpenSSH);;
 *) exit 2;;
esac
acquire(){
 local name=$1 url="https://raw.githubusercontent.com/logpai/loghub/$rev/$1/${1}_2k.log"
 curl --fail --silent --show-error --location --retry 1 --max-time 35 --max-filesize 4194304 "$url" -o "$work/inputs/$name.tmp" || return 1
 test "$(wc -l < "$work/inputs/$name.tmp")" -ge 1500 || return 1
 mv "$work/inputs/$name.tmp" "$work/inputs/${name}_2k.log"
 local sha bytes
 sha="$(sha256sum "$work/inputs/${name}_2k.log" | awk '{print $1}')"
 bytes="$(wc -c < "$work/inputs/${name}_2k.log")"
 printf '%s\t%s\t%s\t%s\t%s\n' "$phase" "$name" "$bytes" "$sha" "$url" >> "$work/raw/acquired.tsv"
}
for name in "${names[@]}"; do
 if ! acquire "$name"; then
  if [ "$name" = OpenSSH ]; then acquire BGL; else exit 3; fi
 fi
done
