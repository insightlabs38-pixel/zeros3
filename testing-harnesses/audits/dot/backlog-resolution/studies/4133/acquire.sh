#!/usr/bin/env bash
set -euo pipefail
d=$1;mkdir -p "$d"
base=https://hgdownload.soe.ucsc.edu/goldenPath/sacCer3/bigZips
for n in est.fa.gz est.fa.gz.md5 mrna.fa.gz mrna.fa.gz.md5;do if ! test -f "$d/$n";then curl -fsSL --max-time 90 "$base/$n" -o "$d/$n";fi;done
(cd "$d";md5sum -c est.fa.gz.md5;md5sum -c mrna.fa.gz.md5)
sha256sum "$d"/{est.fa.gz,mrna.fa.gz}
printf '%s  %s\n' c6ee26ee0dd0a6b7d7e35cf398cce7766a3195d959804ea5307ca62a8466bbea "$d/est.fa.gz" d0bb73c96dea398d01af6e6aec7947b12cc0de49d826ad4faa249f88f668e1b1 "$d/mrna.fa.gz"|sha256sum -c -
