#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 8>resume-df103-current.lock;flock -w 7200 8
exec 9>native-stage-0329.lock;flock -w 7200 9
pin="$root/owner-df123124/upstream"
test "$(git hash-object "$pin/zeros3.go")" = 9ad1f5781e42094dc7573beacee8df0a469fac7a
python3 - "$pin/zeros3.go" ma4812/compact_test.go <<'PYTHON_CHECK'
from pathlib import Path
import sys
def extract(p):
    s=Path(p).read_text()
    i=s.index("func readPeerBody(")
    return s[i:s.index("\n}",i)+2]
assert extract(sys.argv[1]) == extract(sys.argv[2]), "prototype changed the stock baseline"
PYTHON_CHECK
# The model creates disk fixtures. Reclaim only the dedicated Go cache
# under both native locks; don't interfere with another phase.
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 430000000 --age-hours 0 >&2
out="$root/ma4814";mkdir -p "$out/raw" "$out/stores"
findmnt -no FSTYPE -T "$out/stores" >"$out/raw/storage-fstype.txt"
grep -qx ext4 "$out/raw/storage-fstype.txt"
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOFLAGS="-p=1 -buildvcs=false"
t="$(mktemp -d /tmp/zs-ma4814-inventory.XXXXXX)";trap 'rm -rf -- "$t"' EXIT
export TMPDIR="$out/stores" GOTMPDIR="$t"
cp "$root/ma4812/compact_test.go" "$t/compact_test.go"
cp "$out/buffered_test.go" "$t/buffered_test.go"
cd "$t"
export AUDIT_INPUT_KEY="$(python3 "$root/run-tools/hash-phase-inputs.py"  --file base-fixture=compact_test.go --file fixture=buffered_test.go --file "owner=$root/owner-df123124/manifest.json" --file "go-executable=$(command -v go)"  --value "toolchain=$(go version)" --value "go-flags=$GOFLAGS" --value "storage=$(cat "$out/raw/storage-fstype.txt")")"
run_phase owner-focus "$out/raw/owner-focus.log" go test -count=1 -v -run '^TestMA4814' compact_test.go buffered_test.go
run_phase owner-race "$out/raw/owner-race.log" go test -race -count=1 -v -run '^TestMA4814' compact_test.go buffered_test.go
printf '0\n' >"$out/run.exit"
