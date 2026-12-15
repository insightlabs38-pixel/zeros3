#!/usr/bin/env python3
"""Run F36 lab configurations (one JSON object per line on stdin) in parallel."""
import json, os, subprocess, sys, time
from concurrent.futures import ThreadPoolExecutor
binp = os.environ.get('F36_BIN', '/home/user/lab/f36.test')
jobs = int(os.environ.get('F36_JOBS', '3'))
cfgs = [json.loads(l) for l in sys.stdin if l.strip()]
def run(c):
    t0 = time.time()
    env = dict(os.environ, F36_CFG=json.dumps(c), GOMAXPROCS=os.environ.get('F36_PROCS', '2'))
    p = subprocess.run([binp, '-test.run', 'TestF36Lifecycle', '-test.timeout', '3h'], env=env, capture_output=True, text=True, cwd='/home/user/lab')
    ok = p.returncode == 0
    msg = f"{'ok ' if ok else 'FAIL'} {time.time()-t0:7.1f}s {c.get('tag')} {c['workload']} {c['policy']} seed={c.get('seed')}"
    if not ok:
        msg += '\n' + (p.stdout + p.stderr)[-3000:]
    print(msg, flush=True)
    return ok
with ThreadPoolExecutor(jobs) as ex:
    res = list(ex.map(run, cfgs))
print(f"{sum(res)}/{len(res)} ok")
sys.exit(0 if all(res) else 1)
