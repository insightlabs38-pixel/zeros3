#!/bin/bash
# Source together with run_phase.sh inside the native stage's serial lock.
# AUDIT_INPUT_KEY must include the translator/updater and relevant environment.
run_stamp_guard() {
    local src="${1:?unstamped source}" dst="${2:?stamped source}" log="${3:?stamp log}" blob="${4:?engine identity}"
    shift 4
    local marker="$log.stamp.sha256" keyfile="$blob.stamp-input.sha256" key current receipt recorded expected logsum temporary
    [[ "$src" != "$dst" && -f "$src" && ! -L "$dst" && -n "${AUDIT_INPUT_KEY:-}" && $# -gt 0 ]] || return 2
    key=$({ sha256sum -- "$src"; printf '%s\0' "$AUDIT_INPUT_KEY" "$@"; } | sha256sum) || return
    key="${key%% *}"
    if [[ -s "$dst" && -s "$blob" && -s "$keyfile" && -f "$log" && -s "$marker" ]];then
        current="$(git hash-object "$dst")" || return
        logsum="$(sha256sum -- "$log")" || return
        read -r receipt recorded <"$marker" || return
        expected=$(printf '%s\0' "$AUDIT_INPUT_KEY;$key" stamp "$@" | sha256sum) || return
        expected="${expected%% *}"
        if [[ "$current" == "$(<"$blob")" && "$key" == "$(<"$keyfile")" && "$recorded" == "${logsum%% *}" && "$receipt" == "$expected" ]];then
            printf 'reuse producer stamp [%s]\n' "${key:0:12}" >&2
            return 0
        fi
    fi
    # A previous receipt must not skip an actual restamp after replacing
    # the working output with the precursor. Leave prior logs inspectable.
    cp -- "$src" "$dst" || return
    rm -f -- "$marker" || return
    AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$key" run_phase stamp "$log" "$@" || return
    current="$(git hash-object "$dst")" || return
    temporary="$(mktemp -- "$blob.XXXXXX")" || return
    printf '%s\n' "$current" >"$temporary" && mv -- "$temporary" "$blob" || return
    temporary="$(mktemp -- "$keyfile.XXXXXX")" || return
    printf '%s\n' "$key" >"$temporary" && mv -- "$temporary" "$keyfile"
}
