# Source in a stage's src directory. Choose a regular build output, and keep
# that choice for recovery if the final ext4 copy had failed.
select_cross_output() {
    local arch="$1" dst="$2" record temp
    [[ "$arch" =~ ^(amd64|arm64)$ && "$dst" == "../tmp/build-$arch" ]] || return 2
    record="../tmp/build-$arch.tmpfs-path"
    if [ ! -e "$record" ]; then
        if [ -e "$dst" ] || ! grep -Fqs "to $dst: write $dst: no space left on device" ../raw/linux-"$arch".log.linux-"$arch".attempt.*; then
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
