#!/bin/bash
# reads.sh TESTBIN "arm=store,arm=store": copies are read, one process
S=/tmp/claude-0/-home-user-zeros3/917c5a9c-b236-53c4-9815-bc988c4b9009/scratchpad; cd $S/t138
DF138_STORES=$2 timeout 600 $S/$1.test -test.run '^TestDF138Read$' -test.v 2>&1 | grep -v '^=\|^PASS\|^ok\|^---'
