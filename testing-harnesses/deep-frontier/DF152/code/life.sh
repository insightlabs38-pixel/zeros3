#!/bin/bash
# life.sh OUT 'BIN|POL|ARM' ... -- 'ENV..;DIRS' ... : lifecycles, P at a time; appends JSON lines to OUT
S=${S:?}; o=$1; shift; p=(); while [ "$1" != -- ]; do p+=("$1"); shift; done; shift
for d in "$@"; do for x in "${p[@]}"; do printf '%s\0%s\0' "$x" "$d"; done; done | xargs -0 -n2 -P${P:-4} bash -c 'IFS="|" read -r b pol arm <<< "$0"; env ${1%%;*} TMPDIR='$S'/tmp GOMAXPROCS=${G:-1} DF152_POL="$pol" DF152_ARM="$arm" DF152_DIRS="${1#*;}" timeout 1500 '$S'/bin/$b.test -test.run "^TestDF152Life$" -test.timeout 0 | grep -v "^PASS" | sed "s/^LIFE //"' >> $o; python3 $S/lab/lsum.py $o
