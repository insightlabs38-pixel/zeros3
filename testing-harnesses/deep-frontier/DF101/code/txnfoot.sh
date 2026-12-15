#!/bin/bash
# D75-F: matched split vs unit (txn) stores; footprint and per-record attribution after PUT, offline repack,
# gc + repack, and deep verify. Usage: txnfoot.sh LAB BIN OUTDIR "N SIZE CONC CONTENT VERSIONS"...
LAB=$1; BIN=$2; O=$3; shift 3
mkdir -p $O
for cell in "$@"; do
 read N SIZE CONC CONTENT VERS <<< "$cell"
 for arm in split txn; do
  st=$O/st-$arm; rm -rf $st
  tag="$CONTENT-n$N-s$SIZE-c$CONC-v$VERS|$arm"
  DF101_TXN_DIR=$st DF101_TXN_ARM=$arm DF101_TXN_N=$N DF101_TXN_SIZE=$SIZE DF101_TXN_CONC=$CONC DF101_TXN_CONTENT=$CONTENT DF101_TXN_VERSIONS=$VERS \
   $LAB -test.run '^TestDF101LabTxnPut$' -test.count=1 > /dev/null 2>&1 || echo "PUTFAIL $tag"
  for step in put repack gcrepack; do
   case $step in
    repack) ZEROS3_PUBLICATION=$arm $BIN repack -store $st -apply > $O/last.json 2>&1 || echo "REPACKFAIL $tag";;
    gcrepack) ZEROS3_PUBLICATION=$arm $BIN gc -store $st -apply > /dev/null 2>&1 || echo "GCFAIL $tag"; ZEROS3_PUBLICATION=$arm $BIN repack -store $st -apply > /dev/null 2>&1;;
   esac
   echo "$tag|$step|du=$(du -sb $st | cut -f1)|alloc=$(du -s --block-size=1 $st | cut -f1)|$(DF101_ATTR_DIR=$st $LAB -test.run '^TestDF101LabAttr$' -test.v -test.count=1 2>&1 | grep DF101ATTR)"
  done
  echo "$tag|verify|$($BIN verify -store $st -deep 2>&1 | grep -iE '^result|"ok"' | head -1)"
 done
done
