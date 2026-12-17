#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
. ./run-tools/select-cross-output.sh
d="$(mktemp -d /tmp/zs-cross-output-test.XXXXXX)"
declare -a created=()
trap 'for p in "${created[@]}";do rmdir -- "$p";done; rm -rf "$d"' EXIT
mkdir "$d"/{tmp,raw,src,work}
cd "$d/src"
x=../tmp/build-arm64
mock_ext=255;mock_scratch=250
findmnt() { if [[ "${@: -1}" == /tmp ]];then echo tmpfs;else echo ext4;fi; }
df() {
  printf 'FS MiB Used Free\n'
  if [[ "${@: -1}" == /tmp ]];then echo "tmpfs 800 200 $mock_scratch";else echo "ext4 800 500 $mock_ext";fi
}
test "$(select_cross_output arm64 "$x")" = "$x"
mock_ext=300
test "$(AUDIT_PREARM_CROSS_SCRATCH=1 GOTMPDIR="$d/work" select_cross_output arm64 "$x")" = "$x"
mock_ext=255
test "$(AUDIT_PREARM_CROSS_SCRATCH=1 GOTMPDIR="$d/work" select_cross_output arm64 "$x" | tee ../first)" != "$x"
p="$(cat ../first)"
[[ "$p" == /tmp/zeros3-checked-cross-result.*/build-arm64 ]]
created+=("$(dirname "$p")")
test "$(select_cross_output arm64 "$x")" = "$p"
rm -f -- "$x.tmpfs-path"
mock_scratch=224
test "$(AUDIT_PREARM_CROSS_SCRATCH=1 GOTMPDIR="$d/work" select_cross_output arm64 "$x")" = "$x"
touch -- "$x"
mock_scratch=250
test "$(AUDIT_PREARM_CROSS_SCRATCH=1 GOTMPDIR="$d/work" select_cross_output arm64 "$x")" = "$x"
rm -- "$x"
printf 'copying example to %s: write %s: no space left on device\n' "$x" "$x" >../raw/linux-arm64.log.linux-arm64.attempt.test
p="$(select_cross_output arm64 "$x")"
[[ "$p" == /tmp/zeros3-checked-cross-result.*/build-arm64 ]]
created+=("$(dirname "$p")")
printf 'PASS: legacy guard, low-space gate, stable marker, existing build, and final-copy recovery.\n'
