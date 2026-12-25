# tr.sh "ARM:STORE ...": trace_test.go of the environment (SIZE MIN ZIPF SEED N WARM GOMEMLIMIT LAB_REFKB), engines in turn; S: scratch with bin/tr-ARM and st/STORE
for x in $1; do a=${x%%:*} st=${x#*:}; LAB_STORE=$S/st/$st ARM=$a:$st $S/bin/tr-$a -test.run Trace | grep TRACE || echo fail $x; done
