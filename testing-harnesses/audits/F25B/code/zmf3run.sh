#!/bin/bash
# zmf3run.sh: ZMF3 opt-in vs the same lab binary without it, record groups and deep, dev + validation families.
cd /home/user/w
F="d-jquery d-lodash d-coll d-pyreq d-gomod d-cratesrc d-wheelbin d-caniuse d-esbuild v-alpine v-pako v-flask v-xterm v-serdejson v-pillowbin"
for f in $F; do
  ZEROS3_RECORD_GROUPS=1 LAB=/home/user/bin/lab58z.test /home/user/f25b/code/panel.sh rgy deep $f
  ZEROS3_RECORD_GROUPS=1 ZEROS3_MANIFEST_FORMAT=zmf3 LAB=/home/user/bin/lab58z.test /home/user/f25b/code/panel.sh rgz deep $f
  LAB=/home/user/bin/lab58z.test /home/user/f25b/code/panel.sh dy deep $f
  ZEROS3_MANIFEST_FORMAT=zmf3 LAB=/home/user/bin/lab58z.test /home/user/f25b/code/panel.sh dz deep $f
done
echo ZMF3DONE >> runs/panel.log
