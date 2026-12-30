#!/usr/bin/env bash
set -euo pipefail
d="$1";mkdir -p "$d"
for pair in 'mrna.fa.gz 5b9efe9484a0bab6cdc8aca253d42a2e' 'refMrna.fa.gz 44a30ca26fdd27834fa93f79fe9b802e';do
 read -r f md5 <<<"$pair"
 if ! test -f "$d/$f";then curl -fsSL --max-time 120 --retry 1 "https://hgdownload.soe.ucsc.edu/goldenPath/ce11/bigZips/$f" -o "$d/$f.part";echo "$md5  $d/$f.part"|md5sum -c -;mv "$d/$f.part" "$d/$f";fi
 echo "$md5  $d/$f"|md5sum -c -
done
(cd "$d";sha256sum -c /tmp/zs-resume/studies/4155/out/source.sha256)
