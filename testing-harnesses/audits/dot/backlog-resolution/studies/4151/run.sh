#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780/zs-meshopt4151
bash studies/4151/acquire.sh "$base"
(cd "$base";sha256sum -c /tmp/zs-resume/studies/4151/out/source.sha256)
set +e
node studies/4151/experiment.mjs "$base" >studies/4151/out/result.json 2>studies/4151/out/error.txt
x=$?;set -e;echo "$x" >studies/4151/out/qualification.exit;exit "$x"
