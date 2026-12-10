#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
cat <<'HASHES' | sha256sum -c >lr-zip-table-lowcut/raw/pinned-inputs.txt
891f229358f2adb18f39d9aed73d4a6de75fd14dc1c9bcbddfe8b2796f9afab3  ma849/archives/curl-8_10_1.tar.gz
fce60dc771129b50010a91efc575657550a83ce6b81eb4a77c4ebd0af44582c3  ma849/archives/curl-8_15_0.tar.gz
56efa60f3b46f3aac3698ae359bf57fd4cd57df5972650c1d304584f34f36310  ma849/archives/curl-8_17_0.tar.gz
46304eb554bbd8a3a7d050ffe052f9468fb307b015c289994da979cfc7b3b05b  ma849/archives/jq-1.6.tar.gz
8c2d637406dd82f2e6c8a1243b40d73a45a77dc3f801dd3ca834f476b3108591  ma849/archives/jq-1.7.tar.gz
acad3794305465136f9c21cd69f4796c3e9505a4953c39986d04f0459a4aa039  ma849/archives/jq-1.8.1.tar.gz
44f02d3567506623bf8d2032ddbc32671e4e4f830f1a4f5ad26a2cc92b1e2017  ma849/archives/release-1.26.3.tar.gz
0eada60cd74e19eda887d822c8f6f2e22b18e4babbe0b2856b9210bb7067e1b4  ma849/archives/release-1.28.0.tar.gz
b9caf1f5f603cef278ecec41e5f83bc577985ac3638ed1cd5dd9acfd88b4882a  ma849/archives/release-1.29.4.tar.gz
HASHES
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/lr-zip-table-lowcut/tmp"
cp ma879/pristine/{go.mod,zeros3.go,*_test.go} lr-zip-table-lowcut/src/
cp lr-zip-order/src/lrziporder_test.go lr-zip-table-lowcut/src/
for f in curl nginx jq;do
 if [ -f "lr-zip-table-lowcut/$f.exit" ] && [ "$(cat "lr-zip-table-lowcut/$f.exit")" = 0 ]; then continue; fi
 r=0
 (cd lr-zip-table-lowcut/src;go test -short -run "^TestLRZipTable$/$f$" -count=1 -v -timeout=210s)>"lr-zip-table-lowcut/raw/$f.log" 2>&1||r=$?
 printf '%s\n' "$r" >"lr-zip-table-lowcut/$f.exit.tmp"
 mv "lr-zip-table-lowcut/$f.exit.tmp" "lr-zip-table-lowcut/$f.exit"
done
