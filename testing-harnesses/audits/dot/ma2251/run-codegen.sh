#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; common="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2251/codegen.exit ] || exit 0
test "$(cat ma2251/run.exit)" = 0
work="$(mktemp -d /tmp/zeros3-codegen.XXXXXX)"; trap 'rm -rf -- "$work"' EXIT
export GOTMPDIR="$work" TMPDIR="$PWD/ma2251/tmp" GOTOOLCHAIN=local GOCACHE="$common/cache" PATH="$common/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
cd ma2251/src
go test -c -o "$work/scan.test"
report="../raw/codegen.log"
go version >"$report"
for sym in '\.rsScan$' '\.\(\*authSketch\)\.addFullWindows$' '\.ma2251FusedBlock$'; do
  go tool objdump -s "$sym" "$work/scan.test" >"$work/symbol"
  if ! grep -q '^TEXT ' "$work/symbol"; then
    echo "standalone symbol unavailable: $sym" >>"$report"
    go tool nm "$work/scan.test" | grep -E 'authSketch|rsScan|ma2251FusedBlock' | head -25 >>"$report" || true
    continue
  fi
  awk '/^TEXT /{symbol=$2} /CALL /{++calls; if($0~/runtime\.panic(Index|Slice|Bounds)/)++bounds} /\(SP\)/{++stack} END{printf "%s instructions=%d calls=%d static_bounds_targets=%d stack_refs=%d\n",symbol,NR-1,calls,bounds,stack}' "$work/symbol" >>"$report"
  grep 'CALL ' "$work/symbol"|sed -E 's/^.*CALL[[:space:]]+/  /'|sort|uniq -c >>"$report"
done
printf '0\n' >../codegen.exit
