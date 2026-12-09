#!/bin/bash
# zmf3reads.sh: measured reads, ZMF2 (rgy) vs ZMF3 (rgz) record-group stores, alternating, 3 rounds x 2000 reads.
cd /home/user/w; out=runs/reads/zmf3.tsv; : > $out
for r in 1 2 3; do for f in d-pyreq d-lodash d-cratesrc d-gomod v-flask v-serdejson v-xterm d-jquery; do for st in rgy rgz; do
  F25B_STORE=st/$f.$st F25B_READS=2000 /home/user/bin/lab58z.test -test.run 'TestF25BReads$' -test.v 2>&1 |
    grep F25BREAD | sed "s/^/fam=$f\tstore=$st\tround=$r\t/" >> $out
done; done; done
echo done >> $out
