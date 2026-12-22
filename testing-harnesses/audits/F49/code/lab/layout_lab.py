"""F49 selective exact storage lab. For each authentic stream (records.py) build physical layouts,
store them for real (DEFLATE via zlib like the engine's pack records; directories serialized and
compressed for real), then answer a frozen query mix and check every answer against a scan of the
original records in original order; full restore must give the original bytes. Reports stored
bytes (frames + directory), fetched bytes, frame reads, decode CPU. Research harness only.

Layouts:
  whole      one DEFLATE body (the dense-restore reference)
  ordered    original order, frames of F raw bytes, directory (offset,len,count,first ordinal,min/max time, series ids)
  series     records grouped by declared series, frames of F, exact order kept by varint ordinal gaps in the frame
  hybrid     time windows of 8F raw bytes in original order x series groups (8 hash groups), ordinal gaps
  perseries  application-level: one ordered stream object per series plus a global ordinal per record (series + ordinal)
"""
import sys, os, zlib, struct, time, json, random, hashlib, bisect
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import records

def varint(v):
    o = bytearray()
    while v >= 128:
        o.append(v & 127 | 128); v >>= 7
    o.append(v); return bytes(o)

def getvar(b, p):
    x = s = 0
    while True:
        c = b[p]; p += 1; x |= (c & 127) << s
        if not c & 128:
            return x, p
        s += 7

class Layout:
    def __init__(self, name, recs, F, series_id):
        self.name, self.frames, self.F = name, [], F
        self.sid = series_id

    def add(self, idxs, recs, ordinals):
        # idxs: record indexes in this frame (in the frame's own order)
        lines = [recs[i][2] for i in idxs]
        body = bytearray()
        if ordinals:
            last = idxs[0]
            body += varint(len(idxs))
            for i in idxs[1:]:
                body += varint(i - last); last = i  # strictly increasing within a frame
        body += b''.join(lines)
        ts = [recs[i][0] for i in idxs]
        sids = sorted(set(self.sid[recs[i][1]] for i in idxs))
        self.frames.append(dict(first=idxs[0], n=len(idxs), lo=min(ts), hi=max(ts), sids=sids, ordinals=ordinals,
                                body=zlib.compress(bytes(body), 6), raw=len(body)))

    def directory(self):
        d = bytearray()
        off = 0
        for f in self.frames:
            d += varint(off) + varint(len(f['body'])) + varint(f['n']) + varint(f['first'])
            d += struct.pack('<dd', f['lo'], f['hi']) + varint(len(f['sids']))
            prev = 0
            for s in f['sids']:
                d += varint(s - prev); prev = s
            off += len(f['body'])
        return zlib.compress(bytes(d), 9)

    def decode(self, f, recs_out):
        b = zlib.decompress(f['body'])
        if f['ordinals']:
            n, p = getvar(b, 0)
            ords = [f['first']]
            for _ in range(n - 1):
                g, p = getvar(b, p); ords.append(ords[-1] + g)
        else:
            p, ords = 0, list(range(f['first'], f['first'] + f['n']))
        lines = b[p:].splitlines(keepends=True)
        assert len(lines) == f['n'] == len(ords)
        recs_out.extend(zip(ords, lines))

def build(kind, recs, F, sid, ngroups=8):
    L = Layout(kind, recs, F, sid)
    n = len(recs)
    if kind in ('whole', 'ordered'):
        cur, size = [], 0
        for i in range(n):
            cur.append(i); size += len(recs[i][2])
            if kind == 'ordered' and size >= F:
                L.add(cur, recs, False); cur, size = [], 0
        if cur:
            L.add(cur, recs, False)
    elif kind in ('series', 'perseries'):
        by = {}
        for i in range(n):
            by.setdefault(sid[recs[i][1]], []).append(i)
        for s in sorted(by):
            cur, size = [], 0
            for i in by[s]:
                cur.append(i); size += len(recs[i][2])
                if size >= F:
                    L.add(cur, recs, True); cur, size = [], 0
            if cur:
                L.add(cur, recs, True)
    elif kind == 'hybrid':
        win, size = [], 0
        def flush(win):
            groups = {}
            for i in win:
                groups.setdefault(sid[recs[i][1]] % ngroups, []).append(i)
            for g in sorted(groups):
                L.add(groups[g], recs, True)
        for i in range(n):
            win.append(i); size += len(recs[i][2])
            if size >= 8 * F:
                flush(win); win, size = [], 0
        if win:
            flush(win)
    return L

