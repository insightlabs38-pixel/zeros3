#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma632";src="$r/ma630/composed";out="$o/composed"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd "$src";sha256sum -c "$r/ma630/composed-source.sha256")
if test "${MA632_QA_RESUME:-0}" = 1; then
 cd "$out"
 sha256sum -c "$o/composed-source.sha256"
 test "$(tail -n 1 "$o/composed-qualification.log")" = PASS
else
mkdir -p "$out";test -s "$out/zeros3.go" || cp -al "$src/." "$out/"
cd "$out";python "$o/compose_prepare.py" "$src/zeros3.go" tmp.go.bak;mv tmp.go.bak zeros3.go
gofmt -w zeros3.go;sha256sum -c "$o/composed-pregen.sha256"
ZEROS3_PRODUCER_UPDATE=1 "$r/restore-producer.test" -test.run '^TestDF45ProducerIdentity$' -test.count=1
sha256sum zeros3.go >"$o/composed-source.sha256"
rm -f ma632_scope_linux_test.go ma631_healthy_apply_linux_test.go
cp "$o/ma632_scope_linux_test.go" "$r/ma631/ma631_healthy_apply_linux_test.go" .
go test -c -o "$o/composed.test" >"$o/composed-compile.log" 2>&1
fi
export MA627_SEED="${MA627_SEED:-$r/ma627/seed/smoke}" LR302_SEED="${LR302_SEED:-$r/ma627/seed/scale/loose}"  MA630_SEED="${MA630_SEED:-$r/ma630/seed}" MA631_SEED="${MA631_SEED:-$r/ma631/seed}"
match='^(TestMA632.*|TestMA631(FailedApplyRefusal|NativeThinApply)|TestMA630(NativeLongPolicyCompare|StemResolverExact)|TestMA628SecondGroupCutpoint|TestMA627ApplyPaired|TestMA626IndexedResolverMatchesOriginal|TestDF45ProducerIdentity|TestDF51EncoderGolden|TestTierPolicy_.*|TestTierRebalance_.*|TestP1C_TierMoveCarriesInlineManifests|TestLocality_RebalanceSplitKeepsSourceOrderPerTier)$'
if test "${MA632_QA_RESUME:-0}" != 1; then
 "$o/composed.test" -test.v -test.run "$match" -test.count=1 >"$o/composed-qualification.log" 2>&1
fi
python - "$o" "$r/ma630" <<'PY'
import pathlib,re,sys
o,prev=map(pathlib.Path,sys.argv[1:])
q=(o/'composed-qualification.log').read_text()
patterns={
 r'MA627 shape=(\w+) sample=0 .*?(report=[a-f0-9]{64} fileSet=[a-f0-9]{64})':(o/'apply/base.exact.log',2),
 r'MA631 shape=(\S+) sample=0 .*?(report=[a-f0-9]{64} fileSet=[a-f0-9]{64})':(o/'apply/pin-0/base.log',3),
 r'MA631 refusal=([a-f0-9]{64})':(o/'apply/base.exact.log',1),
 r'MA630 shape=(\S+) sample=0 .*?report=([a-f0-9]{64})':(prev/'pin-0/base.log',3),
}
for pat,(path,n) in patterns.items():
 a,b=set(re.findall(pat,path.read_text())),set(re.findall(pat,q))
 assert a==b and len(b)==n,(path,a,b)
PY
go test -race -v -run '^(TestMA632.*|TestMA630StemResolverExact|TestMA628SecondGroupCutpoint|TestMA627ApplyPaired|TestTierPolicy_HottestReferenceWins)$' -count=1 >"$o/composed-race.log" 2>&1
go vet . >"$o/composed-vet.log" 2>&1
go build -o "$out/standalone" zeros3.go >"$o/composed-build.log" 2>&1
sha256sum standalone >"$o/composed-binary.sha256"
