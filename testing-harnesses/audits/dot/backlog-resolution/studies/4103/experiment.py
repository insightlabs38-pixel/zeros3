import pathlib,sys,json,hashlib,collections,bisect,contextlib,io,importlib.util
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('gff4102',base/'4102/experiment.py');x=importlib.util.module_from_spec(spec);spec.loader.exec_module(x)
def bin_for(a,z):
 z-=1
 for k,s in [(4681,14),(585,17),(73,20),(9,23),(1,26)]:
  if a>>s==z>>s:return k+(a>>s)
 return 0
def main(root,src):
 root=pathlib.Path(root);buf=io.StringIO()
 with contextlib.redirect_stdout(buf):x.main(root,pathlib.Path(src))
 receipt=json.loads(buf.getvalue());assert receipt==json.load(open(base/'4102/out/result.json'))
 b=(root/'intervals.gtf.gz').read_bytes();idx=(root/'intervals.gtf.gz.tbi').read_bytes();data,blocks=x.bgzf(b);ib,_=x.bgzf(idx);index=x.tbi(ib);directory={p:(l,h)for p,z,l,h in blocks};directory[len(b)]=(len(data),len(data))
 def vo(v):
  at,z=v>>16,v&65535;l,h=directory[at];assert z<=h-l;return l+z
 refs={};boundaries=set();mono=0
 for c,(bins,linear)in index.items():
  bb={}
  for k,sp in bins.items():
   if k==37450:continue
   vals=sorted((vo(a),vo(z))for a,z in sp);merged=[]
   for a,z in vals:
    assert a<=z;boundaries.update((a,z))
    if merged and a<=merged[-1][1]:merged[-1][1]=max(merged[-1][1],z)
    else:merged.append([a,z])
   bb[k]=(merged,[a for a,z in merged])
  l=[vo(a)for a in linear];boundaries.update(l);ordered=all(a<=z for a,z in zip(l,l[1:]));mono+=ordered;refs[c]=(bb,l,ordered)
 rowCount=0;p=0;seen=set();cells=0;fastChecks=0;maxCells=0;promoted=0
 for row in data.splitlines(keepends=True):
  assert row.endswith(b'\n');end=p+len(row);seen.add(p)if p in boundaries else None;seen.add(end)if end in boundaries else None
  v=row[:-1].split(b'\t');assert len(v)==9;c=v[0];a,z=int(v[3])-1,int(v[4]);bins,linear,ordered=refs[c];smallest=bin_for(a,z);candidates=[k+(a>>s)for k,s in [(4681,14),(585,17),(73,20),(9,23),(1,26)]if a>>s==(z-1)>>s]+[0];covered=None
  for b in candidates:
   if b not in bins:continue
   sp,starts=bins[b];k=bisect.bisect_right(starts,p)-1
   if k>=0 and sp[k][0]<=p and sp[k][1]>=end:covered=b;break
  assert covered is not None,(c,a,z,p);promoted+=covered!=smallest
  l,r=a>>14,min((z-1)>>14,len(linear)-1);n=max(0,r-l+1);cells+=n;maxCells=max(maxCells,n)
  full=all(linear[i]<=p for i in range(l,r+1));fast=(linear[r]<=p if n and ordered else full);fastChecks+=(1 if n and ordered else n);assert full and fast==full
  p=end;rowCount+=1
 assert p==len(data) and rowCount==receipt['records'] and seen==boundaries
 print(json.dumps({'rows':rowCount,'references':len(refs),'monotoneLinearReferences':mono,'actualBoundaryOffsets':len(boundaries),'linearCellChecks':cells,'endpointOrFallbackChecks':fastChecks,'maxCellsPerRow':maxCells,'ancestorCoveredRows':promoted,'bgzfSHA':receipt['bgzfSHA'],'indexSHA':receipt['indexSHA']},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1],sys.argv[2])
