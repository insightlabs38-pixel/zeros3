#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
d="$(dirname "$PWD")"
a=ma3306/upstream/zeros3.go
b=ma3335/upstream/zeros3.go
test "$(git hash-object "$a")" = be277f7dbbd5c1720a7eabbebb97b1e6712ebdf9
test "$(git hash-object "$b")" = cb73ae26516bdb211defa9fbf6a6aaee7f7b907b
mkdir -p ma3336/raw
exe="$(mktemp /tmp/zeros3-ast.XXXXXX)"
trap 'rm -f "$exe"' EXIT
env GOTOOLCHAIN=local GOMAXPROCS=2 GOCACHE="$d/cache" "$d/toolchain/go/bin/go" build -o "$exe" ma3336/compare.go
"$exe" "$a" "$b" \
 '(*Store).applyHistoryPrune' buildPruneFrames parsePruneHistoryPayload \
 '(*Store).planHistoryRemoval' '(*Store).PlanHistoryPrune' '(*Store).historyRows' '(*Store).markMemoForget' \
 '(*Journal).publishUnit' postAuthorityImportBatch partitionAuthoritySources \
 txnUnitsOf readTxnUnits scanSegmentFile scanJournalRange '(*Store).ingestPipelinedTo' \
 '(*Store).maintainPass' '(*Store).maintPackLoose' '(*authDeltaBody).prefetchFrames' '(*pdEncoder).write' >ma3336/raw/decls.json
python3 - <<'PY'
from collections import Counter
from pathlib import Path
import json
r=json.loads(Path('ma3336/raw/decls.json').read_bytes())
c=Counter(x['state'] for x in r)
assert c=={'exact':15,'changed':3,'added':1},c
print('MA3336 exact:',dict(c))
PY
