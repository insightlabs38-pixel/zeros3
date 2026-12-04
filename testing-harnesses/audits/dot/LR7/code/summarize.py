import csv
import sys

with open(sys.argv[1]) as src:
    rows = list(csv.DictReader(line.removeprefix("RESULT,") for line in src if line.startswith("RESULT,")))
assert len(rows) == 192, len(rows)
primary = [r for r in rows if r['targetKiB'] == '512' and r['deadPct'] == '50']
get = lambda r, k: int(r[k])
fields = ['copyWire', 'victimRead', 'byteEpoch', 'peak', 'fanoutSum', 'newWire', 'packEpoch']

def pct(base, x):
    return (x / base - 1) * 100 if base else (0.0 if not x else None)

print("corpus\tprofile\tmode\t" + "\t".join(f"{f}_pct" for f in fields))
for a in primary:
    if a['mode'] != 'arrival':
        continue
    for v in primary:
        if v['corpus'] == a['corpus'] and v['profile'] == a['profile'] and v['mode'] != 'arrival':
            assert (v['graphSHA'], v['liveEpoch'], v['fanoutRoots']) == (a['graphSHA'], a['liveEpoch'], a['fanoutRoots'])
            vals = [pct(get(a,k), get(v,k)) for k in fields]
            print("\t".join([a['corpus'], a['profile'], v['mode']] + ['NA' if x is None else f"{x:+.2f}" for x in vals]))
