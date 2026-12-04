#!/bin/bash
# runvar.sh BIN VARIANT OUT [FAMILIES]
S=/tmp/claude-0/-home-user-zeros3/f12f1752-c83f-5be4-a260-df8680df6a23/scratchpad
cd $S && DF33_CORPUS=${CORPUS:-$S/panel/f15} DF33_FX=${FX:-$S/fx} DF33_SCRATCH=$S/lane DF33_OUT=$3 DF33_VARIANT=$2 DF33_FAMILIES=$4 ./$1 -test.run '^TestDF33Panel$' -test.timeout 0 -test.v 2>&1 | grep -E 'FAIL|panic|ok|PASS' | tail -3
