# Retry a verified test build at a regular alternate output only if the
# ext4 destination copy (not the test) really ran out of space.
select_test_output() {
    local default="$1" log="$2" label="$3" record temp path
    [[ "$default" =~ /ma[0-9]{4}/tmp/(owner-)?(focus|race)\.test$ ]] || return 2
    [[ "$label" =~ ^(focus|race)-binary$ ]] || return 2
    record="$default.tmpfs-path"
    if [ ! -e "$record" ]; then
        if [ -e "$default" ] || ! grep -Fqs "to $default: write $default: no space left on device" "$log"."$label".attempt.*;then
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
