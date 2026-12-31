"""TBI fragment merge ablation: serialized output builder, conservative linear fill,
and same compressed-block coalescing. Independent htslib query oracle."""
import pathlib,sys,importlib.util,collections,struct,time,json,random,tempfile
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('fragment4970',base/'4970/reference-importable.py')
old=importlib.util.module_from_spec(spec);spec.loader.exec_module(old)
bg=old.bg;pysam=bg.pysam
def emit(fragments,fill,coalesce):
 names=[];by={};pos=0;raw=[]
 for name,bins,linear,members in fragments:
  if name not in by:names.append(name);by[name]=(collections.defaultdict(list),{})
  b,l=by[name];delta=pos<<16
  for k,chunks in bins.items():
   for a,z in chunks:
    a+=delta;z+=delta;bs=b[k]
    if bs and (a<=bs[-1][1] or coalesce and a>>16==bs[-1][1]>>16):bs[-1]=(bs[-1][0],max(bs[-1][1],z))
    else:bs.append((a,z))
  for k,v in linear.items():
   v+=delta
   if k not in l or v<l[k]:l[k]=v
  pos+=sum(map(len,members));raw.extend(members)
 text=b''.join(n+b'\0' for n in names)
 ix=bytearray(b'TBI\1'+struct.pack('<8i',len(names),0x10000,1,2,3,35,0,len(text))+text)
 for name in names:
  bins,linear=by[name];ix.extend(struct.pack('<i',len(bins)))
  for k,chunks in sorted(bins.items()):
   ix.extend(struct.pack('<Ii',k,len(chunks)))
   for a,z in chunks:ix.extend(struct.pack('<QQ',a,z))
  n=max(linear,default=-1)+1;ix.extend(struct.pack('<i',n));prev=0
  for i in range(n):
   v=linear.get(i,prev if fill else 0)
   ix.extend(struct.pack('<Q',v));prev=v
 ix.extend(struct.pack('<Q',0))
 return b''.join(raw)+bg.EOF,b''.join(bg.stream([ix]))
for f in sorted(pathlib.Path(sys.argv[1]).glob('*.bed')):
 original=f.read_bytes().splitlines(keepends=True)
 for mode in ('sparse','dense'):
  lines=original;cache={}
  for gen in range(3):
   if gen:
    if mode=='sparse':
     ids=set(range(17+gen,len(lines),151));nxt=[]
     for i,line in enumerate(lines):
      if i in ids:
       a=line.split(b'\t');a[3]+=('mut%d'%gen).encode();line=b'\t'.join(a)
      nxt.append(line)
     lines=nxt
    else:
     at=len(lines)//4;lines=lines[:at]+lines[at+len(lines)//10:]
   groups=bg.pages(lines);current={};ordered=[]
   for p in groups:
    key=bg.sha(p);x=cache.get(key)
    if x is None:x=old.local(p)
    current[key]=x;ordered.append(x)
   t=time.perf_counter();data,baseline,counts=old.emit(ordered);old_ms=(time.perf_counter()-t)*1000
   query=bg.query_set(lines)
   for ln in random.Random(4971).sample(lines,min(120,len(lines))):
    c,b,e=ln.split(b'\t',3)[:3];c=c.decode();b=int(b);e=int(e)
    query.extend([(c,max(0,b-1),b+1),(c,max(0,e-1),e+1)])
   query.extend([(c.decode(),0,1<<29) for c in sorted(set(l.split(b'\t',1)[0] for l in lines))[:24]])
   expected=bg.expected(lines,query)
   with tempfile.TemporaryDirectory() as td:
    p=pathlib.Path(td)/'page.bed.gz';p.write_bytes(data)
    ix=pathlib.Path(str(p)+'.tbi');pysam.tabix_index(str(p),preset='bed',force=True);ref=ix.read_bytes()
    for name,fill,coal in [('serialize',False,False),('linear',True,False),('coalesce',False,True),('both',True,True)]:
     t=time.perf_counter();d,z=emit(ordered,fill,coal);ms=(time.perf_counter()-t)*1000
     assert d==data
     if name=='serialize':assert z==baseline
     ix.write_bytes(z)
     with pysam.TabixFile(str(p)) as tf:g=[list(tf.fetch(c,b,e)) for c,b,e in query]
     assert g==expected,(f.name,mode,gen,name,[(query[i],len(a),len(b)) for i,(a,b) in enumerate(zip(g,expected)) if a!=b][:4])
     print(json.dumps(dict(file=f.name,mode=mode,generation=gen,arm=name,bytes=len(z),baseline_bytes=len(baseline),htslib_bytes=len(ref),wall_ms=ms,baseline_ms=old_ms,queries=len(query),exact=True),sort_keys=True),flush=True)
   cache=current
