#!/bin/bash
# run.sh LAB TAG MANIFEST SCRIPT [ENV...]
SP=${DF117_WORK:?set DF117_WORK: data/ (fetch40.py output), runs/, stores/, lab-*.test}
LAB=$1; TAG=$2; MAN=$3; SCR=$4; shift 4
env F40_KEEP=${KEEP:-3} "$@" F40_MANIFEST="$MAN" F40_SCRIPT="$SCR" F40_KEEPDIR=$SP/stores/$TAG $LAB -test.run '^TestF40Lab$' -test.v -test.timeout 6h 2>&1 | grep -v '^=== ' > $SP/runs/$TAG.txt
rm -rf $SP/stores/$TAG
tail -3 $SP/runs/$TAG.txt
