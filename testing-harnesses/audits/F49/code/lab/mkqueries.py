"""F49: client-side block directories and the frozen selective query mix for the native read path.
For each ingest stream: blocks of B raw bytes on record boundaries with min/max time and series
membership (the sidecar a producer keeps); each query lists the coalesced byte ranges of the blocks
it must read. Writes the query JSON and a directory-size report. Research harness only."""
import sys, os, json, random, zlib
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import records

LOGNAMES = {'apache': 'Apache', 'hdfs': 'HDFS', 'hadoop': 'Hadoop', 'linux': 'Linux', 'openssh': 'OpenSSH', 'spark': 'Spark',
            'zookeeper': 'Zookeeper', 'bgl': 'BGL', 'android': 'Android', 'hpc': 'HPC', 'healthapp': 'HealthApp', 'mac': 'Mac',
            'openstack': 'OpenStack', 'proxifier': 'Proxifier', 'thunderbird': 'Thunderbird', 'windows': 'Windows'}

def recs_for(name, path):
    if name in LOGNAMES:
        return records.load_loghub(LOGNAMES[name])
    if name.startswith('nab-'):
        fam = os.path.basename(path)[4:-4]
        return records.load_nab_family(fam)
    return records.load_access(path)

def main(spec, B, outp):
    qs, rep = [], []
    for st in json.load(open(spec)):
        recs = recs_for(st['name'], st['file'])
        assert b''.join(r[2] for r in recs) == open(st['file'], 'rb').read(), st['name']
        blocks, off, cur = [], 0, None
        for t, s, line in recs:
            if cur is None:
                cur = dict(start=off, end=off, lo=t, hi=t, ser=set())
            cur['end'] += len(line); cur['lo'] = min(cur['lo'], t); cur['hi'] = max(cur['hi'], t); cur['ser'].add(s)
            off += len(line)
            if cur['end'] - cur['start'] >= B:
                blocks.append(cur); cur = None
        if cur:
            blocks.append(cur)
        sids = {}
        for r in recs:
            sids.setdefault(r[1], len(sids))
        dirbytes = len(zlib.compress(json.dumps([[b['start'], b['end'], b['lo'], b['hi'], sorted(sids[x] for x in b['ser'])] for b in blocks]).encode(), 9))
        rep.append(dict(stream=st['name'], blocks=len(blocks), directory_bytes=dirbytes, logical=off))
        ts = sorted(r[0] for r in recs)
        span_lo, span_hi = ts[0], ts[-1] + 1
        rnd = random.Random(4900 + len(recs))
        cnt = {}
        for r in recs:
            cnt[r[1]] = cnt.get(r[1], 0) + 1
        series_by_count = sorted(sids, key=lambda x: -cnt[x])
        mix = []
        for _ in range(8):
            a = ts[rnd.randrange(len(ts))]; mix.append(('time1pct', a, a + 0.01 * (span_hi - span_lo), None))
            a = ts[rnd.randrange(len(ts))]; mix.append(('time10pct', a, a + 0.10 * (span_hi - span_lo), None))
            mix.append(('series', span_lo, span_hi, rnd.choice(series_by_count)))
            a = ts[rnd.randrange(len(ts))]; mix.append(('series10pct', a, a + 0.10 * (span_hi - span_lo), rnd.choice(series_by_count)))
        for kind, lo, hi, s in mix:
            pick = [b for b in blocks if not (b['hi'] < lo or b['lo'] >= hi) and (s is None or s in b['ser'])]
            ranges = []
            for b in pick:
                if ranges and ranges[-1][1] == b['start']:
                    ranges[-1][1] = b['end']
                else:
                    ranges.append([b['start'], b['end']])
            qs.append(dict(stream=st['name'], kind=kind, ranges=ranges))
    json.dump(qs, open(outp, 'w'))
    json.dump(rep, open(outp + '.dir.json', 'w'), indent=0)
    print(outp, len(qs), 'queries;', sum(r['directory_bytes'] for r in rep), 'directory bytes')

if __name__ == '__main__':
    main(sys.argv[1], int(sys.argv[2]), sys.argv[3])
