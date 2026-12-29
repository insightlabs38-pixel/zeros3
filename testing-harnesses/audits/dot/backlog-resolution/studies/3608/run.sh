#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
w=$(mktemp -d "$base/zs-native-stage-tmp/nar-final-parser.XXXXXX");trap 'rm -rf "$w"' EXIT
printf '%s\n' 'package main' 'import("bytes";"cmp";"encoding/binary";"fmt";"io";"math";"os";"strings")' 'type VolumeReader struct{}' 'func(*VolumeReader)Close()error{return nil}' >"$w/reader.go"
python studies/3604/variant.py | sed -e 's/NARViewScratch3603/NARView/g' -e 's/NARNodeScratch3603/NARNode/g' -e 's/NARFileScratch3603/NARFile/g' -e 's/narSpanScratch3603/narSpan/g' -e 's/narIndexNodeScratch3603/narIndexNode/g' -e 's/narFrameScratch3603/narFrame/g' -e 's/OpenNARScratch3603/OpenNAR/g' -e 's/narBadScratch3603/narBad/g' -e 's/narParserScratch3603/narMetadataParser/g' >>"$w/reader.go"
cp studies/3605/stock_oracle_test.go "$w/"
sed '/^func TestBacklogNativeNARParserErrors3605(/,$d' studies/3605/regression_test.go | sed '/"bytes"/d' >"$w/regression_test.go"
go="$base/zs-dot.xdz0Ui/toolchain/go/bin/go"
(cd "$w";GOCACHE=/tmp/zs-resume/cache GOTOOLCHAIN=local GOPROXY=off "$go" test -v reader.go stock_oracle_test.go regression_test.go) >studies/3608/out/panel.txt 2>&1
