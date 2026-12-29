#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
w=$(mktemp -d "$base/zs-native-stage-tmp/nar-listing-reuse.XXXXXX");trap 'rm -rf "$w"' EXIT
cat studies/3590/driver.go.txt >"$w/writer.go"
sed '/^func(s \*Store)VolumeOpenNAR/d' studies/3546/nar.go.txt >>"$w/writer.go"
cat studies/3589/listing-reuse.go.txt >>"$w/writer.go"
cp studies/3589/regression_test.go "$w/driver_test.go"
sed -e 's/var out bytes.Buffer/var scratch [4100]byte;var out bytes.Buffer/' -e 's/narListingString(context.Background(),nil,s)/narListingStringScratch(context.Background(),nil,s,make([]byte,4100))/g' -e 's/narListingString(context.Background(),b,s)/narListingStringScratch(context.Background(),b,s,scratch[:])/g' studies/3590/boundary_test.go >"$w/boundary_test.go"
go="$base/zs-dot.xdz0Ui/toolchain/go/bin/go"
(cd "$w";GOCACHE=/tmp/zs-resume/cache GOTOOLCHAIN=local GOPROXY=off "$go" test -v writer.go driver_test.go boundary_test.go) >studies/3594/out/panel.txt 2>&1
