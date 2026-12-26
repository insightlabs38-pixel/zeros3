#!/bin/bash
# t.sh BIN OUT NAME... : each test in a process of its own, four at a time
B=$1; O=$2; shift 2; mkdir -p $O; cd "$(git rev-parse --show-toplevel)"
printf '%s\n' "$@" | xargs -P4 -I{} sh -c 's=$(date +%s%N); timeout 170 '$B' -test.run "^{}\$" -test.v >'$O'/{} 2>&1; r=$?; echo "{} exit $r $((($(date +%s%N)-$s)/1000000)) ms"'
