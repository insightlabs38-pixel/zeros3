#!/usr/bin/env bash
# Source from an audit run holding its existing serial execution lock.
audit_missing_runtime_tests() {
    local name="$1" log="$2"
    [[ "$name" == focus || "$name" == race ]] &&
        grep -qFx 'testing: warning: no tests to run' "$log"
}

# AUDIT_INPUT_KEY must bind the exact current source, fixtures, toolchain, and
# relevant environment; use a different label when a phase command changes.
run_phase() {
    local name="${1:?phase name}" log="${2:?phase log}" marker fingerprint previous tmp rc pending pf ph leaf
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
        if [[ $(<"$marker") == "$fingerprint ${previous%% *}" ]] && ! audit_missing_runtime_tests "$name" "$log"; then
            printf 'reuse %s [%s]\n' "$name" "${fingerprint:0:12}" >&2
            return 0
        fi
    fi
    pending="$marker.pending"
    if [[ ( "$name" == focus || "$name" == race ) && -f "$pending" && ! -L "$pending" ]] && IFS=$'	' read -r pf ph leaf <"$pending"; then
        local prefix="${log##*/}.$name.attempt." recovered candidate digest
        candidate="${log%/*}/$leaf"
        if [[ "$log" != */* ]]; then candidate="$leaf"; fi
        if [[ "$pf" == "$fingerprint" && "$ph" =~ ^[0-9a-f]{64}$
           && "$leaf" == "$prefix"* && "${leaf#"$prefix"}" =~ ^[A-Za-z0-9]{6}$ ]];then
            for recovered in "$log" "$candidate";do
                if [[ ! -f "$recovered" || -L "$recovered" ]];then continue;fi
                digest=$(sha256sum -- "$recovered") || return
                if [[ "${digest%% *}" != "$ph" ]] || audit_missing_runtime_tests "$name" "$recovered";then continue;fi
                if [[ "$recovered" != "$log" ]];then mv -- "$recovered" "$log" || return;fi
                tmp=$(mktemp -- "$marker.XXXXXX") || return
                printf '%s %s\n' "$fingerprint" "$ph" >"$tmp" || return
                mv -- "$tmp" "$marker" || return
                rm -f -- "$pending"
                printf 'recover %s [%s]\n' "$name" "${fingerprint:0:12}" >&2
                return 0
            done
        fi
    fi
    # Each failed/interrupted attempt remains inspectable; only exit 0 is promoted.
    tmp=$(mktemp -- "$log.$name.attempt.XXXXXX") || return
    if "$@" >"$tmp" 2>&1; then
        if audit_missing_runtime_tests "$name" "$tmp"; then
            printf 'phase %s selected no tests; not a successful receipt: %s\n' "$name" "$tmp" >&2
            return 3
        fi
        if [[ "$name" != focus && "$name" != race ]]; then
            # Do not promote an artifact phase without its own artifact proof.
            mv -- "$tmp" "$log" || return
            previous=$(sha256sum -- "$log") || return
            tmp=$(mktemp -- "$marker.XXXXXX") || return
            printf '%s %s\n' "$fingerprint" "${previous%% *}" >"$tmp" || return
            mv -- "$tmp" "$marker"
            return
        fi
        previous=$(sha256sum -- "$tmp") || return
        local proof
        proof=$(mktemp -- "$pending.XXXXXX") || return
        printf '%s\t%s\t%s\n' "$fingerprint" "${previous%% *}" "${tmp##*/}" >"$proof" || return
        mv -- "$proof" "$pending" || return
        mv -- "$tmp" "$log" || return
        tmp=$(mktemp -- "$marker.XXXXXX") || return
        printf '%s %s\n' "$fingerprint" "${previous%% *}" >"$tmp" || return
        mv -- "$tmp" "$marker" || return
        rm -f -- "$pending"
    else
        rc=$?
        printf 'phase %s exited %d; partial log: %s\n' "$name" "$rc" "$tmp" >&2
        return "$rc"
    fi
}

# Reuse a successful compiler phase only with its exact executable.
# A cold recovery can have the phase receipt without the generated file.
run_executable_phase() {
    local name="${1:?phase name}" log="${2:?phase log}" out="${3:?phase artifact}"
    shift 3
    [[ "$name" =~ ^[A-Za-z0-9._-]+$ && -n "${AUDIT_INPUT_KEY:-}" && "$#" -gt 0 ]] || return 2
    local phase="$log.$name.sha256" proof="$log.$name-artifact.sha256" sum evidence tmp
    if [[ -f "$phase" ]];then
        sum=
        if [[ -f "$out" && -x "$out" && ! -L "$out" && -s "$proof" ]];then
            sum="$(sha256sum -- "$out")" || return
            sum="${sum%% *}"
        fi
        if [[ -z "$sum" || "$sum" != "$(<"$proof")" ]];then
            evidence="$(sha256sum -- "$phase")" || return
            evidence="${evidence%% *}"
            cp -- "$phase" "$phase.no-matching-executable.$evidence" || return
            rm -- "$phase" || return
        fi
    fi
    run_phase "$name" "$log" "$@" || return
    [[ -f "$out" && -x "$out" && ! -L "$out" ]] || return 1
    sum="$(sha256sum -- "$out")" || return
    tmp="$(mktemp -- "$proof.XXXXXX")" || return
    printf '%s\n' "${sum%% *}" >"$tmp" || return
    mv -- "$tmp" "$proof"
}
