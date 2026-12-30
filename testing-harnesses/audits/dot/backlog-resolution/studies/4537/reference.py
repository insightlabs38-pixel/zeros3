"""Actual selected VLEN source coalescing across heap payloads; no device latency claim."""
import pathlib,sys,json,hashlib,collections
roots={4529:pathlib.Path(sys.argv[1]),4532:pathlib.Path(sys.argv[2])};sha=lambda b:hashlib.sha256(b).hexdigest()
panel=json.load(open('studies/4536/out/result.json'))['rows'];rows=[]
for q in panel:
 r=next(x for x in json.load(open(f"studies/{4530 if q['study']==4529 else 4533}/out/result.json"))['rows'] if x['file']==q['file']);p=roots[q['study']]/q['file'];assert sha(p.read_bytes())==r['fileSHA'];modes={}
 for gap in (0,16,64,256,1024,4096):
  obs=[]
  with p.open('rb') as f:
   for off,n in q['queries']:
    records=r['records'][off:off+n];items=sorted((x['offset'],x['offset']+x['bytes'],i) for i,x in enumerate(records) if x['bytes']);windows=[]
    for lo,hi,i in items:
     if windows and lo<=windows[-1][1]+gap and max(windows[-1][1],hi)-windows[-1][0]<=65536:windows[-1][1]=max(windows[-1][1],hi);windows[-1][2].append((lo,hi,i))
     else:windows.append([lo,hi,[(lo,hi,i)]])
    calls=read=0;seen=set()
    for lo,hi,entries in windows:
     f.seek(lo);b=f.read(hi-lo);calls+=1;read+=len(b);assert len(b)==hi-lo
     for a,z,i in entries:assert sha(b[a-lo:z-lo])==records[i]['sha'];seen.add(i)
    assert len(seen)==len(items);obs.append(dict(calls=calls,bytes=read))
  modes[str(gap)]=obs
 rows.append(dict(study=q['study'],file=q['file'],queries=q['queries'],modes=modes))
print(json.dumps(dict(rows=rows,queryCount=sum(len(r['queries']) for r in rows)),separators=(',',':')))
