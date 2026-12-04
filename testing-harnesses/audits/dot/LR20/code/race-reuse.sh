#!/usr/bin/env bash
set -euo pipefail
go=$(command -v "${GO:-go}")
export PATH="$(dirname "$go"):$PATH" GOMAXPROCS=4
root=$(pwd); native=$(realpath "$1"); ma30=$(realpath "$2")
export MA30_FIXTURES="$ma30/native-fixtures" MA30_SQLITE="$ma30/field.db" MA30_TAR="$3"
python3 - "$native" "$root" <<'PY' > variants/native-reuse-race.json
import json,sys
n,r=sys.argv[1:]
with open(r+'/variants/native-reuse.json') as f: cfg=json.load(f)
cfg['Replace'][n+'/lr20_slow_test.go']=r+'/slow_test.go'
print(json.dumps(cfg))
PY
(cd "$native"; "$go" test -overlay "$root/variants/native-reuse-race.json" -race -v -count=1 -run '^(TestLR20Native(Signed|EarlyClose)|TestLR20SlowSignedOwner|TestRep(ConcurrentReadsMixedTiers|ConcurrentPutsAndReads))$' .) > raw/reuse-race.log 2>&1
