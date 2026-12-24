#!/usr/bin/env python3
"""econ.py EVENTS LIFE [PRICES.json]: what keeping a protected store's domains costs, replayed over the measured lifetimes
of an F57 lab run (code/zeros3_f57lab_test.go.txt). A MODEL over measured engine events: the files, sizes, births and
deaths are the engine's; prices, minimum durations and fees are versioned assumptions (code/prices.json).

Layout of the lab run: 6 domains, sets k<=4, m=2, domains 0-3 warm, 4-5 cold. Every arm survives the store and any two
of the six domains (the same promise):
  W6      all six domains warm (the baseline: what the six domains cost if none is cheap).
  H-pin   4 warm + 2 cold as the pin writes them; the online check reads every set file every 21 days, cold ones too.
  H-cold  the same files; cold domains read only for repair and checked by `protect check` once per cold_check_days.
  G-T     settle gate T days (not built): a pack's set lives over the 4 warm domains (k<=2, m=2) until the pack is T days
          old, then over all six as in the pin; metadata generations stay on the warm domains. Cold checked as H-cold.
Geometry is the engine's rule (protectConfig.geom, domain mode), recomputed for the warm-only sets from the pack sizes."""
import json, sys, collections, math

PAGE, FIXED, TAIL, SLICE = 4096, 64, 12, 16384
def up(v): return (v + PAGE - 1) // PAGE * PAGE
def collen(size, k): return ((size + k - 1) // k + PAGE - 1) // PAGE * PAGE
def colbytes(size, k, j):
    if j >= k: j = 0
    return max(0, min(collen(size, k), size - j * collen(size, k)))
def nslices(size, k, j): return (colbytes(size, k, j) + SLICE - 1) // SLICE
def files(size, k, m):
    """allocated bytes of each domain file of a set (protGeom.allocated, domain mode)"""
    out = []
    for j in range(k + m):
        cb = colbytes(size, k, j)
        if cb > 0:
            meta = FIXED + (k + m + nslices(size, k, j) + 1) * 32
            out.append(up(2 * meta + cb + TAIL))
    return out
def geom(size, K, m):
    best = (1, sum(files(size, 1, m)))
    for k in range(2, K + 1):
        a = sum(files(size, k, m))
        if a < best[1]: best = (k, a)
    return best[0]

def load(evpath, lifepath):
    rows = [json.loads(l) for l in open(lifepath)]
    end, start = rows[-1]['t'], rows[0]['t']
    born, life = {}, []
    for l in open(evpath):
        e = json.loads(l); key = (e['dom'], e['path'])
        if e['ev'] == 'born':
            if key in born: life.append((key, born[key][0], e['t'], born[key][1]))
            born[key] = (e['t'], e['bytes'])
        else:
            b = born.pop(key); life.append((key, b[0], e['t'], b[1]))
    for key, (t, n) in born.items(): life.append((key, t, end, n))
    return life, start, end

def billed(n, days, c):
    """byte-days a class bills for a file of n allocated bytes kept days"""
    return (max(n, c.get('min_object', 0)) + c.get('object_overhead', 0)) * max(days, c.get('min_days', 0))

def cost(life, start, end, arm, P, T=0, cold_doms=(4, 5)):
    w, c = P['warm'], P['cold']
    tot = collections.Counter()
    def keep(cls, n, days, check_every):
        pr = P[cls]
        b = billed(n, days, pr)
        tot[cls + '_store'] += b / 1e9 / 30 * pr['gb_month']
        tot[cls + '_warm_overhead'] += pr.get('warm_overhead', 0) * days / 1e9 / 30 * P['warm']['gb_month']
        tot[cls + '_puts'] += pr['put_per_1k'] / 1000
        if check_every:
            tot[cls + '_check'] += n * days / check_every / 1e9 * pr['read_gb']
    packs = {k[1].split('/')[-1][:64]: (t0, t1, n) for k, t0, t1, n in life if k[0] == -1}
    for (dom, path), t0, t1, n in life:
        if dom < 0: continue
        days = (t1 - t0) / 86400
        cold = dom in cold_doms
        is_meta = '/meta/' in path or path.endswith('.zpg')
        if arm == 'W6':
            keep('warm', n, days, 21)
        elif arm in ('H-pin', 'H-cold'):
            if cold: keep('cold', n, days, 21 if arm == 'H-pin' else P['cold_check_days'])
            else: keep('warm', n, days, 21)
        elif arm == 'H2':  # patches 0001+0002: H-cold, generations on the warm domains (meta_factor: measured, layout.py)
            if is_meta:
                if not cold: keep('warm', n * (P['meta_factor'] if '/meta/' in path else 1), days, 21)
            elif cold: keep('cold', n, days, P['cold_check_days'])
            else: keep('warm', n, days, 21)
        elif arm.startswith('G'):
            if is_meta:  # generations only on the four warm domains: what the six hold, carried by four (k <= 2)
                if not cold: keep('warm', n * (6 / 4 if not path.endswith('.zpg') else 1), days, 21)
                continue
            continue
    if arm.startswith('G'):
        setted = {path.split('/')[-1][:64] for (dom, path), *_ in life if dom >= 0 and path.endswith('.zps') and '/meta/' not in path}
        for pid, (pt0, pt1, size) in packs.items():
            if pid not in setted: continue
            young_end = min(pt1, pt0 + T * 86400)
            for fb in files(size, geom(size, 2, 2), 2):
                keep('warm', fb, (young_end - pt0) / 86400, 21)
            if pt1 > pt0 + T * 86400:
                ko = geom(size, 4, 2)
                fs = files(size, ko, 2)
                ncold = 2 if len(fs) == 6 else (1 if ko == 1 else round(len(fs) / 3))
                for i, fb in enumerate(fs):  # placement as the pin's: a third of the columns in the two cold domains
                    if i >= len(fs) - ncold: keep('cold', fb, (pt1 - pt0) / 86400 - T, P['cold_check_days'])
                    else: keep('warm', fb, (pt1 - pt0) / 86400 - T, 21)
    return tot

def billed_ratio(life, cold_doms, c):
    """billed byte-days over lived byte-days of the cold domains' files, by kind"""
    out = collections.defaultdict(lambda: [0.0, 0.0])
    for (dom, path), t0, t1, n in life:
        if dom not in cold_doms: continue
        kd = 'genroot' if path.endswith('.zpg') else ('meta' if '/meta/' in path else 'packset')
        d = (t1 - t0) / 86400
        for k in (kd, 'all'):
            out[k][0] += billed(n, d, c); out[k][1] += n * d
    return {k: v[0] / v[1] for k, v in out.items() if v[1]}

def main():
    life, start, end = load(sys.argv[1], sys.argv[2])
    prices = json.load(open(sys.argv[3] if len(sys.argv) > 3 and sys.argv[3].endswith('.json') else __file__.rsplit('/', 1)[0] + '/prices.json'))
    final = sum(n for (dom, p), t0, t1, n in life if dom == -1 and t1 == end) / 1e9
    gbm = sum(n * (t1 - t0) for (dom, p), t0, t1, n in life if dom == -1) / 86400 / 30 / 1e9
    print(f"store packs: {gbm*1000:.2f} MB-months over {(end-start)/86400:.0f} days, {final*1000:.2f} MB at the end")
    for cname in ('r2-ia', 's3-gir', 's3-gda'):
        r = billed_ratio(life, (4, 5), prices['classes'][cname])
        print(f"  billed/lived byte-days in the cold domains as {cname}: " + ", ".join(f"{k} {v:.2f}" for k, v in sorted(r.items())))
    for name, P in prices['scenarios'].items():
        P = {**P, 'warm': prices['classes'][P['warm']], 'cold': prices['classes'][P['cold']]}
        res = {}
        P['meta_factor'] = float(dict(a.split('=') for a in sys.argv if a.startswith('meta_factor=')).get('meta_factor', 1.9))
        for arm, T in (('W6', 0), ('H-pin', 0), ('H-cold', 0), ('H2', 0), ('G30', 30), ('G90', 90), ('G180', 180)):
            c = cost(life, start, end, arm, P, T)
            res[arm] = (sum(v for k, v in c.items() if not k.endswith('_puts')), c['warm_puts'] + c['cold_puts'],
                        round((c['warm_puts'] / P['warm']['put_per_1k'] + c['cold_puts'] / P['cold']['put_per_1k']) * 1000))
        b = res['W6'][0]
        print(f"{name:7s} storage+checks vs W6: " + "  ".join(f"{a} {v[0]/b:.2f}" for a, v in res.items()) +
              "   | files written per MB-month: " + " ".join(f"{a} {v[2]/(gbm*1000):.0f}" for a, v in res.items()))
        if '-v' in sys.argv:
            for a in ('H-pin', 'H-cold', 'H2', 'G90'):
                print('    ', a, {k: round(v / b, 3) for k, v in cost(life, start, end, a, P, 90).items() if v})

if __name__ == '__main__': main()
