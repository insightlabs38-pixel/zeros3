#!/usr/bin/env python3
"""F36 cost model: price a lifecycle JSONL post hoc under each price scenario.

A step is one week. Storage is billed per object for its observed lifetime,
at least the class's minimum duration when the object was deleted, and at
least the minimum billable size. Requests and transfer come from the endpoint
counts of each step. Prices: see PRICES (sources in README).
"""
import json, sys, collections

WEEK_MONTHS = 7 / (365.25 / 12)
GB = 1e9
# s: $/GB-month; e: $/GB egress; r: $/GB retrieval; get/put: $ per request
# (LIST and POST priced as PUT, HEAD as GET, DELETE free); md: minimum
# duration in weeks; mo: minimum billable object bytes.
PRICES = {
    'S3std-region':   dict(s=0.023,  e=0.0,  r=0.0,  get=0.0004e-3, put=0.005e-3, md=0,         mo=0),
    'S3std-internet': dict(s=0.023,  e=0.09, r=0.0,  get=0.0004e-3, put=0.005e-3, md=0,         mo=0),
    'S3IA-region':    dict(s=0.0125, e=0.0,  r=0.01, get=0.001e-3,  put=0.01e-3,  md=30 / 7,    mo=128 << 10),
    'S3GIR-region':   dict(s=0.004,  e=0.0,  r=0.03, get=0.01e-3,   put=0.02e-3,  md=90 / 7,    mo=128 << 10),
    'S3GIR-internet': dict(s=0.004,  e=0.09, r=0.03, get=0.01e-3,   put=0.02e-3,  md=90 / 7,    mo=128 << 10),
    'R2std':          dict(s=0.0185, e=0.0,  r=0.0,  get=0.36e-6,   put=4.50e-6,  md=0,         mo=0),
    'R2IA':           dict(s=0.01,   e=0.0,  r=0.01, get=0.90e-6,   put=9.00e-6,  md=30 / 7,    mo=0),
    'B2':             dict(s=0.00695, e=0.0, r=0.0,  get=0.0,       put=0.0,      md=0,         mo=0),
}

def load(paths):
    runs = collections.defaultdict(list)
    reads = collections.defaultdict(list)
    for p in paths:
        for l in open(p):
            d = json.loads(l)
            k = (d['Tag'], d['Workload'], d['Seed'], d.get('Arm') or d['Policy'])
            (runs if 'Step' in d else reads)[k].append(d)
    for v in runs.values():
        v.sort(key=lambda d: d['Step'])
    return runs, reads

def price(steps, P, proof_weeks=0, tail=26):
    """Dollar cost of one run's lifecycle under prices P (dict)."""
    life = {}  # key -> [born, last, size]
    stor = req = xfer = proof = 0.0
    for d in steps:
        for o in d.get('Objs') or []:
            k = (o['K'], o['S'])
            if k not in life:
                life[k] = [d['Step'], d['Step'], o['S']]
            life[k][1] = d['Step']
        req += (d['Gets'] + d['Heads']) * P['get'] + (d['Puts'] + d['Lists'] + d['Posts']) * P['put']
        xfer += d['GetBytes'] / GB * (P['e'] + P['r'])
        if proof_weeks:
            b = d['RemoteBytes']
            proof += b / proof_weeks / GB * (P['e'] + P['r']) + (b / proof_weeks / (8 << 20) + d['RemoteObjects'] / proof_weeks) * P['get']
    last = steps[-1]['Step']
    for born, seen, size in life.values():
        weeks = seen - born + 1
        if seen < last:  # deleted: the minimum duration applies
            weeks = max(weeks, P['md'])
        stor += max(size, P['mo']) / GB * P['s'] * weeks * WEEK_MONTHS
    # The store outlives the run: its final remote bytes stay stored for
    # `tail` more weeks with no further activity (a censoring correction:
    # cleaning pays now and saves for longer than the run shows).
    tailc = sum(max(o['S'], P['mo']) for o in steps[-1].get('Objs') or []) / GB * P['s'] * tail * WEEK_MONTHS
    stor += tailc
    return dict(total=stor + req + xfer + proof, storage=stor, requests=req, transfer=xfer, proof=proof)

def summary(steps):
    s = collections.Counter()
    for d in steps:
        s['GBweeks'] += d['RemoteBytes'] / GB
        for f in ('Gets', 'GetBytes', 'Puts', 'PutBytes', 'Lists', 'Deletes', 'CleanedObjects', 'CleanSize', 'CleanLive', 'CPUms'):
            s[f] += d.get(f, 0)
        s['peak'] = max(s['peak'], d['RemoteBytes'] + d['PutBytes'])
    e = steps[-1]
    s['final'] = e['RemoteBytes']
    s['finalLive'] = e['RemoteLiveBytes']
    s['objs'] = e['RemoteObjects']
    s['logical'] = e['LogicalRetained']
    return s

if __name__ == '__main__':
    runs, _ = load(sys.argv[1:])
    for k in sorted(runs, key=str):
        sm = summary(runs[k])
        costs = {n: price(runs[k], P)['total'] for n, P in PRICES.items()}
        print(k, f"GBw={sm['GBweeks']:.3f} final={sm['final']/1e6:.1f}MB live={sm['finalLive']/max(sm['final'],1):.2f} get={sm['GetBytes']/1e6:.0f}MB clean={sm['CleanedObjects']}",
              ' '.join(f"{n}={v*1e3:.3f}" for n, v in costs.items()))

def cb_params(P, H=52):
    """The economic cleaner's parameters for prices P: everything in byte-weeks
    of storage. A cleaning reads its live bytes and reads the new object back
    (2 x K per live byte), issues about 3 GET-class and 2 PUT-class requests
    (R0), and forfeits what is left of the old object's minimum duration."""
    sw = P['s'] * WEEK_MONTHS / GB  # $ per byte-week
    return dict(policy='cb', k=(P['e'] + P['r']) / GB / sw, r0=(3 * P['get'] + 2 * P['put']) / sw, min_dur=P['md'], h=H)
