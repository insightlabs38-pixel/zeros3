"""Per-response byte accounting. Byte volumes and end-of-reader reservations
are not residency. 'over' adds per-window observations, not distinct loans."""
import sys
fields="bytes kept sparseSize parts dense eligible exact base cleared fresh replacement evicted output demand loans window used reserve covered unused over denied refused overlapBytes".split()
print('case requests readers pieces overlaps growths',*['KiB_'+x for x in fields])
r=None
for line in open(sys.argv[1]):
    if line.startswith('units '):
        assert r is None
        r={k:int(v) for k,v in (x.split('=') for x in line.split()[1:])}
    if line.startswith('case='):
        key=line.split()[0][5:]
        n=int(key.split('/')[-1])
        assert r and all(x>=0 for x in r.values()),key
        assert r['bytes']==r['kept']+r['dense']+r['sparseSize'],key
        assert r['dense']==r['eligible']+r['partial']+r['res']+r['reordered'],key
        assert r['exact']<=r['eligible'] and r['parts']<=r['sparseSize'],key
        assert r['output']==r['demand']+r['loans'] and r['window']>=r['used'],key
        assert r['fresh']+r['cleared']+r['replacement']==r['base']+r['output']+r['refused'],key
        print(key,n,r['readers'],r['pieces'],r['overlap'],r['grows'],*(f"{r[x]/(1024*n):.1f}" for x in fields))
        r=None
assert r is None
