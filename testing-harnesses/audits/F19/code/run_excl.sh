#!/bin/sh
# F19 exploratory arm (after the holdout, not a frozen rule): the deferred optimize pass on each split's cdc-lane
# final store, unscoped / scoped to every family / scoped without the gate-settled families (code/excl_scopes.py),
# each followed by the CDC-only drain and the full read-back (DRAIN=0: optimize only; SFX: label suffix for repeats).
C=/home/user/wt/audit/testing-harnesses/audits/F19/code; RAW=$C/../raw; BIN=/home/user/bin/zeros3-df32
T=${T:-/home/user/bin/zeros3-f19c.test}; X=/home/user/run/excl
for S in ${SPLITS:-holdout dev}; do
  SRC=/home/user/run/$( [ $S = holdout ] && echo ho || echo dev )/st-cdc
  for A in ${ARMS:-unscoped all excl}; do
    echo "$(date -u +%T) $S $A"
    rm -rf "$X/$S/w-$A"; cp -a "$SRC" "$X/$S/w-$A"
    SC=""; [ $A != unscoped ] && SC="$X/$S/$A.txt"
    F19_STORE="$X/$S/w-$A" F19_OUT=$RAW/excl-$S.jsonl F19_LABEL=$A${SFX:-} F19_SCOPES=$SC GOGC=25 \
      $T -test.run '^TestF19Excl$' -test.count=1 -test.timeout 0 > "$X/$S/opt-$A.log" 2>&1 || echo "opt $S $A FAILED"
    if [ "${DRAIN:-1}" = 1 ]; then
      F19_READTEST=$T F19_TRACE=/home/user/corpus/trace-$S.tsv python3 -I $C/drain.py $BIN "$X/$S/w-$A" "$X/$S/d-$A" \
        $RAW/excl-drain-$S.jsonl "$A" noopt || echo "drain $S $A FAILED"
    fi
    rm -rf "$X/$S/w-$A" "$X/$S/d-$A"
  done
done
echo "$(date -u +%T) excl done"
