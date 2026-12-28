#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
# Recover the actual existing producer fixture rather than inventing replacement input.
# Archived lifecycle pieces are in 2932/fixtures/zs-tiledb-lifecycle2920.*.
# The exact 2918 pinned wheel is reconstructed by its original download script.
p="$base/zs-file-reference3138/inline.parquet"
if test -f "$p" && test "$(sha256sum "$p" | cut -d' ' -f1)" = c6d8bca560735efcd4fdca1b7cf3d86ff0a6b0c5861290dba27707251d5b9292;then exit 0;fi
python studies/2932/restore.py "$base"
if ! test -d "$base/zs-tiledb2918/tiledb";then python studies/2918/fetch-tiledb.py "$base/zs-tiledb2918";fi
bash recovery-support/restore-cog3062.sh
bash recovery-support/restore-cog-history3110.sh
bash recovery-support/restore-file-reference3138.sh
test "$(sha256sum "$p" | cut -d' ' -f1)" = c6d8bca560735efcd4fdca1b7cf3d86ff0a6b0c5861290dba27707251d5b9292
