#!/usr/bin/env bash
# Source from a serialized native experiment. The caller binds the pinned
# source, fixtures/toolchain, concurrency and other relevant environment.
# Set AUDIT_CANONICAL_BUILD_TMP=1 only when a unique /tmp/zeros3-build.*
# Go build scratch is disposable and inputs do not depend on its name.
checkpoint_phase() {
    local name="${1:?phase name}" log="${2:?phase log}" marker fingerprint previous tmp rc
    shift 2
    local -a fingerprint_args=("$@")
    if [[ ! "$name" =~ ^[A-Za-z0-9._-]+$ || -z "${AUDIT_INPUT_KEY:-}" || $# == 0 ]]; then
        printf 'checkpoint: invalid phase, command or input fingerprint\n' >&2
        return 2
    fi
    if [[ "${AUDIT_CANONICAL_BUILD_TMP:-0}" == 1 ]]; then
        # Only normalize the assignment following an initial env wrapper.
        # Do not normalize arbitrary argv positions or TMPDIR (fixture FS).
        if [[ "${fingerprint_args[0]}" == env ]]; then
            local i
            for ((i=1;i<${#fingerprint_args[@]};i++)); do
                local x="${fingerprint_args[i]}"
                [[ "$x" =~ ^[A-Za-z_][A-Za-z_0-9]*= ]] || break
                if [[ "$x" =~ ^GOTMPDIR=/tmp/zeros3-build\.[A-Za-z0-9]+$ ]]; then
                    fingerprint_args[i]='GOTMPDIR=/tmp/zeros3-build.[scratch]'
                fi
            done
        fi
    fi
    marker="$log.$name.sha256"
    fingerprint=$(printf '%s\0' "$AUDIT_INPUT_KEY" "$name" "${fingerprint_args[@]}" | sha256sum) || return
    fingerprint="${fingerprint%% *}"
    if [[ -f "$marker" && -f "$log" ]]; then
        previous=$(sha256sum -- "$log") || return
        if [[ $(<"$marker") == "$fingerprint ${previous%% *}" ]]; then
            printf 'checkpoints: reused %s [%s]\n' "$name" "${fingerprint:0:12}" >&2
            return 0
        fi
    fi
    tmp=$(mktemp -- "$log.$name.attempt.XXXXXX") || return
    if "$@" >"$tmp" 2>&1; then
        mv -- "$tmp" "$log" || return
        previous=$(sha256sum -- "$log") || return
        tmp=$(mktemp -- "$marker.XXXXXX") || return
        printf '%s %s\n' "$fingerprint" "${previous%% *}" >"$tmp" || return
        mv -- "$tmp" "$marker" || return
    else
        rc=$?
        printf 'checkpoint: %s exited %d; partial log: %s\n' "$name" "$rc" "$tmp" >&2
        return "$rc"
    fi
}
