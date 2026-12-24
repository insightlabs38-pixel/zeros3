"""DF177 lab. lab.py load SPEC | query SPEC OUT [RTT MBIT] | ingest SPEC OUT
SPEC lines: name|match|time|series|format|path. The reference is Python's own reading of the rule: no engine code."""
import sys, os, re, json, time, random, hashlib, subprocess, bisect, calendar, datetime, resource
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from s3 import S3
Z = os.environ.get('Z', './z3'); EP = 'http://127.0.0.1:9177'
def spec(p): return [dict(zip(('name', 'match', 'time', 'series', 'format', 'path'), l.rstrip('\n').split('|~|'))) for l in open(p) if l.strip()]
def rule(s):
    a = []
    for k in ('match', 'time', 'series'):
        if s[k]: a += ['-' + k, s[k]]
    return a + (['-time-format', s['format']] if s['format'] else [])
PY = {'Jan _2 15:04:05': '%b %d %H:%M:%S', '20060102': '%Y%m%d', '20060102-15:4:5:000': None}
def when(t, f):
    if f == 'unix': return int(float(t) * 1e6)
    if f == '20060102-15:4:5': t = t.split('-'); d = t[0]; h = t[1].split(':'); return calendar.timegm((int(d[:4]), int(d[4:6]), int(d[6:]), int(h[0]), int(h[1]), int(h[2]))) * 10**6
    if f in PY:
        # year 0 is Go's; any year will do here, as only the order and the text matter
        if '%Y' not in PY[f]: return calendar.timegm(time.strptime('2000 ' + t, '%Y ' + PY[f])) * 10**6
        return calendar.timegm(time.strptime(t, PY[f])) * 10**6
    t = t.replace(',', '.').replace(' ', 'T'); z = t.endswith('Z'); t = t[:-1] if z else t
    d = datetime.datetime.fromisoformat(t).replace(tzinfo=datetime.timezone.utc)
    return int(d.timestamp()) * 10**6 + d.microsecond
def lines(s):
    data = open(s['path'], 'rb').read(); data = data[:data.rfind(b'\n') + 1]
    rx = re.compile(s['match'].encode()) if s['match'] else None
    out, cur, memo = [], None, {}
    for l in data.split(b'\n')[:-1]:
        tx = None; ser = b''
        if rx:
            m = rx.search(l)
            if m and m.group('time') is not None: tx = m.group('time'); ser = (m.groupdict().get('series') or b'')
        else:
            o = json.loads(l)
            for k in s['time'].split('.'): o = o[k]
            tx = str(o).encode(); o = json.loads(l)
            for k in s['series'].split('.'): o = o.get(k) if isinstance(o, dict) else None
            ser = b'' if o is None else (o if isinstance(o, str) else json.dumps(o)).encode()
        if tx is not None:
            if tx not in memo:
                try: memo[tx] = when(tx.decode(), s['format'])
                except ValueError: memo[tx] = None
            if memo[tx] is not None: cur = (memo[tx], ser, tx.decode())
        out.append((cur, l + b'\n'))
    return data, out
