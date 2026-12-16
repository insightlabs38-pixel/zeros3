#!/bin/bash
# life.sh: F45 lifecycle checks after the scored run (serial). Uses the stores scored.sh kept (v-l1 Z1a/P1).
W=${W:-/home/user/f45}; C=$W/pub/testing-harnesses/audits/F45/code; O=$W/out/life; S=$W/stores/life
mkdir -p $O $S; L=$C/zeros3_f45lab_test.go.txt
for e in eng:pin proto:proto; do src=${e%%:*}; nm=${e##*:}
  cp $L $W/$src/zeros3_f45lab_test.go && (cd $W/$src && go test -tags f45lab -c -o $W/bin/life-$nm.test .); rm -f $W/$src/zeros3_f45lab_test.go; done
run() { name=$1; bin=$2; shift 2; env "$@" $W/bin/$bin.test -test.v -test.timeout 2h > $O/$name.txt 2>&1; echo "$name rc=$? $(grep -E '^F45|^F39(CHECK|DELETE|STAGE\toptimize)|^--- |panic|refus' $O/$name.txt | tr '\n\t' '  ' | cut -c1-400)"; }
# 1 malformed, truncated and unsupported inputs
for a in P1a:life-pin Z1a:life-proto; do arm=${a%%:*}; bin=${a##*:}; rm -rf $S/m-bad.$arm; mkdir -p $S/m-bad.$arm
  run build-m-bad-$arm $bin F45_MW=1e-9 F39_MANIFEST=$W/man/m-bad.tsv F39_KEEP=$S/m-bad.$arm F39_POLICY=strong -test.run 'TestF39Build$'; done
# 2 fence: a pin build opening a store that holds zlepage pages; proto reading a pin store
rm -rf $S/fence && cp -a $W/stores/scored/v-l1.Z1a $S/fence
run fence-pin-opens-proto life-pin F39_MANIFEST=$W/man/v-l1.tsv F39_KEEP=$S/fence F39_CLASSES=whole -test.run 'TestF39Read$'
rm -rf $S/legacy && cp -a $W/stores/scored/v-l1.P1 $S/legacy
run legacy-proto-reads-pin life-proto F39_MANIFEST=$W/man/v-l1.tsv F39_KEEP=$S/legacy F39_CLASSES=whole,r4k -test.run 'TestF39Read$'
# 3 reopen, closure export, partial uploads (proto); imports into fresh pin and proto stores
rm -rf $S/life $O/xfer && cp -a $W/stores/scored/v-l1.Z1a $S/life
run life-proto life-proto F39_MANIFEST=$W/man/v-l1.tsv F39_KEEP=$S/life F45_XFER_OUT=$O/xfer -test.run 'TestF45Life$'
for k in peer:life-pin full:life-pin full:life-proto; do kind=${k%%:*}; bin=${k##*:}; d=$S/imp-$kind-$bin; rm -rf $d; mkdir -p $d
  run import-$kind-$bin $bin F45_XFER_IN=$O/xfer F45_IMPORT_KIND=$kind F39_KEEP=$d -test.run 'TestF45Import$'; done
# 4 delete of shared data (two of four granules) then maintenance, compact, exact reads, verify
rm -rf $S/del && cp -a $W/stores/scored/v-l1.Z1a $S/del
run delete-proto life-proto F39_MANIFEST=$W/man/v-l1.tsv F39_KEEP=$S/del F39_DELETE=d0.nc,d2.nc -test.run 'TestF39Delete$'
# 5 Zarr multi-object snapshot capture and restore source across rewrites, deletes, optimize and compact
for a in P1a:life-pin Z1a:life-proto; do arm=${a%%:*}; bin=${a##*:}; for fam in d-nwm v-z2zlib; do d=$S/snap-$fam.$arm; rm -rf $d; mkdir -p $d
  run snap-$fam-$arm $bin F45_MW=1e-9 F39_MANIFEST=$W/man/$fam.tsv F39_KEEP=$d F39_POLICY=strong -test.run 'TestF45Snap$'; done; done
# 6 exactness scan of the held-out HDF5 files (H1): every zlib unit, its reproducing level, refusals, re-encode rate
run zle-scan-held proto-zle F45_FILES="$(ls $W/data/held/wrf/* $W/data/bad/* | tr "\n" " ")" -test.run 'TestF45ZleScan$'
