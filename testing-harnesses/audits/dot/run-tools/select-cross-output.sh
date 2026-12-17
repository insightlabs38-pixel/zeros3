# Source in a stage's src directory. Choose a regular build output, and keep
# that choice for recovery if the final ext4 copy had failed.
select_cross_output() {
    local arch="$1" dst="$2" record temp available scratch alt=0
    [[ "$arch" =~ ^(amd64|arm64)$ && "$dst" == "../tmp/build-$arch" ]] || return 2
    record="../tmp/build-$arch.tmpfs-path"
    if [ ! -e "$record" ]; then
        if [ -e "$dst" ]; then
            printf '%s\n' "$dst"
            return 0
        fi
        if grep -Fqs "to $dst: write $dst: no space left on device" ../raw/linux-"$arch".log.linux-"$arch".attempt.*; then
            alt=1
        elif [[ "${AUDIT_PREARM_CROSS_SCRATCH:-0}" == 1 && "${GOTMPDIR:-}" == /tmp/* &&
                -d "$GOTMPDIR" && ! -L "$GOTMPDIR" ]] &&
             [[ "$(findmnt -n -f -o FSTYPE -T ../tmp)" == ext4 ]] &&
             [[ "$(findmnt -n -f -o FSTYPE -T /tmp)" == tmpfs ]] &&
             [[ "$(stat -c %d "$GOTMPDIR")" == "$(stat -c %d /tmp)" ]]; then
            available="$(df -m ../tmp | awk 'NR==2 {print $4}')"
            scratch="$(df -m /tmp | awk 'NR==2 {print $4}')"
            if [[ "$available" =~ ^[0-9]+$ && "$scratch" =~ ^[0-9]+$ ]] &&
               (( available < 180 && scratch >= 225 )); then
                alt=1
            fi
        fi
        if (( !alt )); then
            printf '%s\n' "$dst"
            return 0
        fi
        temp="$(mktemp -d /tmp/zeros3-checked-cross-result.XXXXXX)" || return
        printf '%s/build-%s\n' "$temp" "$arch" >"$record.new" || return
        mv -- "$record.new" "$record" || return
    fi
    test -f "$record" && test ! -L "$record" || return 2
    local path
    path="$(<"$record")"
    if ! [[ "$path" =~ ^/tmp/zeros3-checked-cross-result\.[A-Za-z0-9]{6}/build-$arch$ ]]; then return 2; fi
    temp="${path%/*}"
    test ! -L "$temp" || return 2
    mkdir -p -- "$temp" || return
    printf '%s\n' "$path"
}
