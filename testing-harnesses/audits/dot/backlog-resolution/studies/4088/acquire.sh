#!/usr/bin/env bash
set -euo pipefail
d=$1;mkdir -p "$d"
base=https://hgdownload.soe.ucsc.edu/goldenPath/sacCer3/bigZips
for n in sacCer3.fa.gz chromFa.tar.gz md5sum.txt;do if test ! -f "$d/$n";then curl -fsSL --max-time 90 "$base/$n" -o "$d/$n";fi;done
printf '%s  %s\n' e3a70396853eff5a012077efbd06cb97d858e12349745d102e316bb8f620f266 "$d/sacCer3.fa.gz" 7538d736aa80168448819c75faf299abe6672061fa38a4606fec8ca4f575c35d "$d/chromFa.tar.gz"|sha256sum -c -
test "$(md5sum "$d/chromFa.tar.gz" | cut -d' ' -f1)" = 08ac8cc0d3005d068049dffa9be22bc4
grep -q '^08ac8cc0d3005d068049dffa9be22bc4  chromFa.tar.gz$' "$d/md5sum.txt"
