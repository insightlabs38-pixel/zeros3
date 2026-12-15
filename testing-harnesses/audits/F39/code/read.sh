#!/bin/bash
# usage: read.sh BIN STORE(fam.pol) OUTTAG [classes]  copies the built store fresh and runs TestF39Read
bin=$1; st=$2; tag=$3; cls=${4:-}
fam=${st%.*}
d=/home/user/f39/rs/$tag.$st; rm -rf $d; mkdir -p /home/user/f39/rs; cp -a /home/user/f39/stores/$st $d
mkdir -p /home/user/f39/out/reads
GOMAXPROCS=4 F39_CAP_S=${F39_CAP_S:-60} F39_CLASSES=$cls F39_MANIFEST=/home/user/f39/data/$fam.tsv F39_KEEP=$d $bin -test.run 'TestF39Read$' -test.v -test.timeout 3h > /home/user/f39/out/reads/$tag.$st.txt 2>&1
echo "$tag $st exit=$? $(date -u +%T)"
rm -rf $d
