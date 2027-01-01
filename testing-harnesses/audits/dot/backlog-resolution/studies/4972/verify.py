import sys,pathlib,subprocess,importlib.util,tempfile,random,gzip,json
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('bgzf4969',base/'4969/reference-importable.py')
bg=importlib.util.module_from_spec(spec);spec.loader.exec_module(bg)
pysam=bg.pysam
binary=pathlib.Path(sys.argv[2]).resolve()
for source in sorted(pathlib.Path(sys.argv[1]).glob('*.bed')):
 raw=source.read_bytes().splitlines(keepends=True)
 for mode in ('sparse','dense'):
  with tempfile.TemporaryDirectory() as td:
   d=pathlib.Path(td);args=[];rows=[];r=raw
   for gen in range(3):
    if gen:
     if mode=='sparse':
      ids=set(range(17+gen,len(r),151));next=[]
      for i,l in enumerate(r):
       if i in ids:
        a=l.split(b'\t');a[3]+=('mut%d'%gen).encode();l=b'\t'.join(a)
       next.append(l)
      r=next
     else:
      start=len(r)//4;r=r[:start]+r[start+len(r)//10:]
    f=d/(str(gen)+'.bed');o=d/(str(gen)+'.bed.gz');f.write_bytes(b''.join(r));args.extend([str(f),str(o)]);rows.append((f,o,r))
   output=subprocess.check_output([str(binary),*args],text=True)
   for gen,(line,(f,o,r)) in enumerate(zip(output.splitlines(),rows,strict=True)):
    m=json.loads(line);assert gzip.decompress(o.read_bytes())==f.read_bytes()
    assert m['InputSHA']==bg.sha(f.read_bytes())
    queries=bg.query_set(r)
    for l in random.Random(4972).sample(r,min(100,len(r))):
     c,b,e=l.split(b'\t',3)[:3];c=c.decode();b=int(b);e=int(e)
     queries.extend([(c,max(0,b-1),b+1),(c,max(0,e-1),e+1)])
    queries.extend([(c.decode(),0,1<<29) for c in sorted(set(l.split(b'\t',1)[0] for l in r))[:24]])
    exp=bg.expected(r,queries)
    with pysam.TabixFile(str(o)) as tf:g=[list(tf.fetch(c,b,e)) for c,b,e in queries]
    assert g==exp
    pysam.tabix_index(str(o),preset='bed',force=True)
    with pysam.TabixFile(str(o)) as tf:g=[list(tf.fetch(c,b,e)) for c,b,e in queries]
    assert g==exp
    m.pop('Input')
    print(json.dumps(dict(m,source=source.name,mode=mode,generation=gen,queries=len(queries),htslib_index_bytes=pathlib.Path(str(o)+'.tbi').stat().st_size,exact=True),sort_keys=True),flush=True)
