"""Actual field-source v3 nominal query index holdout."""
import pathlib,sys,json,random,importlib.util
root=pathlib.Path(__file__).parents[1]
spec=importlib.util.spec_from_file_location('idx',root/'4346/reference.py');m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m);nom=m.nom
data=json.loads(pathlib.Path(sys.argv[1]).read_text());rows=[];i=0
for f in data['rows']:
 for j,r in enumerate(f['records']):
    a=m.row(f['file'],j,r,i);assert a is not None;rows.append(a);i+=1
assert len(rows)==2486 and len({r[5]['sid'] for r in rows})==1
idx=m.index(rows);low=min(r[0] for r in rows);high=max(nom.ceil(r[1])+1 for r in rows);rng=random.Random(4359)
queries=[(low,high,'whole'),(low-1,low,'before'),(high,high+1,'after'),(low,low+1,'first'),(high-1,high,'last')]
for k in range(256):
    r=rows[rng.randrange(len(rows))];lo=r[0]+rng.randrange(0,max(1,nom.ceil(r[1]-r[0])+1));queries.append((lo,lo+1000000000,'one-second'))
    lo=rng.randrange(low,high);queries.append((lo,lo+60*1000000000,'one-minute'))
for k in range(32):
    r=rows[rng.randrange(len(rows))];t=nom.ceil(r[1]);queries.append((t-1,t+1,'boundary'))
results=[];totals=[0]*5
for lo,hi,name in queries:
    selected,linear,prefix,nodes,leaves=m.query(idx,lo,hi)
    # Exact independent per-sample enumeration on selected and neighboring
    # actual records for a deterministic boundary subset.
    if name in ('first','last','boundary'):
        exhaustive=[]
        for r in rows:
            if r[0]>=hi or r[1]<lo:continue
            a=[i for i in range(r[5]['samples']) if lo<=nom.F(r[0])+r[6]*i<hi]
            if a:exhaustive.append((r[2],a[0],a[-1]+1))
        assert sorted(exhaustive)==selected
    results.append(dict(lo=str(lo),hi=str(hi),kind=name,selected=selected,linear=linear,prefix=prefix,nodes=nodes,leaves=leaves))
    for i,n in enumerate((len(selected),linear,prefix,nodes,leaves)):totals[i]+=n
print(json.dumps(dict(queries=len(results),recordRanges=totals[0],linear=totals[1],prefixCandidates=totals[2],treeNodes=totals[3],treeLeaves=totals[4],selectedSamples=sum(y[2]-y[1] for q in results for y in q['selected']),results=results),separators=(',',':')))
