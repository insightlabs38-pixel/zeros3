#!/bin/sh
# F19 exploratory arm (after the holdout): repair of the incremental lock-in with tools that exist today. The epoch
# lane's final store (DF27 analog) is copied, every content reverted to CDC (`authority revert -all`), then drained
# with optimize (the from-CDC plan) and read back. Compare with the epoch lane's own full drain (drain-*.jsonl).
C=/home/user/wt/audit/testing-harnesses/audits/F19/code; RAW=$C/../raw; BIN=/home/user/bin/zeros3-df32
T=${T:-/home/user/bin/zeros3-f19c.test}
for S in ${SPLITS:-dev holdout}; do
  SRC=/home/user/run/$( [ $S = holdout ] && echo ho || echo dev )/st-epoch
  echo "$(date -u +%T) $S revert"
  rm -rf /home/user/run/repair/w; mkdir -p /home/user/run/repair; cp -a "$SRC" /home/user/run/repair/w
  python3 -I - "$BIN" /home/user/run/repair/w "$RAW/repair-$S.jsonl" <<'PY'
import json, resource, subprocess, sys, time
b, w, out = sys.argv[1:4]
r0 = resource.getrusage(resource.RUSAGE_CHILDREN); t0 = time.perf_counter()
p = subprocess.run([b, "authority", "revert", "-store", w, "-all"], capture_output=True, text=True)
r1 = resource.getrusage(resource.RUSAGE_CHILDREN)
rec = {"phase": "revert-all", "rc": p.returncode, "wall_s": time.perf_counter() - t0,
       "cpu_s": (r1.ru_utime - r0.ru_utime) + (r1.ru_stime - r0.ru_stime), "maxrss_kb": r1.ru_maxrss,
       "stdout_tail": p.stdout[-400:], "stderr_tail": p.stderr[-400:]}
open(out, "a").write(json.dumps(rec) + "\n"); print(rec["rc"], round(rec["cpu_s"], 1))
PY
  echo "$(date -u +%T) $S drain"
  F19_READTEST=$T F19_TRACE=/home/user/corpus/trace-$S.tsv python3 -I $C/drain.py $BIN /home/user/run/repair/w \
    /home/user/run/repair/d "$RAW/repair-drain-$S.jsonl" epoch-revert full || echo "drain $S FAILED"
done
echo "$(date -u +%T) repair done"
