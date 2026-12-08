#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma628";src="$r/ma627/composed";out="$o/composed"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd "$src";sha256sum -c "$r/ma627/composed-source.sha256")
mkdir -p "$out";test -s "$out/zeros3.go" || cp -al "$src/." "$out/"
cd "$out";python "$o/compose_prepare.py" "$src/zeros3.go" tmp.go.bak;mv tmp.go.bak zeros3.go
gofmt -w zeros3.go;sha256sum -c "$o/composed-pregen.sha256"
ZEROS3_PRODUCER_UPDATE=1 "$r/restore-producer.test" -test.run '^TestDF45ProducerIdentity$' -test.count=1
sha256sum zeros3.go >"$o/composed-source.sha256"
rm -f ma628_crash_linux_test.go;cp "$o/ma628_crash_linux_test.go" .
go test -c -o "$o/combined.test" >"$o/composed-compile.log" 2>&1
export MA627_SEED="${MA627_SEED:-$r/ma627/seed/smoke}" LR302_SEED="${LR302_SEED:-$r/ma627/seed/scale/loose}"
match='^(TestMA628SecondGroupCutpoint|TestMA627ApplyPaired|TestMA626IndexedResolverMatchesOriginal|TestDF45ProducerIdentity|TestDF51EncoderGolden|TestTierPolicy_.*|TestTierRebalance_.*|TestP1C_TierMoveCarriesInlineManifests|TestDirectPackLife_TierRebalanceBundlesAndLogicalHistoryUnchanged|TestLocality_RebalanceSplitKeepsSourceOrderPerTier)$'
"$o/combined.test" -test.v -test.run "$match" -test.count=1 >"$o/composed-qualification.log" 2>&1
python - "$r/ma627/smoke-base.log" "$o/composed-qualification.log" <<'PY'
import pathlib,re,sys
p=r'MA627 shape=(\w+) sample=0 .*?(report=[a-f0-9]{64} fileSet=[a-f0-9]{64})'
a,b=[dict(re.findall(p,pathlib.Path(x).read_text())) for x in sys.argv[1:]]
assert a==b and len(b)==2,(a,b)
PY
go test -race -v -run '^(TestMA628SecondGroupCutpoint|TestMA627ApplyPaired|TestTierRebalance_(MixedPacksAreRewritten|CrashPointsConverge|WholeMoveCrashConverges|MultipartRootsStaySafe)|TestP1C_TierMoveCarriesInlineManifests)$' -count=1 >"$o/composed-race.log" 2>&1
go vet . >"$o/composed-vet.log" 2>&1
go build -o "$out/standalone" zeros3.go >"$o/composed-build.log" 2>&1
sha256sum standalone >"$o/composed-binary.sha256"
