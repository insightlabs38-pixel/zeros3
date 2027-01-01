#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5223/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_ROOT5208="$r"
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test "$(cat studies/5208/out/qualification.exit)" = 0
if [[ ! -f owner251/zeros3.go ]];then
 mkdir -p owner251
 python - <<'PYR'
import urllib.request,hashlib,pathlib
u='https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/7498f738db0ae013e84d3e32864b54b44660912d/zeros3.go'
b=urllib.request.urlopen(u,timeout=60).read();assert hashlib.sha256(b).hexdigest()=='fe52c5a3770d51fdefb808aeb18a7dd10b1547a103d59877e0af5833fbe23ea4';pathlib.Path('owner251/zeros3.go').write_bytes(b)
PYR
fi
test "$(git hash-object owner251/zeros3.go)" = c6317f4abacfed766782500b29789913bf1ebf07
sha256sum -c "$out/inputs-preflight.sha256"
if ! sha256sum -c studies/5072/out/inputs.sha256 >/dev/null 2>&1;then python studies/5072/fetch.py >"$out/fixture-recovery.jsonl";fi
sha256sum -c studies/5072/out/inputs.sha256 >/dev/null
for i in 5195 5196 5198 5200 5207;do python studies/$i/restore_fixture.py;done
python studies/5208/restore_empty.py
python studies/5223/prep_fixture.py
tool=/tmp/zs-go1275
if [[ ! -x "$tool/go/bin/go" ]];then
 mkdir -p "$tool";z=$(mktemp /tmp/go1275.XXXXXX.tar.gz);trap 'rm -f -- "$z"' EXIT
 curl --fail --location --retry 2 --max-time 180 -sS https://go.dev/dl/go1.27.5.linux-amd64.tar.gz -o "$z"
 printf '174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91  %s\n' "$z"|sha256sum -c -
 test "$(stat -c%s "$z")" = 70771336
 tar -xzf "$z" -C "$tool";rm -f "$z";trap - EXIT
fi
export PATH="$tool/go/bin:$PATH";test "$(go version)" = 'go version go1.27.5 linux/amd64'
parent=$(mktemp -d /tmp/zs-5223-parent.XXXXXX);trap 'rm -rf "$parent"' EXIT
cp owner251/zeros3.go "$parent/zeros3.go";patch --fuzz=0 -p1 -d "$parent" <studies/5208/out/candidate.patch
test "$(git hash-object "$parent/zeros3.go")" = 4c35e6311d3d4030aef07e202e9075b824f279c8
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$parent/zeros3.go" 4c35e6311d3d4030aef07e202e9075b824f279c8 studies/5223 '^Test(TableV3(NativePlan5208|CLIHelper5208|CLI5208|MetadataControls5208)|V3Decimal(Exact|Boundaries)5223)$' studies/5184/producer_guard251_selected_test.go owner_helpers1467_test.go "$out"
