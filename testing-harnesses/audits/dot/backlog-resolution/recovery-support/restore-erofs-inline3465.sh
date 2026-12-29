#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
bash recovery-support/restore-erofs-writer3463.sh
d="$base/zs-erofs3448"
if ! test -f "$d/inline3465-a.img" || ! echo "7b10d1f02a469cfc624f3ca400237a69575bc0981aab2c331db01092a0867dcf  $d/inline3465-a.img"|sha256sum -c --status;then
 python studies/3465/writer.py "$base" > "$d/reproduced3465.json"
 cmp "$d/reproduced3465.json" studies/3465/out/result.json
fi