def query(L, dirbytes, recs, lo, hi, s):
    out, fetched, frames, runs, lastk = [], dirbytes, 0, 0, -2
    t0 = time.process_time()
    for k, f in enumerate(L.frames):
        if f['hi'] < lo or f['lo'] >= hi or (s is not None and s not in f['sids']):
            continue
        frames += 1; fetched += len(f['body'])
        if k != lastk + 1:
            runs += 1
        lastk = k
        got = []
        L.decode(f, got)
        for o, line in got:
            t, ser, _ = recs[o]
            if lo <= t < hi and (s is None or L.sid[ser] == s):
                out.append((o, line))
    out.sort()
    cpu = time.process_time() - t0
    return out, fetched, frames, runs, cpu

def run_stream(name, recs, F, kinds, seed, out):
    sid = {}
    for r in recs:
        sid.setdefault(r[1], len(sid))
    original = b''.join(r[2] for r in recs)
    ts = sorted(r[0] for r in recs)
    span_lo, span_hi = ts[0], ts[-1] + 1
    rnd = random.Random(seed)
    # frozen query mix: time windows (1% and 10% of the time span, by record quantiles so dense
    # regions are queried as often as sparse ones), one series full span, one series in a 10% window, full restore
    cnt = {}
    for r in recs:
        cnt[r[1]] = cnt.get(r[1], 0) + 1
    series_by_count = sorted(sid, key=lambda x: -cnt[x])
    qs = []
    for _ in range(8):
        a = ts[rnd.randrange(len(ts))]
        qs.append(('time1pct', a, a + 0.01 * (span_hi - span_lo), None))
        a = ts[rnd.randrange(len(ts))]
        qs.append(('time10pct', a, a + 0.10 * (span_hi - span_lo), None))
        sname = rnd.choice(series_by_count[:max(1, len(series_by_count))])
        qs.append(('series', span_lo, span_hi, sid[sname]))
        a = ts[rnd.randrange(len(ts))]
        qs.append(('series10pct', a, a + 0.10 * (span_hi - span_lo), sid[rnd.choice(series_by_count)]))
    # oracle answers by scanning original records in original order
    oracle = {}
    for q in qs:
        _, lo, hi, s = q
        oracle[q] = [(i, r[2]) for i, r in enumerate(recs) if lo <= r[0] < hi and (s is None or sid[r[1]] == s)]
    for kind in kinds:
        t0 = time.process_time()
        L = build(kind, recs, F, sid)
        build_cpu = time.process_time() - t0
        d = L.directory() if kind != 'whole' else b''
        stored = sum(len(f['body']) for f in L.frames) + len(d)
        # full restore, exact
        t0 = time.process_time()
        got = []
        for f in L.frames:
            L.decode(f, got)
        got.sort()
        restored = b''.join(l for _, l in got)
        restore_cpu = time.process_time() - t0
        exact = restored == original and [o for o, _ in got] == list(range(len(recs)))
        res = dict(stream=name, kind=kind, F=F, records=len(recs), logical=len(original), series=len(sid),
                   frames=len(L.frames), stored=stored, directory=len(d), build_cpu=round(build_cpu, 4),
                   restore_cpu=round(restore_cpu, 4), restore_exact=exact)
        agg = {}
        for q in qs:
            ans, fetched, frames, runs, cpu = query(L, len(d), recs, q[1], q[2], q[3])
            assert ans == oracle[q], (name, kind, q)
            a = agg.setdefault(q[0], [])
            a.append((fetched, frames, runs, cpu, sum(len(l) for _, l in ans)))
        for k, v in agg.items():
            v.sort()
            m = v[len(v) // 2]
            res['q_' + k + '_fetched_med'] = m[0]
            res['q_' + k + '_frames_med'] = m[1]
            res['q_' + k + '_runs_med'] = m[2]
            res['q_' + k + '_answer_med'] = m[4]
            res['q_' + k + '_fetched_sum'] = sum(x[0] for x in v)
            res['q_' + k + '_cpu_ms_sum'] = round(1000 * sum(x[3] for x in v), 2)
        out.write(json.dumps(res) + '\n'); out.flush()

if __name__ == '__main__' and sys.argv[1] != 'external':
    which = sys.argv[1]
    F = int(sys.argv[2])
    kinds = sys.argv[3].split(',')
    outp = sys.argv[4]
    with open(outp, 'a') as out:
        for name, recs in records.streams(which):
            run_stream(name, recs, F, kinds, 4900 + len(recs), out)

# ---- external comparators (research oracles only): zstd whole, Parquet ordered / series-sorted ----
def run_external(name, recs, F, seed, out, kinds):
    import io
    import zstandard
    import pyarrow as pa, pyarrow.parquet as pq
    sid = {}
    for r in recs:
        sid.setdefault(r[1], len(sid))
    original = b''.join(r[2] for r in recs)
    ts = sorted(r[0] for r in recs)
    span_lo, span_hi = ts[0], ts[-1] + 1
    rnd = random.Random(seed)
    cnt = {}
    for r in recs:
        cnt[r[1]] = cnt.get(r[1], 0) + 1
    series_by_count = sorted(sid, key=lambda x: -cnt[x])
    qs = []
    for _ in range(8):
        a = ts[rnd.randrange(len(ts))]
        qs.append(('time1pct', a, a + 0.01 * (span_hi - span_lo), None))
        a = ts[rnd.randrange(len(ts))]
        qs.append(('time10pct', a, a + 0.10 * (span_hi - span_lo), None))
        sname = rnd.choice(series_by_count[:max(1, len(series_by_count))])
        qs.append(('series', span_lo, span_hi, sid[sname]))
        a = ts[rnd.randrange(len(ts))]
        qs.append(('series10pct', a, a + 0.10 * (span_hi - span_lo), sid[rnd.choice(series_by_count)]))
    oracle = {q: [(i, r[2]) for i, r in enumerate(recs) if q[1] <= r[0] < q[2] and (q[3] is None or sid[r[1]] == q[3])] for q in qs}
    for kind in kinds:
        res = dict(stream=name, kind=kind, F=F, records=len(recs), logical=len(original), series=len(sid))
        if kind.startswith('zstd'):
            lvl = int(kind[4:])
            t0 = time.process_time()
            c = zstandard.ZstdCompressor(level=lvl).compress(original)
            res.update(stored=len(c), build_cpu=round(time.process_time() - t0, 4))
            t0 = time.process_time()
            res['restore_exact'] = zstandard.ZstdDecompressor().decompress(c) == original
            res['restore_cpu'] = round(time.process_time() - t0, 4)
            for q in qs:
                res['q_' + q[0] + '_fetched_med'] = len(c)
            out.write(json.dumps(res) + '\n'); out.flush()
            continue
        order = list(range(len(recs)))
        if kind in ('parquet-series', 'parquet-typed-series'):
            order.sort(key=lambda i: (sid[recs[i][1]], i))
        typed = kind.startswith('parquet-typed')
        if typed and not name.startswith('nab-'):
            continue

        # row groups of about 8F raw bytes (mature-format default-like granularity, scaled to these streams)
        avg = len(original) / max(1, len(recs))
        rg_rows = max(64, int(8 * F / avg))
        cols = {'ord': pa.array(order, pa.int64()), 't': pa.array([recs[i][0] for i in order], pa.float64()),
                'series': pa.array([sid[recs[i][1]] for i in order], pa.int32())}
        if typed:
            # declared schema: 'YYYY-mm-dd HH:MM:SS,series,value' -> typed time and series, value text kept exactly
            names = {v: k for k, v in sid.items()}
            vals = [recs[i][2].split(b',', 2)[2] for i in order]
            cols['value'] = pa.array(vals, pa.binary())
            def mkline(t, se, v):
                return (time.strftime('%Y-%m-%d %H:%M:%S', time.gmtime(t)) + ',' + names[se] + ',').encode() + v
        else:
            cols['line'] = pa.array([recs[i][2] for i in order], pa.binary())
            mkline = None
        tab = pa.table(cols)
        if typed:  # series names travel in the file's key-value metadata (a declared dictionary)
            tab = tab.replace_schema_metadata({b'series': json.dumps([names[k] for k in range(len(names))]).encode()})
        t0 = time.process_time()
        buf = io.BytesIO()
        pq.write_table(tab, buf, row_group_size=rg_rows, compression='zstd', write_statistics=True)
        data = buf.getvalue()
        res['build_cpu'] = round(time.process_time() - t0, 4)
        res['stored'] = len(data)
        pf = pq.ParquetFile(io.BytesIO(data))
        md = pf.metadata
        footer = len(data) - sum(md.row_group(i).column(j).total_compressed_size for i in range(md.num_row_groups) for j in range(md.num_columns))
        res['directory'] = footer
        res['frames'] = md.num_row_groups
        t0 = time.process_time()
        t_all = pf.read()
        def lines_of(tb):
            if typed:
                return [mkline(t, se, v) for t, se, v in zip(tb.column('t').to_pylist(), tb.column('series').to_pylist(), tb.column('value').to_pylist())]
            return tb.column('line').to_pylist()
        rows = sorted(zip(t_all.column('ord').to_pylist(), lines_of(t_all)))
        res['restore_exact'] = b''.join(l for _, l in rows) == original and [o for o, _ in rows] == list(range(len(recs)))
        res['restore_cpu'] = round(time.process_time() - t0, 4)
        def stat(i, col):
            st = md.row_group(i).column(col).statistics
            return st.min, st.max
        agg = {}
        for q in qs:
            _, lo, hi, s = q
            pick = []
            for i in range(md.num_row_groups):
                tmin, tmax = stat(i, 1)
                if tmax < lo or tmin >= hi:
                    continue
                if s is not None:
                    smin, smax = stat(i, 2)
                    if s < smin or s > smax:
                        continue
                pick.append(i)
            fetched = footer + sum(md.row_group(i).column(j).total_compressed_size for i in pick for j in range(md.num_columns))
            t0 = time.process_time()
            got = []
            if pick:
                tb = pf.read_row_groups(pick)
                for o, t, se, l in zip(tb.column('ord').to_pylist(), tb.column('t').to_pylist(), tb.column('series').to_pylist(), lines_of(tb)):
                    if lo <= t < hi and (s is None or se == s):
                        got.append((o, l))
            got.sort()
            cpu = time.process_time() - t0
            assert got == oracle[q], (name, kind, q)
            agg.setdefault(q[0], []).append((fetched, len(pick), cpu))
        for k, v in agg.items():
            v.sort()
            m = v[len(v) // 2]
            res['q_' + k + '_fetched_med'] = m[0]
            res['q_' + k + '_frames_med'] = m[1]
            res['q_' + k + '_fetched_sum'] = sum(x[0] for x in v)
            res['q_' + k + '_cpu_ms_sum'] = round(1000 * sum(x[2] for x in v), 2)
        out.write(json.dumps(res) + '\n'); out.flush()

def main_external():
    which, F, kinds, outp = sys.argv[2], int(sys.argv[3]), sys.argv[4].split(','), sys.argv[5]
    with open(outp, 'a') as out:
        for name, recs in records.streams(which):
            run_external(name, recs, F, 4900 + len(recs), out, kinds)

if __name__ == '__main__' and len(sys.argv) > 1 and sys.argv[1] == 'external':
    main_external()
