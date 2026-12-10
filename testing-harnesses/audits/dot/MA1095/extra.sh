#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
test "$(cat ma1095/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1095/tmp"
base=zeros3-ed7845dbe22cbea82ff60203d6208f77333a4e24/testdata/p7
tar --strip-components=3 -xzf df63.tar.gz -C ma1095/src/testdata/p7 "$base/rocksdb_lz4_small.sst" "$base/rocksdb_lz4hc_small.sst"
sha256sum ma1095/src/testdata/p7/* >ma1095/raw/extra-pins.txt
. ./resume-native-test/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$GOMAXPROCS;$GOGC;$GOMEMLIMIT;$GOFLAGS;$(sha256sum ma1095/src/*.go ma1095/raw/extra-pins.txt)"
cd ma1095/src
run_phase contracts ../raw/extra.log go test -short -v -run '^TestAuthority(HardCodecsAdmissionAndExactness|TierGateOnHardCodecs)$' -count=1 -timeout=170s
