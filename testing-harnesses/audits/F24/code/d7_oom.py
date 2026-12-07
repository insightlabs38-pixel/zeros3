#!/usr/bin/env python3
"""7D x Domain 4: an online gc pass on the 1M-object store under an address-space limit (prlimit --as on the
server only). Records whether the pass completes or the server dies, then reopens without the limit and checks."""
import os, sys, re, json, time
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
os.environ.setdefault('PORT', '19445')
import lanes as L
import d7_cost as C
N = 1000000
st = os.path.join(C.W, f'n{N}.store')
mp = os.path.join(C.W, f'n{N}.map')
out = open(os.path.join(C.W, 'deep.jsonl'), 'a')
for mib in [int(a) for a in sys.argv[1:]]:
    log = os.path.join(C.W, f'oom-{mib}.log')
    if os.path.exists(log):
        os.remove(log)
    s = L.Serve(C.ZBIN, st, C.W, extra=['-maintenance', 'gc', '-maintenance-interval', '0'], log=log,
                prefix=['prlimit', f'--as={mib << 20}', '--'])
    row = {'n': N, 'what': f'online-gc-pass-as{mib}', 'up': s.up}
    if s.up:
        t0 = time.time()
        L.c24(C.W, 'raw', '-m', 'POST', '-p', '/_zeros3/v1/maintenance', timeout=60)
        while time.time() - t0 < 300 and s.alive():
            if 'maintenance pass' in open(log, errors='replace').read():
                break
            time.sleep(0.1)
        row['alive_after'] = s.alive()
        row['secs'] = round(time.time() - t0, 2)
        s.term()
    else:
        s.wait(10)
    txt = open(log, errors='replace').read()
    m = re.search(r'fatal error: [^\n]*', txt)
    row['exit'] = s.p.returncode
    row['fatal'] = m.group(0) if m else None
    row['pass_report'] = bool(re.search(r'maintenance pass: \{', txt))
    row['pass_failed'] = (re.search(r'maintenance pass failed: [^\n]{0,200}', txt) or [None])[0] if re.search('maintenance pass failed', txt) else None
    row['reopen_check'] = C.sample_check(st, mp, N // 2000)
    v = C.measure([C.ZBIN, 'verify', '-store', st])
    row['verify_rc'] = v['rc']
    out.write(json.dumps(row) + '\n'); out.flush()
    print(json.dumps(row), flush=True)
