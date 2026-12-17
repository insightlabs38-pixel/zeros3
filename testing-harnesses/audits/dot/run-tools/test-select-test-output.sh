#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
. ./run-tools/select-test-output.sh
root="$(mktemp -d /tmp/zs-test-output-selection.XXXXXX)"
declare -a clean=()
trap 'for p in "${clean[@]}";do rmdir -- "$p";done; rm -rf -- "$root"' EXIT
mkdir -p "$root"/ma9990/{raw,tmp} "$root/work"
p="$root/ma9990/tmp/owner-race.test"
r="$root/ma9990/raw/race-binary.log"
mock_ext=320
mock_scratch=530
findmnt() {
    local first=0 arg
    for arg in "$@";do if [[ "$arg" == -f ]];then first=1;fi;done
    if [[ "${@: -1}" == /tmp || "${@: -1}" == "$root/work" ]];then
        printf 'tmpfs\n'
        if (( !first ));then printf 'tmpfs\n';fi
    else
        printf 'ext4\n'
    fi
}
df() {
    echo 'Filesystem 1M-blocks Used Available'
    if [[ "${@: -1}" == /tmp ]];then echo "t 800 200 $mock_scratch"; else echo "d 800 500 $mock_ext"; fi
}
test "$(select_test_output "$p" "$r" race-binary)" = "$p"
test ! -e "$p.tmpfs-path"
mock_scratch=340
test "$(AUDIT_PREARM_TEST_SCRATCH=1 select_test_output "$p" "$r" race-binary)" = "$p"
test ! -e "$p.tmpfs-path"
mock_scratch=530
touch "$p"
test "$(AUDIT_PREARM_TEST_SCRATCH=1 select_test_output "$p" "$r" race-binary)" = "$p"
test ! -e "$p.tmpfs-path"
rm -- "$p"
q="$(AUDIT_PREARM_TEST_SCRATCH=1 select_test_output "$p" "$r" race-binary)"
[[ "$q" =~ ^/tmp/zeros3-checked-test-output\.[A-Za-z0-9]{6}/owner-race\.test$ ]]
clean+=("${q%/*}")
test "$(select_test_output "$p" "$r" race-binary)" = "$q"
rm -- "$p.tmpfs-path"
mock_scratch=365
test "$(AUDIT_PREARM_TEST_SCRATCH=1 select_test_output "$p" "$r" race-binary)" = "$p"
extra="$(AUDIT_PREARM_TEST_SCRATCH=1 GOTMPDIR="$root/work" select_test_output "$p" "$r" race-binary)"
[[ "$extra" =~ ^/tmp/zeros3-checked-test-output\.[A-Za-z0-9]{6}/owner-race\.test$ ]]
clean+=("${extra%/*}")
rm -- "$p.tmpfs-path"
printf 'copying original to %s: write %s: no space left on device\n' "$p" "$p" >"$r.race-binary.attempt.test"
t="$(select_test_output "$p" "$r" race-binary)"
[[ "$t" =~ ^/tmp/zeros3-checked-test-output\.[A-Za-z0-9]{6}/owner-race\.test$ ]]
clean+=("${t%/*}")
test "$t" != "$q"
printf 'PASS: old defaults, capacity gate, existing output, stable checked path, and observed ENOSPC fallback.\n'
