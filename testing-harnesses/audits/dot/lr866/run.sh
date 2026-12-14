#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
test "$(cat lr861/run.exit)" = 0
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f lr866/run.exit || exit 0
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=1 GOFLAGS="-p=1 -buildvcs=false" GOPROXY=off GOSUMDB=off
test "$(git hash-object ma3121/upstream/zeros3.go)" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
(cd lr737/fixture;sha256sum -c ../raw/archives.sha256)
sha256sum -c lr861/fixtures.sha256
export AUDIT_INPUT_KEY="$(python3 -c 'import sqlite3; print(sqlite3.sqlite_version)');$(sha256sum lr866/build.py lr861/fixtures.sha256 lr737/raw/archives.sha256)"
run_phase fixture lr866/raw/fixture.log python3 lr866/build.py
if ! python3 - <<'PY'
import hashlib,json
from pathlib import Path
f=Path("lr866/raw/fixtures.json")
assert f.is_file()
rows=json.loads(f.read_text())["fixtures"]
assert len(rows)==18
for x in rows:
 p=Path("lr866/tmp/snap")/x["fixture"]
 assert p.is_file() and p.stat().st_size==x["bytes"] and hashlib.sha256(p.read_bytes()).hexdigest()==x["sha256"]
PY
then
 # A missing ephemeral body needs regeneration, not reuse of a build marker.
 rm -f lr866/raw/fixture.log.fixture.sha256
 run_phase fixture lr866/raw/fixture.log python3 lr866/build.py
fi
python3 lr861/generate.py ma3121/upstream/zeros3.go lr866/tmp/gear.go
python3 lr866/generate.py lr861/screen.go lr866/tmp/screen.go
cd lr866/tmp
export AUDIT_INPUT_KEY="$(go version);$(sha256sum gear.go screen.go ../raw/fixtures.json);$GOMAXPROCS"
run_phase replay ../raw/replay.json go run gear.go screen.go "$r"
grep -q '"exact_gate_cases": 16384' ../raw/replay.json
python3 ../qualify.py ../raw/replay.json >../raw/holdout.json
printf '0\n' >../run.exit
