# ab.sh OUT "ARMS" "FAMILIES": one lab life a family and arm, $J at a time
: ${S:?set S to a scratch directory with bin/ (DF168's bld.sh), c/SET/FAMILY and st/}
for f in $3; do for a in $2; do while [ $(jobs -rp|wc -l) -ge ${J:-4} ]; do wait -n; done
rm -rf $S/st/$a-$f; (LAB_STORE=$S/st/$a-$f LAB_OPT=1 LAB_TIME=${T:-20} LAB_QUIET=${Q:-25} LAB_ARM=$a LAB_MIX=$f LAB_DIRS=$S/c/${SET:-dev}/$f:${RULE:-k} LAB_OUT=$1 timeout 1500 $S/bin/lab-$a -test.timeout 24m -test.run 'Life$' > $S/run-$a-$f.txt 2>&1 || { echo "$a $f FAILED"; tail -5 $S/run-$a-$f.txt; }) & done; done; wait
