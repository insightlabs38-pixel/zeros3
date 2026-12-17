#!/usr/bin/env bash
# This serial controller is distinct from the per-stage native locks.
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(git hash-object owner-df121122/upstream/zeros3.go)" = 3b2c46962e26fab7be202164469df936a8bc9c11
(( $# > 0 ))
exec 7>resume-df121122-queue.lock
if ! flock -n 7; then echo "DF121/122 native queue already active" >&2; exit 75; fi
failure=0
for stage in "$@"; do
    case "$stage" in
        ma4684|ma4690|ma4704) labels=native ;;
        ma4714) labels=profile-focus ;;
        ma4688|ma4694|ma4700) labels=stamp,owner-focus,owner-race,linux-amd64,linux-arm64 ;;
        ma4708|ma4724|ma4732|ma4750) labels=stamp,owner-focus,owner-race,authority-focus,linux-amd64,linux-arm64 ;;
        ma4760) labels=stamp,focus-binary,race-binary,owner-focus,owner-race,authority-focus,linux-amd64,linux-arm64 ;;
        ma4728) labels=owner-focus,race-binary,owner-race ;;
        ma4762) labels=owner-focus,race-binary,owner-race ;;
        ma4680|ma4682|ma4686|ma4692|ma4696|ma4698|ma4702|ma4706|ma4710|ma4712|ma4716|ma4718|ma4720|ma4722|ma4726|ma4730|ma4734|ma4736|ma4738|ma4740|ma4742|ma4744|ma4746|ma4748|ma4752|ma4754|ma4756|ma4758) labels=owner-focus,owner-race ;;
        *) printf 'Unexpected stage: %s\n' "$stage" >&2; exit 2 ;;
    esac
    test -f "$stage/run.sh" && test ! -L "$stage/run.sh"
    bash -n "$stage/run.sh"
    if ! grep -Fq '3b2c46962e26fab7be202164469df936a8bc9c11' "$stage/run.sh"; then
        echo "$stage: launch owner digest mismatch; do not start" >&2
        failure=1
        continue
    fi
    if python3 run-tools/inspect-checked-phases.py --owner owner-df121122 \
             --require-run-pin --require "$labels" "$stage" >/dev/null; then
        printf '%s: reused verified phases\n' "$stage" >&2
        continue
    fi
    if [[ -f "$stage/run.exit" ]] && grep -qx 0 "$stage/run.exit"; then
        echo "$stage: inconsistent marker; inspect rather than replay" >&2
        failure=1
        continue
    fi
    if ! bash "$stage/run.sh"; then
        echo "$stage: incomplete; retain successful phases and examine the failed attempt" >&2
        failure=1
    fi
done
exit "$failure"
