#!/usr/bin/env bash
# This serial controller is distinct from the per-stage native locks.
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(git hash-object owner-df123124/upstream/zeros3.go)" = 9ad1f5781e42094dc7573beacee8df0a469fac7a
wait_seconds=0
if [[ "${1:-}" == --wait ]]; then
    [[ "${2:-}" =~ ^[0-9]{1,4}$ ]] || { echo "invalid queue wait" >&2; exit 2; }
    wait_seconds="$2"
    shift 2
fi
(( $# > 0 ))
exec 7>resume-df123124-queue.lock
if ! flock -w "$wait_seconds" 7; then
    echo "DF123/124 native queue already active" >&2
    exit 75
fi
failure=0
for stage in "$@"; do
    case "$stage" in
        ma4764) labels=focus-binary,race-binary,owner-focus,owner-race,authority-focus ;;
        ma4766) labels=owner-focus,owner-race ;;
        ma4768) labels=focus-binary,race-binary,owner-focus,owner-race ;;
        ma4770) labels=owner-focus,owner-race ;;
        ma4772) labels=stamp,focus-binary,race-binary,owner-focus,owner-race,authority-focus,linux-amd64,linux-arm64 ;;
        ma4774) labels=focus-binary,race-binary,owner-focus,owner-race ;;
        ma4776) labels=focus-binary,race-binary,owner-focus,owner-race,delete-focus,delete-race ;;
        ma4778) labels=stamp,focus-binary,race-binary,owner-focus,owner-race,authority-focus,linux-amd64,linux-arm64 ;;
        ma4780) labels=focus-binary,race-binary,owner-focus,owner-race ;;
        ma4782) labels=focus-binary,race-binary,owner-focus,owner-race ;;
        ma4784) labels=owner-focus,owner-race ;;
        ma4786|ma4794|ma4800|ma4810|ma4818|ma4822|ma4828|ma4846|ma4848|ma4858|ma4866|ma4868|ma4874|ma4886|ma4894|ma4900|ma4910|ma4934|ma4962|ma4976|ma4982|ma4996|ma5000|ma5002|ma5016|ma5032|ma5038|ma5044) labels=stamp,focus-binary,race-binary,owner-focus,owner-race,authority-focus,linux-amd64,linux-arm64 ;;
        ma4788|ma4790|ma4792|ma4802|ma4804|ma4812|ma4814|ma4820|ma4826|ma4830) labels=owner-focus,owner-race ;;
        ma4806|ma4808|ma4816|ma4824|ma4832|ma4834|ma4836|ma4838|ma4840|ma4842|ma4844|ma4850|ma4852|ma4854|ma4856|ma4860|ma4862|ma4864|ma4870|ma4872|ma4876|ma4878|ma4882|ma4884|ma4888|ma4890|ma4892|ma4898|ma4902|ma4904|ma4908|ma4912|ma4914|ma4916|ma4918|ma4920|ma4924|ma4926|ma4928|ma4930|ma4936|ma4938|ma4942|ma4944|ma4948|ma4950|ma4952|ma4954|ma4958|ma4960|ma4964|ma4966|ma4970|ma4972|ma4974|ma4978|ma4980|ma4986|ma4988|ma4990|ma4992|ma4994|ma5004|ma5008|ma5010|ma5018|ma5028|ma5034|ma5040) labels=focus-binary,race-binary,owner-focus,owner-race ;;
        ma4956) labels=stamp,focus-binary,race-binary,owner-focus,owner-race,authority-focus,linux-amd64,linux-arm64
                if grep -qx legacy ma4956/raw/normal-lane.txt 2>/dev/null; then labels=focus-legacy,$labels; fi ;;
        ma4880|ma4896) labels=historic-binary,stamp,focus-binary,race-binary,owner-focus,owner-race,retire-signed,stock-retire-binary,authority-differential,linux-amd64,linux-arm64 ;;
        ma4798) labels=stock-binary,candidate-binary,live-cli ;;
        ma5006|ma5020|ma5022|ma5030) labels=live-cli ;;
        ma5014) labels=stamp,linux-amd64,live-cli ;;
        ma5024|ma5026|ma5036|ma5042|ma5046) labels=focus,race,bench ;;
        *) printf 'Unexpected stage: %s\n' "$stage" >&2; exit 2 ;;
    esac
    test -f "$stage/run.sh" && test ! -L "$stage/run.sh"
    bash -n "$stage/run.sh"
    if ! grep -Fq '9ad1f5781e42094dc7573beacee8df0a469fac7a' "$stage/run.sh"; then
        echo "$stage: launch owner digest mismatch; do not start" >&2
        failure=1
        continue
    fi
    if python3 run-tools/inspect-checked-phases.py --owner owner-df123124 \
             --require-run-pin --require "$labels" "$stage" >/dev/null; then
        printf '%s: reused verified phases\n' "$stage" >&2
        continue
    fi
    if [[ -f "$stage/run.exit" ]] && grep -qx 0 "$stage/run.exit"; then
        echo "$stage: inconsistent marker; inspect rather than replay" >&2
        failure=1
        continue
    fi
    # Never ask a stage to mkdir receipts on a full ext4 filesystem.
    # Use the same serial native locks and reclaim only replayable cache
    # or separately verified closed artifacts, before taking a stage copy.
    if (( $(df -m . | awk 'NR==2{print $4}') < 72 )); then
        if ! (
            exec 8>resume-df103-current.lock; flock -w 240 8 || exit 75
            exec 9>native-stage-0329.lock; flock -w 240 9 || exit 75
            python3 run-tools/cache-reclaim.py "$(dirname "$PWD")/cache" --min-free 640000000 --age-hours 0 || exit
            . ./run-tools/native-build-room.sh
            native_build_room 520
            (( $(df -m . | awk 'NR==2 {print $4}') >= 72 ))
        ); then
            echo "$stage: receipt filesystem still constrained; no test result" >&2
            failure=1
            continue
        fi
    fi
    # Snapshot the launcher on scratch. Its relative root stays
    # the same, and later edits cannot alter the active Bash input inode.
    # A prior stage can leave zero ext4 blocks until cache reclaim. This
    # snapshot is infrastructure only and can use checked scratch.
    snapshot="$(mktemp /tmp/zeros3-df123124-stage.XXXXXX.sh)"
    if ! cp -- "$stage/run.sh" "$snapshot" || ! bash -n "$snapshot"; then
        rm -f -- "$snapshot"
        failure=1
        continue
    fi
    if ! grep -Fq '9ad1f5781e42094dc7573beacee8df0a469fac7a' "$snapshot"; then
        rm -f -- "$snapshot"
        echo "$stage: snapshotted launcher lost the verified owner" >&2
        failure=1
        continue
    fi
    # Keep the original stage's $0 so its relative root is unchanged.
    if ! bash -c 'snapshot="$1"; shift; source "$snapshot"' "$stage/run.sh" "$snapshot"; then
        echo "$stage: incomplete; retain successful phases and examine the failed attempt" >&2
        failure=1
    fi
    rm -f -- "$snapshot"
done
exit "$failure"
