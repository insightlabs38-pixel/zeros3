#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
bash ma3790/build-fixture.sh
bash ma3818/ofs-fixture.sh
bash ma3820/zlib-fixture.sh
d="$(mktemp -d /tmp/ma3880-offline.XXXXXX)"
trap 'rm -rf -- "$d"' EXIT
for pair in go:ma3818/tmp/ofs.pack zlib:ma3820/tmp/ofs.pack; do
 a=${pair%%:*}; p=${pair#*:}; cp "$p" "$d/$a.pack"
 sha256sum "$p"
 git index-pack --strict -o "$d/$a.idx" "$d/$a.pack" >/dev/null
 git verify-pack -v "$d/$a.idx" | awk -v family="$a" '
 length($1)==40{
    n++;if(NF==5){sz[$1]=$3;total+=$3}
    else if(NF>=7){parent[$7]++;d++}
 }
 END{
    if(n==0||d==0||d>=n)exit 2
    for(k in sz)if(!(k in parent)){b+=sz[k];l++}
    printf "%s entries=%d deltas=%d roots=%d unreferenced=%d root_plain=%d eligible_plain=%d\n",family,n,d,n-d,l,total,b
 }'
done
