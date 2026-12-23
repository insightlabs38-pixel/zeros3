#!/bin/bash
# screen.sh BIN OUT 'POL|ARM' ... -- DIR...: every policy on every family, 4 at a time
S=${S:?}; b=$1 o=$2; shift 2; p=(); while [ "$1" != -- ]; do p+=("$1"); shift; done; shift
for d in "$@"; do for x in "${p[@]}"; do printf '%s\0%s\0' "$x" "$d"; done; done | xargs -0 -n2 -P${P:-4} bash -c 'TMPDIR=$S/tmp GOMAXPROCS=${G:-2} DF152_POL="${0%|*}" DF152_ARM="${0##*|}" DF152_DIRS="$1" timeout 900 '$S/bin/$b'.test -test.run "^TestDF152Screen$" -test.timeout 0 | grep -v "^PASS"' > $o; sort -k1,1 -s $o
