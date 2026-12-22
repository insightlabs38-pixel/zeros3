#!/bin/bash
# interleaved A/B of a whole history build: pin (no protection), candidate without PROTECT.json, candidate L8m1
D=/home/user/data; H=${1:-git}; R=${2:-3}; OUT=${3:-/home/user/f47raw/ab-build-$H.jsonl}
for r in $(seq 1 $R); do
  for arm in pin cand-off cand-L8m1; do
    o=$D/ab-$H-$arm; rm -rf $o; mkdir -p $o
    case $arm in pin) B=/home/user/f47bin/f47lab-pin.test; P="";; cand-off) B=/home/user/f47bin/f47lab-cand3.test; P="";; cand-L8m1) B=/home/user/f47bin/f47lab-cand3.test; P=',"protect":{"k":8,"m":1}';; esac
    cfg="{\"name\":\"$H\",\"real_dir\":\"$D/hist-$H\",\"out\":\"$o\",\"keep\":3,\"seals\":4,\"snap_every\":4$P}"
    python3 - "$B" "$cfg" "$arm" "$r" >> $OUT <<'PY'
import os, sys, time, json, subprocess
b, cfg, arm, r = sys.argv[1:]
t0 = time.time()
p = subprocess.Popen([b, '-test.run', 'TestF47Build', '-test.timeout', '0'], env=dict(os.environ, F47_CFG=cfg), stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
_, st, ru = os.wait4(p.pid, 0)
out = json.loads(cfg)['out']
steps = [json.loads(l) for l in open(os.path.join(out, 'build.jsonl'))]
print(json.dumps({'arm': arm, 'round': int(r), 'rc': os.waitstatus_to_exitcode(st), 'wall_s': round(time.time() - t0, 3), 'cpu_s': round(ru.ru_utime + ru.ru_stime, 3), 'maxrss_kb': ru.ru_maxrss, 'step_wall_ms_sum': round(sum(s['WallMs'] for s in steps), 1)}))
PY
  done
done
