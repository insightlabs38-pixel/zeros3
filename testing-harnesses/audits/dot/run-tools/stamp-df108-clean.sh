#!/bin/bash
# Source from a standalone clean native stage after its scratch source
# has been formatted, under the stage lock and inside the candidate src.
audit_df108_stamp() (
    set -euo pipefail
    local precursor="${1:?formatted precursor}" dst="${2:?stamped destination}"
    local root owner map updater
    root=$(cd ../..; pwd)
    owner="$root/ma3782/upstream/zeros3.go"
    map="$root/ma2510/tmp/srcmap.py"
    updater="$root/ma3782/tmp/producer-updater"
    test "$(git hash-object "$owner")" = e2c932bf3eee8a0f2dc6aff50bfde26d0fc24d47
    test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
    if [[ ! -x "$updater" ]];then
        mkdir -p "$(dirname "$updater")"
        (cd "$(dirname "$owner")"; go test -c -o "$updater")
    fi
    "$updater" -test.list '^TestDF45ProducerIdentity$' |grep -qx TestDF45ProducerIdentity
    . "$root/run-tools/run-stamp-guard.sh"
    export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" "$precursor");$GOMAXPROCS"
    run_stamp_guard "$precursor" "$dst" ../raw/stamp.log ../raw/engine.blob bash -ec       'python3 "$1" zeros3.go; exec env ZEROS3_PRODUCER_UPDATE=1 "$2" -test.v -test.run "^TestDF45ProducerIdentity$" -test.count=1 -test.timeout=220s' bash "$map" "$updater"
)
