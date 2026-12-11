"""Replay sampling from native logical/encoded record lengths; no payload dependency."""
import bisect
import csv
import math
import random
import re
import statistics
import sys
from pathlib import Path
CAP = 128*1024
TRIALS = 512
ORDER = (0,8,4,12,2,10,6,14,1,9,5,13,3,11,7,15)
LANES = (('stock-soft',CAP),('stock-hard',CAP),('size-fixed',CAP),('stock-hard',2*CAP),('size-fixed',2*CAP),('stock-hard',8*CAP),('size-fixed',8*CAP))

def cdf(rows):
    out = []
    for i in rows:
        out.append(i + (out[-1] if out else 0))
    return out

def layout(sizes, cap):
    bins = {}
    for i, n in enumerate(sizes):
        bins.setdefault(bisect.bisect_left((4096,16384,65536), n), []).append(i)
    bs = []
    for ids in bins.values():
        ends = cdf(sizes[i] for i in ids)
        bs.append((ids,ends,max(sizes[i] for i in ids)))
    # Worst-case cost reserved before drawing, so draws never stop on sample size.
    q = [1] * len(bs)
    left = cap - sum(b[2] for b in bs)
    if left < 0:
        return bs, None
    while True:
        options = [i for i,b in enumerate(bs) if b[2] <= left and q[i] < 32]
        if not options:
            return bs, q
        i = max(options, key=lambda j: bs[j][1][-1]**2/(q[j]*(q[j]+1)*bs[j][2]))
        q[i] += 1
        left -= bs[i][2]

def draw(mode, cap, sizes, saved, ends, bs, q, seed):
    r = random.Random(seed)
    used = set()
    read = 0
    est = 0.
    if mode.startswith('stock'):
        fs = []
        for k in ORDER:
            lo, hi = k*ends[-1]//16, (k+1)*ends[-1]//16
            i = bisect.bisect_right(ends, lo+r.randrange(max(1,hi-lo)))
            if i not in used:
                if read >= cap or read+sizes[i] > (cap if mode=='stock-hard' else 4*1024**2):
                    break
                read += sizes[i]
                used.add(i)
            fs.append(saved[i]/sizes[i])
        if not fs:
            return None
        est = statistics.mean(fs)*ends[-1]
    else:
        if q is None:
            return None
        for (ids, b, _), k in zip(bs,q):
            fs = []
            for _ in range(k):
                i = ids[bisect.bisect_right(b,r.randrange(b[-1]))]
                if i not in used:
                    read += sizes[i]
                used.add(i)
                fs.append(saved[i]/sizes[i])
            est += statistics.mean(fs)*b[-1]
        assert read <= cap
    return est, read, sum(saved[i] for i in used)

def exact_credit(sizes, saved, cap):
    for reverse in (False,True):
        read = credit = 0
        for i in sorted(range(len(sizes)),key=lambda j:sizes[j],reverse=reverse):
            if read+sizes[i] <= cap:
                read += sizes[i]
                credit += saved[i]
        yield read,credit

def p(a,q):
    return sorted(a)[int(q*(len(a)-1))]

def main(root):
    rec = re.compile(r'mixed=(\w+).*?noise=(\d+).*?pruned=(\w+).*?worst=(\d+) actual=(\d+) blocks=(\d+) full_saving=(\d+)')
    acc = {f'{m}-{c//1024}KiB':[] for m,c in LANES}
    for mix,noise,pr,worst,actual,blocks,exact in rec.findall((root/'focused.log').read_text()):
        worst,actual,blocks,exact = map(int,(worst,actual,blocks,exact))
        f = root/f'm{mix}-n{noise}-p{pr}.csv'
        rows = [(int(row['logical']),int(row['saved'])) for row in csv.DictReader(f.open())]
        size,saved = list(zip(*rows))
        assert sum(saved)==exact
        assert worst-exact-actual==28*len(rows), 'native V1/V2 framing relationship'
        ends = cdf(size)
        print(f'{f.stem} records={len(rows)} sizes={min(size)}..{max(size)} raw={worst} actual={actual} blocks={blocks} exact_saving={exact} framing_delta={worst-exact-actual}')
        # Only the native exact-length control can establish the framing
        # relationship for these exact fixtures; these are not production reservations.
        for cap in (CAP,4*1024**2):
            cs = list(exact_credit(size,saved,cap))
            print(f' exact_credit cap={cap} ascending={cs[0]} descending={cs[1]} top_oracle={min(cap,exact)}')
        seed0 = 1779033703
        for m,cap in LANES:
            name = f'{m}-{cap//1024}KiB'
            bs,q = layout(size,cap)
            if q and m=='size-fixed':
                w = [b[1][-1]/ends[-1] for b in bs]
                half = math.sqrt(math.log(100)*sum(a*a/b for a,b in zip(w,q))/2)
                print(f' {name} quotas={q} one-sided 99% Hoeffding radius={100*half:.2f} percentage points of logical bytes')
            vals = [draw(m,cap,size,saved,ends,bs,q,seed0+j) for j in range(TRIALS)]
            got = [v for v in vals if v is not None]
            if not got:
                print(f' {name} abstain={TRIALS}/{TRIALS}')
                continue
            # Assess sampler errors relative to exact output file length, with
            # measured worst bound and without an assumed filesystem rounding.
            errors = [(worst-v[0]-actual)/actual*100 for v in got]
            abs_errors = [abs(e) for e in errors]
            read = [v[1] for v in got]
            credit = [v[2] for v in got]
            acc[name].append((errors,TRIALS-len(got),read,credit))
            print(f' {name} abstain={TRIALS-len(got)} error_p01/10/50/90={p(errors,.01):+.2f}/{p(errors,.10):+.2f}/{p(errors,.50):+.2f}/{p(errors,.90):+.2f}% median_abs={p(abs_errors,.50):.2f}% median_read={p(read,.50)} max_read={max(read)} min_error={min(errors):+.2f}% median_direct_credit={p(credit,.50)}')
    assert len(rec.findall((root/'focused.log').read_text())) == 12, 'incomplete native receipt'
    for m,g in acc.items():
        es = [e for a,_,_,_ in g for e in a]
        if es:
            print(f'pool {m} accepted={len(es)}/{12*TRIALS} median_abs={p(list(map(abs,es)),.50):.2f}% p01={p(es,.01):+.2f}% worst={min(es):+.2f}% <=-20%={sum(e<=-20 for e in es)}/{len(es)}')
if __name__=='__main__':
    main(Path(sys.argv[1]))
