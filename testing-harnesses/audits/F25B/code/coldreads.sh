#!/bin/bash
# coldreads.sh: reads with the page cache dropped before every read (F25B_DROP=1), 3 rounds x 300 reads, alternating
# deep ZMF2 (dy), record groups ZMF2 (rgy) and record groups ZMF3 (rgz).
cd /home/user/w; out=runs/reads/cold.tsv; : > $out
for r in 1 2 3; do for f in d-pyreq d-lodash d-cratesrc d-gomod v-flask v-serdejson d-jquery d-esbuild; do for st in dy rgy rgz; do
  F25B_DROP=1 F25B_STORE=st/$f.$st F25B_READS=300 /home/user/bin/lab58z.test -test.run 'TestF25BReads$' -test.v 2>&1 |
    grep F25BREAD | sed "s/^/fam=$f\tstore=$st\tround=$r\t/" >> $out
done; done; done
echo done >> $out
