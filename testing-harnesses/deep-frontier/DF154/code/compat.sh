#!/bin/bash
# compat.sh STORE: a store with stacks against the baseline's command and back (works on a copy)
c=$S/st/compat-$(basename $1); b=$S/bin; [ -e $c ] || cp -a $1 $c
echo "== features"; grep -o '"hstack1"' $c/FORMAT.json
echo "== baseline refuses"; $b/base verify -store $c 2>&1 | tail -2 | cut -c1-300
echo "== candidate verifies"; $b/cand verify -deep -store $c 2>&1 | tail -2 | cut -c1-300
echo "== revert"; $b/cand authority revert -store $c -all -apply 2>&1 | tail -3 | cut -c1-300; grep -c hstack1 $c/FORMAT.json
echo "== baseline verifies"; $b/base verify -deep -store $c 2>&1 | tail -2 | cut -c1-300
