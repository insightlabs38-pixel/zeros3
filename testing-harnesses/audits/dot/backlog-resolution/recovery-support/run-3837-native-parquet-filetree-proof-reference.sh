#!/usr/bin/env bash
set -euo pipefail
# Superseded before any native execution: 3839 retains all original proof
# checks and adds exact incremental recipient possession controls. Current
# sequential queue may already reference this path, so delegate rather than
# compile and run the same full proof suite twice. Original runner retained.
cd /tmp/zs-resume
bash recovery-support/run-3839-native-parquet-incremental-proof-reference.sh
