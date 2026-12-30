#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor"
d="$base/zs-genomic4094";mkdir -p "$d"
for n in dm6.fa.gz md5sum.txt;do if test ! -f "$d/$n";then curl -fsSL --max-time 90 "https://hgdownload.soe.ucsc.edu/goldenPath/dm6/bigZips/$n" -o "$d/$n";fi;done
echo "2fcace3b24c50300d8ced6ad8fb465ac51cb4820cc20ad6ff801aabd7046aa82  $d/dm6.fa.gz"|sha256sum -c - >&2
test "$(md5sum "$d/dm6.fa.gz"|cut -d' ' -f1)" = 4a5777324403eff92c3650c30af30120
grep -q '^4a5777324403eff92c3650c30af30120  dm6.fa.gz$' "$d/md5sum.txt"
w=$(mktemp -d "$base/zs-native-stage-tmp/fasta4096.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4096/experiment.py "$w/input" "$d"
