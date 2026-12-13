#!/usr/bin/env bash
# Source from an audit run holding its existing serial execution lock.
# AUDIT_INPUT_KEY must bind the exact current source, fixtures, toolchain, and
# relevant environment; use a different label when a phase command changes.
run_phase() {
    local name="${1:?phase name}" log="${2:?phase log}" marker fingerprint previous tmp rc
    shift 2
    if [[ ! "$name" =~ ^[A-Za-z0-9._-]+$ ]] || [[ -z "${AUDIT_INPUT_KEY:-}" || "$#" -eq 0 ]]; then
        printf 'phase: invalid name, command, or input fingerprint\n' >&2
        return 2
    fi
    marker="$log.$name.sha256"
    fingerprint=$(printf '%s\0' "$AUDIT_INPUT_KEY" "$name" "$@" | sha256sum) || return
    fingerprint="${fingerprint%% *}"
    if [[ -f "$marker" && -f "$log" ]]; then
        previous=$(sha256sum -- "$log") || return
        if [[ $(<"$marker") == "$fingerprint ${previous%% *}" ]]; then
            printf 'reuse %s [%s]\n' "$name" "${fingerprint:0:12}" >&2
            return 0
        fi
    fi
    # Each failed/interrupted attempt remains inspectable; only exit 0 is promoted.
    tmp=$(mktemp -- "$log.$name.attempt.XXXXXX") || return
    if "$@" >"$tmp" 2>&1; then
        mv -- "$tmp" "$log" || return
        previous=$(sha256sum -- "$log") || return
        tmp=$(mktemp -- "$marker.XXXXXX") || return
        printf '%s %s\n' "$fingerprint" "${previous%% *}" >"$tmp" || return
        mv -- "$tmp" "$marker" || return
    else
        rc=$?
        printf 'phase %s exited %d; partial log: %s\n' "$name" "$rc" "$tmp" >&2
        return "$rc"
    fi
}
