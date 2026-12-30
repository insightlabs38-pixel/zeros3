"""Exact nominal time-series per-record index planning; no leap-second model."""
import pathlib,sys,json,datetime,fractions,hashlib,collections,struct,random
F=fractions.Fraction
EPOCH=datetime.date(1970,1,1).toordinal()
def start_ns(r):
    if r['second']==60 or r['year']<1 or r['year']>9999:return None
    d=datetime.date(r['year'],1,1).toordinal()+r['doy']-1
    return ((d-EPOCH)*86400+r['hour']*3600+r['minute']*60+r['second'])*1000000000+r['nanos']
def period(r):
    # Original IEEE754 bits, not normalized JSON or rounded display string.
    rate=struct.unpack('<d',bytes.fromhex(r['rateBits']))[0]
    if rate==0 or not r['samples'] or r['encoding']==0:return None
    return F(1000000000,1)/F.from_float(rate) if rate>0 else -F.from_float(rate)*1000000000
def ceil(x):return -((-x.numerator)//x.denominator)
def selection(r,lo,hi):
    t=start_ns(r);p=period(r)
    if t is None or p is None:return None
    start=max(0,min(r['samples'],ceil(F(lo-t)/p)))
    end=max(0,min(r['samples'],ceil(F(hi-t)/p)))
    return (start,end) if start<end else None
def main():
    files=json.loads(pathlib.Path(sys.argv[1]).read_text())['rows'];rows=[];results=[]
    # Distinct file membership is kept; same source SID and timestamp can be
    # separate publication/record identities, never silently deduplicated.
    for f in files:
        for j,r in enumerate(f['records']):
            t=start_ns(r);p=period(r)
            if t is None or p is None:continue
            rows.append((f['file'],j,r,t,p))
    groups=collections.defaultdict(list)
    for row in rows:groups[row[2]['sid']].append(row)
    queries=[];rng=random.Random(4331)
    for sid,group in sorted(groups.items()):
        low=min(r[3] for r in group);high=max(r[3]+ceil(r[4]*(r[2]['samples']-1))+1 for r in group)
        queries.append((sid,low,high,'whole'))
        for f,j,r,t,p in group:
            end=t+ceil(p*(r['samples']-1))+1
            queries.extend([(sid,t,t+1,'start'),(sid,end-1,end,'last'),(sid,t-1,t,'before'),(sid,end,end+1,'after')])
            if r['samples']>2:
                mid=t+ceil(p*(r['samples']//2));queries.append((sid,mid,mid+max(1,ceil(p*3)),'interior'))
        for _ in range(8):
            lo=rng.randrange(low,high+1);queries.append((sid,lo,lo+rng.randrange(1,max(2,(high-low)//100+2)),'random'))
    # Group-sorted nominal envelopes permit record rejection before sample
    # selection. Exact control scans every sample; no decoded body required.
    for sid,lo,hi,kind in queries:
        got=[];want=[];probed=0
        for f,j,r,t,p in sorted(groups[sid],key=lambda v:(v[3],v[0],v[1])):
            end=F(t)+p*(r['samples']-1)
            if t<hi and end>=lo:
                probed+=1
                sel=selection(r,lo,hi)
                if sel:got.append([f,j,*sel])
            control=[i for i in range(r['samples']) if lo<=F(t)+p*i<hi]
            if control:want.append([f,j,control[0],control[-1]+1])
        assert got==want,(sid,lo,hi,got,want)
        results.append(dict(sid=sid,lo=str(lo),hi=str(hi),kind=kind,records=got,probed=probed))
    print(json.dumps(dict(physicalRecords=sum(len(f['records']) for f in files),nominalRecords=len(rows),opaqueRecords=sum(len(f['records']) for f in files)-len(rows),series=len(groups),queries=len(results),selectedRecordRanges=sum(len(q['records']) for q in results),selectedSamples=sum(e[3]-e[2] for q in results for e in q['records']),results=results),separators=(',',':')))
if __name__=='__main__':main()
