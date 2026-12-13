#!/usr/bin/env bash
# Source after run-phase.sh. Hold the audit lock. The caller must include fixture,
# runner, and harness digests in AUDIT_INPUT_KEY; each command runs all arms for
# one pair before returning success. Do not treat an interrupted pair as usable.
run_audit_pairs() {
    local dir="${1:?pair directory}" count="${2:?pair count}" label="${3:?cell label}"
    shift 3
    [[ "$count" =~ ^[1-9][0-9]*$ && "$label" =~ ^[A-Za-z0-9._-]+$ ]] || return 2
    (($#)) || return 2
    mkdir -p -- "$dir"
    local i id combined tmp
    local -a parts=()
    combined="$dir/$label.log"
    for ((i=0; i<count; i++)); do
        printf -v id '%03d' "$i"
        id="$label.$id"
        run_phase "$id" "$dir/$id.log" "$@" "$i" || return
        parts+=("$dir/$id.log")
    done
    tmp=$(mktemp -- "$combined.XXXXXX") || return
    cat -- "${parts[@]}" >"$tmp" || return
    mv -- "$tmp" "$combined"
}
