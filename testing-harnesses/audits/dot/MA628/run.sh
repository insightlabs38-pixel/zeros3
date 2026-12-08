#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma628";src="$r/ma621/native"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
export LR302_SEED="${LR302_SEED:-$r/ma627/seed/scale/loose}"
test -d "$LR302_SEED/packs"
(cd "$src";sha256sum -c "$r/ma621/native.source.sha256")
python "$r/lr302/instrument.py" "$src/zeros3.go" "$o/instrument.raw"
python "$o/probe.py" "$o/instrument.raw" "$o/base.raw"
for a in base native clean;do
 mkdir -p "$o/$a";test -s "$o/$a/zeros3.go" || cp -al "$src/." "$o/$a/"
 cd "$o/$a"
 case "$a" in
 base) cp "$o/base.raw" tmp.go.bak;;
 native) python "$o/prepare.py" "$o/base.raw" tmp.go.bak probe;;
 clean) python "$o/prepare.py" "$src/zeros3.go" tmp.go.bak;;
 esac
 mv tmp.go.bak zeros3.go;gofmt -w zeros3.go
 if test "$a" = clean;then sha256sum -c "$o/pinned-pregen.sha256";fi
 ZEROS3_PRODUCER_UPDATE=1 "$r/restore-producer.test" -test.run '^TestDF45ProducerIdentity$' -test.count=1
 sha256sum zeros3.go >"$o/$a.source.sha256"
 if test "$a" != clean;then
  rm -f ma628_reload_linux_test.go;cp "$o/ma628_reload_linux_test.go" .
  go test -c -o "$o/$a.test" >"$o/$a.compile.log" 2>&1
 fi
done
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 mkdir -p "$o/pin-${cpus[i]}"
 order=(base native alias);if test "$i" = 1;then order=(alias native base);fi
 for a in "${order[@]}";do
  # An alias is a separate process of the unchanged baseline binary.
  v=$a;test "$v" != alias || v=base
  cd "$o/$v"
  expect=0;if test "$v" = native;then expect=1;fi
  GOMAXPROCS=1 MA628_EXPECT_SKIP=$expect MA627_REVERSE=$i taskset -c "${cpus[i]}" "$o/$v.test" -test.v -test.run '^TestMA628ActualApply$' >"$o/pin-${cpus[i]}/$a.log" 2>&1
 done
done
for a in base native;do
 cd "$o/$a"
 ZEROS3_LOCATOR_RESIDENT=128 MA628_SPILL=1 GOMAXPROCS=1 taskset -c "${cpus[0]}" "$o/$a.test" -test.v -test.run '^TestMA628ActualApply$' >"$o/spill-$a.log" 2>&1
done
cd "$o/clean"
rm -f ma628_crash_linux_test.go;cp "$o/ma628_crash_linux_test.go" .
go test -v -run '^(TestMA628SecondGroupCutpoint|TestDF45ProducerIdentity|TestDF51EncoderGolden|TestTierRebalance_.*|TestP1C_TierMoveCarriesInlineManifests|TestLocality_RebalanceSplitKeepsSourceOrderPerTier)$' -count=1 >"$o/clean-qualification.log" 2>&1
