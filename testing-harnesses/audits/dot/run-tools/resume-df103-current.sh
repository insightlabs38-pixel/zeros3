#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
exec 8>resume-df103-current.lock
flock -n 8 || { echo "DF103 resume already running"; exit 0; }
if [[ ! -f ma3335/upstream/zeros3.go || "$(git hash-object ma3335/upstream/zeros3.go)" != cb73ae26516bdb211defa9fbf6a6aaee7f7b907b ]];then
    python3 ma3335/hydrate.py
fi
for stage in ma3335 ma3337 ma3338 ma3339 ma3340 ma3342 ma3343 ma3344 ma3345;do
    if [[ ! -f "$stage/run.exit" || "$(cat "$stage/run.exit")" != 0 ]];then
        bash "$stage/run.sh"
    fi
done
