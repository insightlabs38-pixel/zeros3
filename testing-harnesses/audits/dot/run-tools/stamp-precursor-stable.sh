#!/bin/bash
# Source under the native stage lock, from the candidate src directory.
audit_stable_precursor() {
    local input="${1:?formatted precursor}" stable="${2:?stage-local stable precursor}" temp
    [[ -f "$input" && ! -L "$input" && "$input" != "$stable" && ! -L "$stable" ]] || return 2
    if [[ -f "$stable" ]] && cmp -s -- "$input" "$stable";then
        return 0
    fi
    temp="$(mktemp -- "$stable.input.XXXXXX")" || return
    if ! cp -- "$input" "$temp" || ! mv -T -- "$temp" "$stable";then
        rm -f -- "$temp"
        return 1
    fi
}
