# Retry a verified test build at a regular alternate output after a
# destination copy fails. After observed repeated copy failures a NEW lane
# may explicitly pre-arm the same checked path when the mounts have room.
# This never moves existing binaries, a test store, or an admission check.
# Bind-mounted scratch may list the same underlying filesystem twice;
# use only the resolved first filesystem instead of comparing two lines.
select_test_output() {
    local default="$1" log="$2" label="$3" record temp path alt=0 ext scratch min_scratch=460
    [[ "$default" =~ /ma[0-9]{4}/tmp/(owner-)?(focus|race)\.test$ ]] || return 2
    [[ "$label" =~ ^(focus|race)-binary$ ]] || return 2
    record="$default.tmpfs-path"
    if [ ! -e "$record" ]; then
        if [ -e "$default" ]; then
            printf '%s\n' "$default"
            return 0
        fi
        if grep -Fqs "to $default: write $default: no space left on device" "$log"."$label".attempt.*; then
            alt=1
        elif [[ "${AUDIT_PREARM_TEST_SCRATCH:-0}" == 1 ]] &&
             [[ "$(findmnt -n -f -o FSTYPE -T "${default%/*}")" == ext4 ]] &&
             [[ "$(findmnt -n -f -o FSTYPE -T /tmp)" == tmpfs ]]; then
            ext="$(df -m "${default%/*}" | awk 'NR==2 {print $4}')"
            scratch="$(df -m /tmp | awk 'NR==2 {print $4}')"
            # The pinned Go moveOrCopyFile normally renames a just-linked
            # workload when GOTMPDIR and the output are on the same device.
            # Give remaining scratch a conservative reserve even then (a
            # cache-source file may still need a copy).
            if [[ "${GOTMPDIR:-}" == /tmp/* && -d "$GOTMPDIR" && ! -L "$GOTMPDIR" ]] &&
               [[ "$(findmnt -n -f -o FSTYPE -T "$GOTMPDIR")" == tmpfs ]] &&
               [[ "$(stat -c %d "$GOTMPDIR")" == "$(stat -c %d /tmp)" ]]; then
                min_scratch=340
            fi
            if [[ "$ext" =~ ^[0-9]+$ && "$scratch" =~ ^[0-9]+$ ]] &&
               (( ext < 440 && scratch >= min_scratch )); then
                alt=1
            fi
        fi
        if (( !alt )); then
            printf '%s\n' "$default"
            return 0
        fi
        temp="$(mktemp -d /tmp/zeros3-checked-test-output.XXXXXX)" || return
        printf '%s/%s\n' "$temp" "${default##*/}" >"$record.new" || return
        mv -- "$record.new" "$record" || return
    fi
    test -f "$record" && test ! -L "$record" || return 2
    path="$(<"$record")"
    [[ "$path" =~ ^/tmp/zeros3-checked-test-output\.[A-Za-z0-9]{6}/(owner-)?(focus|race)\.test$ ]] || return 2
    test "${path##*/}" = "${default##*/}" || return 2
    temp="${path%/*}"
    test ! -L "$temp" || return 2
    mkdir -p -- "$temp" || return
    printf '%s\n' "$path"
}
