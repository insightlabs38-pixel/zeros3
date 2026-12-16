#!/bin/bash
# build.sh BIN TAG FAM POL...: store per policy in $W/stores/TAG/FAM.POL with TestF39Build (put, optimize, online
# maintenance until idle, compact, dissect, exact whole reads, verify -deep). Serial; output $W/out/TAG/build-FAM-POL.txt
W=${W:-/home/user/f45}
bin=$1; tag=$2; fam=$3; shift 3
[ -n "$bin" ] && [ -n "$tag" ] && [ -n "$fam" ] || { echo usage; exit 2; }
for pol in "$@"; do
  d=$W/stores/$tag/$fam.$pol; rm -rf $d; mkdir -p $d $W/out/$tag
  python3 /home/user/f45/pub/testing-harnesses/audits/F45/code/rtime.py env F39_MANIFEST=$W/man/$fam.tsv F39_KEEP=$d F39_POLICY=$pol $bin -test.run 'TestF39Build$' -test.v -test.timeout 3h > $W/out/$tag/build-$fam-$pol.txt 2>&1
  echo "$fam $pol exit=$? $(date -u +%T) $(grep -E '^F39STAGE|^F39CHECK' $W/out/$tag/build-$fam-$pol.txt | tr '\n' ' ' | cut -c1-400)"
done
