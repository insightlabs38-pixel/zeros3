#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
bash recovery-support/restore-erofs3448.sh
d="$base/zs-erofs3448/sparse3467"
mkdir -p "$d"
if ! test -f "$d/source/sparse.bin" || ! echo "06c35789d48188ec992bb2b913a88d7dc55b19a2f3f4837f35f59a8c5edb5197  $d/source/sparse.bin"|sha256sum -c --status;then python studies/3467/producer.py "$base" > "$d/reproduced3467.json";fi
if ! test -f "$d/normalized-a.tar" || ! echo "a0d47dc34f82ae21a5165bae1d153eb88c153b7be278effc134dfd09bfb9ea95  $d/normalized-a.tar"|sha256sum -c --status;then python studies/3468/producer.py "$base" > "$d/reproduced3468.json";cmp "$d/reproduced3468.json" studies/3468/out/result.json;fi
if ! test -f "$d/custom-a.idx" || ! echo "bf7b6433d41a2c7320c94893233ea60ab2f45bebbc31bb7f65965ecb01b2a038  $d/custom-a.idx"|sha256sum -c --status;then python studies/3471/verify.py "$base" > "$d/reproduced3471.json";cmp "$d/reproduced3471.json" studies/3471/out/result.json;fi
d="$base/zs-erofs3448/sparse3472";mkdir -p "$d"
if ! test -f "$d/custom-a.idx" || ! echo "9fd905e724065e405f4d972884d12e13384171c00f1787321cfae5a33d5b883c  $d/custom-a.idx"|sha256sum -c --status || ! echo "5cd6e42d5820e7fb0cc1ff0c5aeb2f64fee8b5143635b6e11482e69238376356  $d/normalized-a.tar"|sha256sum -c --status;then python studies/3472/end_allocated.py "$base" > "$d/reproduced3472.json";cmp "$d/reproduced3472.json" studies/3472/out/result.json;fi
