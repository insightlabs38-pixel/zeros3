#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma668/tmp
export TMPDIR="$r/ma668/tmp" MA657_CORPUS="$r/lr330/corpus" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma668/filesystem.txt
for arm in control source; do (cd ma668/$arm;go test -c -o ../$arm.test) >ma668/$arm.compile.log 2>&1;done
for cell in control:base source:scratch control:alias;do
 cfg=${cell%:*};label=${cell#*:}
 (cd ma668/$cfg;"../$cfg.test" -test.v -test.run '^(TestMA668GroupSigned|TestDF55DeepVerifySeedsDiskCache)$' -test.count=2)>"ma668/$label.log" 2>&1
done
