#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma627";src="$r/ma626/native";out="$o/composed"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd "$src";sha256sum -c "$r/ma626/native.source.sha256")
mkdir -p "$out";test -s "$out/zeros3.go" || cp -al "$src/." "$out/"
cd "$out";cp "$src/zeros3.go" tmp.go.bak;mv tmp.go.bak zeros3.go
git apply --no-index "$o/ma627-rebalance-live.patch"
sha256sum zeros3.go >"$o/composed-pregen.sha256"
ZEROS3_PRODUCER_UPDATE=1 "$r/restore-producer.test" -test.run '^TestDF45ProducerIdentity$' -test.count=1
sha256sum zeros3.go >"$o/composed-source.sha256"
rm -f ma627_apply_linux_test.go;cp "$o/ma627_apply_linux_test.go" .
go test -c -o "$out/engine.test" >"$o/composed-compile.log" 2>&1
export MA627_SEED="${MA627_SEED:-$o/seed/smoke}"
match='^(TestMA627ApplyPaired|TestMA626IndexedResolverMatchesOriginal|TestDF45ProducerIdentity|TestDF51EncoderGolden|TestTierPolicy_.*|TestTierRebalance_.*|TestP1C_TierMoveCarriesInlineManifests|TestDirectPackLife_TierRebalanceBundlesAndLogicalHistoryUnchanged|TestLocality_RebalanceSplitKeepsSourceOrderPerTier)$'
"$out/engine.test" -test.v -test.run "$match" -test.count=1 >"$o/composed-qualification.log" 2>&1
python - "$o" <<'PY'
import pathlib,re,sys
o=pathlib.Path(sys.argv[1])
pat=r'MA627 shape=(\w+) sample=0 .*?(report=[a-f0-9]{64} fileSet=[a-f0-9]{64})'
a=dict(re.findall(pat,(o/'smoke-base.log').read_text()))
b=dict(re.findall(pat,(o/'composed-qualification.log').read_text()))
assert a==b and len(b)==2,(a,b)
PY
go test -race -v -run '^(TestMA627ApplyPaired|TestTierRebalance_(MixedPacksAreRewritten|CrashPointsConverge|WholeMoveCrashConverges|MultipartRootsStaySafe)|TestP1C_TierMoveCarriesInlineManifests)$' -count=1 >"$o/composed-race.log" 2>&1
go vet . >"$o/composed-vet.log" 2>&1
go build -o "$out/standalone" zeros3.go >"$o/composed-build.log" 2>&1
sha256sum standalone >"$o/composed-binary.sha256"
