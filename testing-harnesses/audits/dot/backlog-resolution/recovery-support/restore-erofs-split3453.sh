#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
bash recovery-support/restore-erofs3448.sh
d="$base/zs-erofs3448/split3453"
if test -f "$d/index-1.img" && test -f "$d/source.tar" && echo "46e6efc4600529a34d06ad74027bb0c49d2bc1f0dfeb35462555d4996667fc73  $d/index-1.img" | sha256sum -c --status && echo "a8d1f91b432dee1c379e6e9a1a90edd8f90874086942d211098d91b264da900e  $d/source.tar"|sha256sum -c --status;then exit 0;fi
mkdir -p "$d"
python studies/3453/producer.py "$base" > "$d/reproduced.json"
cmp "$d/reproduced.json" studies/3453/out/result.json
