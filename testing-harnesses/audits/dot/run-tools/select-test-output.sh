# Retry a verified test build at a regular alternate output after a
# destination copy fails. After observed repeated copy failures a NEW lane
# may explicitly pre-arm the same checked path when the mounts have room.
# This never moves existing binaries, a test store, or an admission check.
select_test_output() {
    local default="$1" log="$2" label="$3" record temp path alt=0 ext scratch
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
             [[ "$(findmnt -no FSTYPE -T "${default%/*}")" == ext4 ]] &&
             [[ "$(findmnt -no FSTYPE -T /tmp)" == tmpfs ]]; then
            ext="$(df -m "${default%/*}" | awk 'NR==2 {print $4}')"
            scratch="$(df -m /tmp | awk 'NR==2 {print $4}')"
            if [[ "$ext" =~ ^[0-9]+$ && "$scratch" =~ ^[0-9]+$ ]] &&
               (( ext < 440 && scratch >= 460 )); then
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
