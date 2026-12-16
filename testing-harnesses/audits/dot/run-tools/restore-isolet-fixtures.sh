#!/bin/bash
# Restore the public holdout data from its exact archive, never completed tests.
set -euo pipefail
cd "$(dirname "$0")/.."
[ "$(git hash-object owner-df117118/upstream/zeros3.go)" = b63eed58c66386e6246ed503663f5459e3a4c486 ]
root="$PWD";stored="$root/lr1102/fixtures"
if python3 ma4490/manifest.py lr1102/raw/files.jsonl "$stored" >/dev/null 2>&1;then
 echo 'Public holdout fixtures match recorded hashes; no reconstruction.'
 exit 0
fi
store="${ZS_ISOLET_RESTORE_CACHE:-/tmp/zs-isolet-restore}"
mkdir -p "$store"
proof="$root/lr1102/raw/source.sha256"
if ! (cd "$store";sha256sum -c "$proof" >/dev/null 2>&1);then
 curl -fSsL --max-time 60 'https://archive.ics.uci.edu/static/public/54/isolet.zip' -o "$store/isolet.zip"
fi
(cd "$store";sha256sum -c "$proof")
bash run-tools/restore-wide-vortex.sh --wheels-only
export PYTHONPATH="${ZS_VX_RESTORE_CACHE:-/tmp/zs-vortex-restore}/vendor" RAYON_NUM_THREADS=2 OPENBLAS_NUM_THREADS=1
mkdir -p "$store/files"
python3 lr1102/materialize.py "$store/isolet.zip" "$store/files" >"$store/files.jsonl"
cmp "$store/files.jsonl" lr1102/raw/files.jsonl
if [ -L "$stored" ];then
 [ ! -e "$stored" ] || { echo 'Holdout existing link did not match; refusing overwrite.' >&2; exit 1; }
 rm -- "$stored"
fi
if [ -e "$stored" ];then
 echo 'Holdout existing directory did not match; refusing overwrite.' >&2;exit 1
fi
ln -s "$store/files" "$stored"
python3 ma4490/manifest.py lr1102/raw/files.jsonl "$stored" >/dev/null
