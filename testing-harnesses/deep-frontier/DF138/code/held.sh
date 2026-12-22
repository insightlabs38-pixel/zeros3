#!/bin/bash
# held.sh SET FAMILY... : append (all kept), slide (keep 6), import (all at once); both arms side by side, four processes
S=/tmp/claude-0/-home-user-zeros3/917c5a9c-b236-53c4-9815-bc988c4b9009/scratchpad; set=$1; shift
for x in append:3 slide:6 import:3; do for f in "$@"; do echo "base ro135 $f ${x%:*} ${x#*:}"; echo "new t138 $f ${x%:*} ${x#*:}"; done; done |
 xargs -P 4 -L1 bash -c "TREE=\$1 P=1 $S/lab/life.sh \$0 $set \$3 \$4 $set \$2"
