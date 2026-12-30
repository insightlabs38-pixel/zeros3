"""Exact nominal source interval index with overlapping records, physical order."""
import pathlib,sys,json,collections,bisect,random,importlib.util,hashlib
root=pathlib.Path(__file__).parents[1];spec=importlib.util.spec_from_file_location('nom',root/'4331/reference.py');nom=importlib.util.module_from_spec(spec);spec.loader.exec_module(nom)
F=nom.F
def row(f,j,r,i,shift=0):
    t=nom.start_ns(r);p=nom.period(r)
    if t is None or p is None:return None
    t+=shift;return (t,F(t)+p*(r['samples']-1),i,f,j,r,p,shift)
def index(rows):
    rows=sorted(rows,key=lambda r:(r[0],r[2]));starts=[r[0] for r in rows];prefix=[];mx=None
    for r in rows:
        mx=r[1] if mx is None else max(mx,r[1]);prefix.append(mx)
    # Each node covers a sorted contiguous ordinal span. Keep exact maximum
    # last-sample time, not an integer-rounded bound.
    def tree(lo,hi):
        if lo>=hi:return None
        if hi-lo==1:return (lo,hi,rows[lo][1],None,None)
        mid=(lo+hi)//2;a=tree(lo,mid);b=tree(mid,hi)
        return (lo,hi,max(a[2],b[2]),a,b)
    return rows,starts,prefix,tree(0,len(rows))
def selected(r,lo,hi):
    t,p=r[0],r[6];n=r[5]['samples'];a=max(0,min(n,nom.ceil(F(lo-t)/p)));b=max(0,min(n,nom.ceil(F(hi-t)/p)))
    return (r[2],a,b) if a<b else None
def query(idx,lo,hi):
    rows,starts,prefix,node=idx
    lin=[];scan=[]
    for r in rows:
        if r[0]<hi and r[1]>=lo:
            result=selected(r,lo,hi)
            if result:lin.append(result)
    upper=bisect.bisect_left(starts,hi);lower=bisect.bisect_left(prefix,lo,0,upper)
    for r in rows[lower:upper]:
        if r[1]>=lo:
            s=selected(r,lo,hi)
            if s:scan.append(s)
    out=[];nodes=leaves=0
    def walk(t):
        nonlocal nodes,leaves
        if t is None:return
        nodes+=1;a,b,m,l,r=t
        if a>=upper or m<lo:return
        if b-a==1:
            leaves+=1;s=selected(rows[a],lo,hi)
            if s:out.append(s)
            return
        walk(l);walk(r)
    walk(node)
    assert sorted(lin)==sorted(scan)==sorted(out)
    return sorted(out),len(rows),upper-lower,nodes,leaves
def main():
    physical=json.loads(pathlib.Path(sys.argv[1]).read_text());queries=json.loads(pathlib.Path(sys.argv[2]).read_text())
    groups=collections.defaultdict(list);ord=0
    for f in physical['rows']:
        for j,r in enumerate(f['records']):
            a=row(f['file'],j,r,ord);ord+=1
            if a is not None:groups[r['sid']].append(a)
    indexes={k:index(v) for k,v in groups.items()};real=[]
    for q in queries['results']:
        out,linear,prefix,nodes,leaves=query(indexes[q['sid']],int(q['lo']),int(q['hi']))
        expected=sorted((r[2],a,b) for f,j,a,b in q['records'] for r in groups[q['sid']] if r[3]==f and r[4]==j)
        assert out==expected
        real.append((len(out),linear,prefix,nodes,leaves))
    # Controlled scale: repeat genuine observed record geometry, not waveform
    # data, with explicit deterministic temporal shifts and stable identity.
    template=max(groups.values(),key=len);t0=min(r[0] for r in template);span=max(nom.ceil(r[1]-t0) for r in template)+1
    large=[]
    for k in range(800):
        shift=k*(span+1000000000)
        for f,j,r,i0 in [(r[3],r[4],r[5],r[2]) for r in template]:
            large.append(row(f,j,r,len(large),shift))
    ordinary=index(large);rng=random.Random(4346);sample=[];queryList=[]
    for trial in range(96):
        k=rng.randrange(len(large));r=large[k];lo=r[0]+rng.randrange(0,max(1,nom.ceil(r[1]-r[0])+1));hi=lo+1000000000
        out,linear,prefix,nodes,leaves=query(ordinary,lo,hi);sample.append((len(out),linear,prefix,nodes,leaves));queryList.append((lo,hi))
    # Independent adversarial geometry (not claimed original data): add five
    # two-sample low-rate records whose nominal spans cover distant groups.
    # These are sparse time-series intervals, not artificial per-sample data.
    stressed=list(large);start=min(r[0] for r in large);finish=max(r[1] for r in large)
    for i in range(5):
        t=start+i;period=(finish-t)*F(10-i,10)+1
        descriptor=dict(template[0][5]);descriptor['samples']=2
        stressed.append((t,F(t)+period,len(stressed),'controlled-overlap',i,descriptor,period,0))
    stressIndex=index(stressed);stress=[]
    for lo,hi in queryList:
        out,linear,prefix,nodes,leaves=query(stressIndex,lo,hi);stress.append((len(out),linear,prefix,nodes,leaves))
    def totals(rows):return dict(queries=len(rows),matches=sum(r[0] for r in rows),linear=sum(r[1] for r in rows),prefixCandidates=sum(r[2] for r in rows),treeNodes=sum(r[3] for r in rows),treeLeaves=sum(r[4] for r in rows))
    print(json.dumps(dict(real=totals(real),controlled=totals(sample),overlap=totals(stress),overlapRecords=len(stressed),controlledRecords=len(large),templateRecords=len(template)),separators=(',',':')))
if __name__=='__main__':main()
