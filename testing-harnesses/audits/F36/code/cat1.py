#!/usr/bin/env python3
"""Category 1 (real object storage), anonymous read-only requests to a public
AWS Open Data bucket: Date-header clock offset bounds, Last-Modified and LIST
time precision, checksum headers, and ranged GET time to first byte. Runs
through the environment's HTTPS proxy, which adds its own latency."""
import subprocess, time, json, random, email.utils, sys
URL = 'https://noaa-ghcn-pds.s3.amazonaws.com/csv/by_year/2020.csv'
SIZE = 1333164487
out = {}
def curl(args):
    return subprocess.run(['curl', '-s', '-m', '60'] + args, capture_output=True, text=True).stdout
# clock offset: server Date (1 s resolution) vs local clock around the request
lo, hi, samples = -1e9, 1e9, []
for i in range(30):
    t0 = time.time()
    h = curl(['-I', URL])
    t1 = time.time()
    d = [l for l in h.splitlines() if l.lower().startswith('date:')][-1].split(':', 1)[1].strip()
    D = email.utils.parsedate_to_datetime(d).timestamp()
    lo, hi = max(lo, D - t1), min(hi, D + 1 - t0)
    samples.append((t0, t1, D))
    time.sleep(0.37)
out['clock_offset_bounds_s'] = [round(lo, 3), round(hi, 3)]  # server minus local
h = curl(['-I', '-H', 'x-amz-checksum-mode: ENABLED', URL])
out['head_checksum_headers'] = [l for l in h.splitlines() if 'checksum' in l.lower() or l.lower().startswith(('last-modified', 'etag'))]
# ranged GETs: TTFB and total per size
random.seed(36)
res = {}
for size, n in ((16 << 10, 25), (1 << 20, 25), (8 << 20, 5)):
    ts = []
    for _ in range(n):
        off = random.randrange(0, SIZE - size)
        w = curl(['-o', '/dev/null', '-r', f'{off}-{off+size-1}', '-w', '%{http_code} %{time_appconnect} %{time_starttransfer} %{time_total} %{size_download}', URL]).split()
        ts.append(dict(code=w[0], connect=float(w[1]), ttfb=float(w[2]), total=float(w[3]), bytes=int(w[4])))
    res[size] = ts
out['range_gets'] = {str(k): v for k, v in res.items()}
json.dump(out, open(sys.argv[1], 'w'), indent=1)
def pct(v, p): v = sorted(v); return v[min(len(v) - 1, int(p * len(v)))]
print('clock offset (server-local) within', out['clock_offset_bounds_s'])
print('\n'.join(out['head_checksum_headers']))
for k, v in res.items():
    tt = [x['ttfb'] - x['connect'] for x in v]
    print(k, 'codes', set(x['code'] for x in v), 'ttfb-after-tls p50 %.3f p95 %.3f' % (pct(tt, .5), pct(tt, .95)), 'total p50 %.3f' % pct([x['total'] for x in v], .5), 'bytes ok', all(x['bytes'] == k for x in v))
