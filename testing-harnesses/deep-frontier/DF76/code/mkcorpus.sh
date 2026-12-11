#!/bin/bash
# mkcorpus.sh DIR REPO: the DF76 panel (local, authentic where possible; repeat is synthetic)
set -e; C=$1; T=$2/testing-harnesses; mkdir -p $C/dev $C/conf
cat /usr/local/go/src/net/http/*.go | head -c 2000000 > $C/dev/src
cat $T/deep-frontier/DF40/raw/qual/root-qualify.log $T/deep-frontier/DF44/raw/qual/root-qualify.log | head -c 2000000 > $C/dev/logs
cat /usr/share/iso-codes/json/iso_639-3.json $T/deep-frontier/DF49/raw/authority/authority.json | head -c 2000000 > $C/dev/json
head -c 2000000 /usr/bin/git > $C/dev/bin; head -c 1000000 $(go env GOROOT)/pkg/tool/linux_amd64/compile > $C/dev/bin2
cat $(find /usr/share/doc -name '*.gz' | sort | head -400) 2>/dev/null | head -c 1000000 > $C/dev/gz
head -c 500000 /dev/urandom > $C/dev/rand
head -c 1500000 $T/z4/p2/results/ab_main.jsonl > $C/dev/ndjson
python3 -I -c '
import random,sys; random.seed(7)
frag=[bytes(random.getrandbits(8) for _ in range(random.randint(200,3000))) for _ in range(40)]
out=bytearray()
while len(out)<1500000:
    f=bytearray(random.choice(frag))
    for _ in range(3): f[random.randrange(len(f))]=random.getrandbits(8)
    out+=f
open(sys.argv[1],"wb").write(out[:1500000])' $C/dev/repeat
cat $(find /usr/lib/python3.12 -name '*.py' | sort | head -300) | head -c 2000000 > $C/conf/src
cat $T/deep-frontier/DF44/raw/authority/authority-attempt1.log $T/deep-frontier/DF4/results/libevent-first-8.log $T/z4/p8/results/qualification/root_race_attempt2_heap_corruption.log | head -c 1500000 > $C/conf/logs
cat /usr/share/iso-codes/json/iso_3166-2.json $T/deep-frontier/DF50/raw/h50/rep0.json | head -c 2000000 > $C/conf/json
cat $(ls -S /usr/lib/x86_64-linux-gnu/*.so* | head -5) | head -c 2000000 > $C/conf/bin
cat /usr/share/man/man1/*.gz | head -c 1000000 > $C/conf/gz
head -c 1500000 $T/competitive/c19/results/retention.jsonl > $C/conf/ndjson
head -c 1500000 $T/deep-frontier/DF47/raw/h47/manifest-h47.tsv > $C/conf/tsv
