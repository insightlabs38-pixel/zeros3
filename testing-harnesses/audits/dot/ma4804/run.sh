#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD"
exec 8>resume-df103-current.lock;flock -w 7200 8
exec 9>native-stage-0329.lock;flock -w 7200 9
pin="$root/owner-df123124/upstream"
test "$(git hash-object "$pin/zeros3.go")" = 9ad1f5781e42094dc7573beacee8df0a469fac7a
python3 run-tools/inspect-checked-phases.py --owner owner-df123124 --require-run-pin --require owner-focus,owner-race ma4764 >/dev/null
python3 run-tools/inspect-checked-phases.py --owner owner-df123124 --require-run-pin --require stock-binary,candidate-binary,live-cli ma4798 >/dev/null
out="$root/ma4804";mkdir -p "$out/raw" "$out/stores"
findmnt -no FSTYPE -T "$out/stores" >"$out/raw/storage-fstype.txt"
grep -qx ext4 "$out/raw/storage-fstype.txt"
tmp="$(mktemp -d /tmp/zs-ma4804-verified.XXXXXX)"
trap 'rm -rf -- "$tmp"' EXIT
out_prepare() {
    local archive="$1" receipt="$2" dest="$3" expected
    expected="$(<"$receipt")"
    [[ "$expected" =~ ^[0-9a-f]{64}$ ]]
    gzip -dc -- "$archive" >"$dest"
    test "$(sha256sum "$dest"|cut -d' ' -f1)" = "$expected"
    chmod 0755 "$dest"
}
out_prepare ma4798/tmp/candidate.gz ma4798/raw/candidate-binary.log.candidate-binary-artifact.sha256 "$tmp/candidate"
. ./run-tools/run_phase.sh
export TMPDIR="$out/stores" ZEROS3_TEST_BIN="$tmp/candidate"
export GOMAXPROCS=2
tests='^TestServe_(SIGINT_IdleGracefulShutdown|SIGTERM_IdleGracefulShutdown|SIGTERM_SecondSignalForcesImmediateExit|SIGTERM_ActivePUT_CompletesWithinGrace|SIGTERM_ActiveGET_CompletesWithinGrace|TLS_MissingCertOrKeyFails|TLS_BadCertKeyFails|TLS_HTTPS_SigV4_PresignAndGracefulShutdown|TLS_Replicate)_RealProcess$'
for lane in focus race;do
    cd "$root"
    out_prepare "ma4764/tmp/$lane.test.gz" "ma4764/raw/$lane-binary.log.$lane-binary-artifact.sha256" "$tmp/harness"
    cd "$tmp"
    export AUDIT_INPUT_KEY="$(python3 "$root/run-tools/hash-phase-inputs.py"        --file candidate=./candidate --file fixtures=./harness        --file "owner=$root/owner-df123124/manifest.json" --value "lane=$lane"        --value "storage=$(cat "$out/raw/storage-fstype.txt")" --value "gomaxprocs=$GOMAXPROCS")"
    run_phase "owner-$lane" "$out/raw/owner-$lane.log" ./harness -test.count=1 -test.v -test.run "$tests"
    rm -f -- "$tmp/harness"
done
printf '0\n' >"$out/run.exit"
