#!/bin/bash
# Stable input identities across rebuilt temp directories, for new stages.
# Do not replace the legacy helper on stages with already sealed stamps.
audit_df108_stamp() (
    set -euo pipefail
    local precursor="${1:?formatted precursor}" dst="${2:?stamped destination}"
    local owner map updater stable
    owner="../../ma3782/upstream/zeros3.go"
    map="../../ma2510/tmp/srcmap.py"
    updater="../../ma3782/tmp/producer-updater"
    stable="../tmp/producer-precursor.go"
    test "$(git hash-object "$owner")" = e2c932bf3eee8a0f2dc6aff50bfde26d0fc24d47
    test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
    if [[ ! -x "$updater" ]];then
        mkdir -p "$(dirname "$updater")"
        (cd "$(dirname "$owner")"; go test -c -o "$updater")
    fi
    "$updater" -test.list '^TestDF45ProducerIdentity$' |grep -qx TestDF45ProducerIdentity
    . ../../run-tools/stamp-precursor-stable.sh
    . ../../run-tools/run-stamp-guard.sh
    mkdir -p ../tmp
    audit_stable_precursor "$precursor" "$stable"
    export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" "$stable" | awk '{print $1}');$GOMAXPROCS"
    run_stamp_guard "$stable" "$dst" ../raw/stamp.log ../raw/engine.blob bash -ec       'python3 "$1" zeros3.go; exec env ZEROS3_PRODUCER_UPDATE=1 "$2" -test.v -test.run "^TestDF45ProducerIdentity$" -test.count=1 -test.timeout=220s' bash "$map" "$updater"
)
