#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$(realpath "$0")")/../.."
mkdir -p /tmp/zs-plan5675 studies/5675/out
base=https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/e3b26b4a328a1464bc28a4b732a2f67174280eaa/testing-harnesses/audits/dot/backlog-resolution/studies/3626/out
for f in physical-snapshots.json trace.json;do
 if [[ ! -f /tmp/zs-plan5675/$f ]];then curl -fLsS --retry 2 --max-time 60 "$base/$f" -o "/tmp/zs-plan5675/$f";fi
done
sha256sum -c studies/5675/out/fixture.sha256
PYTHONHASHSEED=0 python studies/5675/reference.py /tmp/zs-plan5675 studies/5675/out
