#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma630";src="$r/ma628/composed";out="$o/composed";gold="$r/ma616/gold"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd "$src";sha256sum -c "$r/ma628/composed-source.sha256")
mkdir -p "$out";test -s "$out/zeros3.go" || cp -al "$src/." "$out/"
cd "$out";python "$o/compose_prepare.py" "$src/zeros3.go" tmp.go.bak;mv tmp.go.bak zeros3.go
gofmt -w zeros3.go;sha256sum -c "$o/composed-pregen.sha256"
ZEROS3_PRODUCER_UPDATE=1 "$r/restore-producer.test" -test.run '^TestDF45ProducerIdentity$' -test.count=1
sha256sum zeros3.go >"$o/composed-source.sha256"
rm -f ma630_policy_fixture_linux_test.go ma630_stem_exact_linux_test.go
cp "$o/ma630_policy_fixture_linux_test.go" "$o/ma630_stem_exact_linux_test.go" .
go test -c -o "$o/composed.test" >"$o/composed-compile.log" 2>&1
export MA630_SEED="${MA630_SEED:-$o/seed}" MA627_SEED="${MA627_SEED:-$r/ma627/seed/smoke}" LR302_SEED="${LR302_SEED:-$r/ma627/seed/scale/loose}" MA620_GOLD="$gold"
match='^(TestMA630(NativeLongPolicyCompare|StemResolverExact)|TestMA628SecondGroupCutpoint|TestMA627ApplyPaired|TestMA626IndexedResolverMatchesOriginal|TestDF45ProducerIdentity|TestDF51EncoderGolden|TestTierPolicy_.*|TestTierRebalance_.*|TestP1C_TierMoveCarriesInlineManifests|TestDirectPackLife_TierRebalanceBundlesAndLogicalHistoryUnchanged|TestLocality_RebalanceSplitKeepsSourceOrderPerTier)$'
"$o/composed.test" -test.v -test.run "$match" -test.count=1 >"$o/composed-qualification.log" 2>&1
python - "$o" "$r/ma627/smoke-base.log" <<'PY'
import pathlib,re,sys
o=pathlib.Path(sys.argv[1]);base=pathlib.Path(sys.argv[2]);data=(o/'composed-qualification.log').read_text()
p=r'MA627 shape=(\w+) sample=0 .*?(report=[a-f0-9]{64} fileSet=[a-f0-9]{64})'
a,b=[dict(re.findall(p,s)) for s in (base.read_text(),data)]
assert a==b and len(b)==2,(a,b)
pat=r'MA630 shape=(\S+) sample=\d+ .*?report=([a-f0-9]{64})'
a,b=[set(re.findall(pat,s)) for s in ((o/'pin-0/base.log').read_text(),data)]
assert a==b and len(b)==3,(a,b)
PY
go test -race -v -run '^(TestMA630StemResolverExact|TestMA626IndexedResolverMatchesOriginal|TestTierPolicy_(RuleResolution|HottestReferenceWins)|TestMA627ApplyPaired)$' -count=1 >"$o/composed-race.log" 2>&1
go vet . >"$o/composed-vet.log" 2>&1
go build -o "$out/standalone" zeros3.go >"$o/composed-build.log" 2>&1
sha256sum standalone >"$o/composed-binary.sha256"
