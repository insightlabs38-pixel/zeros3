#!/bin/bash
# Start only a classifier-approved absent native phase; callers supply the
# exact pinned workspace and can keep queue-inputs.json in the checkout.
set -euo pipefail
workspace="${1:?workspace directory}"
stage="${2:?audit stage}"
if [[ ! "$stage" =~ ^(ma|lr)[0-9]{1,5}$ || $# != 2 ]];then
    printf 'Invalid audit stage.\n' >&2
    exit 2
fi
cd "$workspace"
args=()
if [[ -n "${AUDIT_QUEUE_PINS:-}" ]];then args=(--pins "$AUDIT_QUEUE_PINS");fi
statuses="$(python3 recovery-pack-audit/resume-maintenance.py "$PWD" --json "${args[@]}")"
status="$(python3 -c 'import json,sys; rows=json.load(sys.stdin); print(next((r["status"] for r in rows if r["stage"]==sys.argv[1]),"untracked"))' "$stage" <<<"$statuses")"
case "$status" in
    durable_reuse|native_complete_unpublished)
        printf '%s: %s; nothing to repeat.\n' "$stage" "$status"
        ;;
    eligible_missing_phases)
        if [[ "$stage" == ma3148 ]];then
            script="$stage/resume.sh"
        else
            script="$stage/run.sh"
        fi
        if [[ ! -f "$script" || -L "$script" ]];then
            printf '%s: no audited shell runner; follow the listed phase recipe.\n' "$stage" >&2
            exit 75
        fi
        pinfile="${AUDIT_QUEUE_PINS:-recovery-pack-audit/queue-inputs.json}"
        expected="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["inputs"].get(sys.argv[2],{}).get("blob",""))' "$pinfile" "$script")"
        if [[ ! "$expected" =~ ^[0-9a-f]{40}$ || "$(git hash-object "$script")" != "$expected" ]];then
            printf '%s: runner does not match its audit manifest; no tests started.\n' "$stage" >&2
            exit 75
        fi
        # Stage runners take their existing lock and compare exact input
        # fingerprints. This wrapper does not create a native success file.
        exec bash "$script"
        ;;
    *)
        printf '%s: %s; no tests started.\n' "$stage" "$status" >&2
        exit 75
        ;;
esac