def queries(s, recs, n):
    rnd = random.Random(1770 + len(recs)); dated = [c for c, _ in recs if c]
    ts = sorted(set((c[0], c[2]) for c in dated)); keys = [t for t, _ in ts]; span = keys[-1] - keys[0]
    allser = sorted(set(c[1] for c in dated)); qs = []
    def upto(t): i = bisect.bisect_left(keys, t); return ts[i] if i < len(ts) else None
    for i in range(n):
        for kind in ('time1pct', 'series', 'series10pct', 'absent'):
            c = rnd.choice(dated); lo = (c[0], c[2]); hi = None; ser = None
            if kind == 'time1pct': hi = upto(c[0] + span // 100 + 1)
            elif kind == 'series': lo = None; ser = rnd.choice(allser)
            elif kind == 'series10pct': hi = upto(c[0] + span // 10); ser = rnd.choice(allser)
            else: lo = None; ser = b'no-such-%d' % rnd.randrange(10**9)
            qs.append((kind, lo, hi, ser))
    return qs
def answer(recs, q):
    _, lo, hi, ser = q; h = hashlib.sha256(); n = 0
    for c, l in recs:
        if c and (lo is None or c[0] >= lo[0]) and (hi is None or c[0] < hi[0]) and (ser is None or c[1] == ser): h.update(l); n += len(l)
    return h.hexdigest(), n
def run(args, **kw):
    r0 = resource.getrusage(resource.RUSAGE_CHILDREN); t = time.time(); p = subprocess.run(args, capture_output=True, **kw); w = time.time() - t
    r1 = resource.getrusage(resource.RUSAGE_CHILDREN)
    return p, w, r1.ru_utime + r1.ru_stime - r0.ru_utime - r0.ru_stime
def qargs(q):
    a = []
    if q[1]: a += ['-from', q[1][1]]
    if q[2]: a += ['-to', q[2][1]]
    if q[3] is not None: a += ['-series', q[3]]
    return a
if __name__ == '__main__':
    cmd, sp = sys.argv[1], spec(sys.argv[2])
    if cmd == 'load':
        print(S3().req('PUT', '/s')[0])
        for s in sp:
            data, _ = open(s['path'], 'rb').read(), 0; data = data[:data.rfind(b'\n') + 1]
            p, w, cpu = run([Z, 'stream', 'append', '-endpoint', EP, *rule(s), '-', 's3://s/' + s['name']], input=data)
            print(s['name'], len(data), round(w, 2), round(cpu, 2), p.stdout.decode().strip(), p.stderr.decode().strip()); assert p.returncode == 0
    if cmd == 'query':
        link = sys.argv[4:]; ep = EP; relay = None
        if link: relay = subprocess.Popen(['./rel', '127.0.0.1:9178', '127.0.0.1:9177', *link, 'cnt']); time.sleep(.3); ep = 'http://127.0.0.1:9178'
        modes = os.environ.get('MODES', 'auto,raw,deflate,get').split(','); n = int(os.environ.get('N', '6')); bad = 0; out = open(sys.argv[3], 'a')
        try:
            for s in sp:
                data, recs = lines(s)
                qs = [(q, answer(recs, q)) for q in queries(s, recs, n)] + [(('export', None, None, None), (hashlib.sha256(data).hexdigest(), len(data)))]
                for i, (q, (want, size)) in enumerate(qs):
                    ms = modes[i % len(modes):] + modes[:i % len(modes)] + (['dense'] if q[0] == 'export' else [])
                    for m in ms:
                        if m == 'dense': # ordinary objects: one GET after the other
                            c = S3(ep[7:]); t = time.time(); cat = c.req('GET', '/s/' + s['name'] + '/catalog')[2]; b = b''; at = 0
                            for r in [json.loads(x) for x in cat.splitlines()[1:]]: b += c.req('GET', f"/s/{s['name']}/log/{r['segment']['base']:020d}")[2]
                            st, _, x = c.req('GET', f"/s/{s['name']}/log/{len(b):020d}"); b += x if st == 200 else b''
                            w = time.time() - t; got = hashlib.sha256(b).hexdigest(); d = dict(requests=c.n, data_bytes=c.down); cpu = 0
                        else:
                            p, w, cpu = run([Z, 'stream', 'read', '-stats', '-endpoint', ep, *([] if m == 'auto' else ['-wire', m]), *qargs(q), 's3://s/' + s['name']])
                            assert p.returncode == 0, (q, p.stderr); got = hashlib.sha256(p.stdout).hexdigest(); d = json.loads(p.stderr)
                        ok = got == want; bad += not ok
                        out.write(json.dumps(dict(d, stream=s['name'], size=len(data), kind=q[0], mode=m, link=' '.join(link), wall=round(w, 4), cpu=round(cpu, 4), answer=size, exact=ok)) + '\n')
                out.flush()
        finally:
            if relay: relay.kill()
        print('inexact answers:', bad)
