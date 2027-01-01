import sys,pathlib,tempfile,json,importlib.util,random,gzip
base=pathlib.Path(__file__).resolve().parent.parent
# Pass the actual directory as argv[1] for import (only defines globals).
spec=importlib.util.spec_from_file_location('bgzf4969',base/'4969/reference-importable.py')
bg=importlib.util.module_from_spec(spec);spec.loader.exec_module(bg)
pysam=bg.pysam
d=pathlib.Path(sys.argv[1])
for p in sorted(x for x in d.iterdir() if x.is_file() and x.suffix in ('.bed','.gff','.vcf')):
 raw=p.read_bytes();z=pathlib.Path(str(p)+'.gz');idx=pathlib.Path(str(z)+'.tbi')
 assert gzip.decompress(z.read_bytes())==raw
 rows=[l for l in raw.splitlines(keepends=True) if l and not l.startswith(b'#')]
 preset=p.suffix[1:]
 if p.name.startswith(('hg38','mm10')):
  queries=bg.query_set(rows)
  for l in random.Random(4975).sample(rows,min(120,len(rows))):
   c,b,e=l.split(b'\t',3)[:3];c=c.decode();b=int(b);e=int(e);queries.extend([(c,max(0,b-1),b+1),(c,max(0,e-1),e+1)])
  queries.extend([(c.decode(),0,1<<29) for c in sorted(set(l.split(b'\t',1)[0] for l in rows))[:24]])
  expected=bg.expected(rows,queries)
 else:
  queries=[(c,b,b+1) for c in ('chr1','chr2') for b in range(51)]
  expected=[]
  for c,b,e in queries:
   result=[]
   for l in rows:
    f=l.rstrip(b'\n').split(b'\t')
    if f[0].decode()!=c:continue
    if preset=='bed':lo,hi=int(f[1]),int(f[2])
    elif preset=='gff':lo,hi=int(f[3])-1,int(f[4])
    else:
     lo=int(f[1])-1;hi=lo+len(f[3])
     for part in f[7].split(b';'):
      if part.startswith(b'END='):hi=int(part[4:])
    if lo<e and hi>b:result.append(l.rstrip(b'\n').decode())
   expected.append(result)
 with pysam.TabixFile(str(z)) as tf:got=[list(tf.fetch(c,b,e)) for c,b,e in queries]
 # Compare external htslib's independently constructed index on the same stream.
 before=idx.stat().st_size
 with tempfile.TemporaryDirectory() as td:
  zr=pathlib.Path(td)/z.name;zr.write_bytes(z.read_bytes())
  pysam.tabix_index(str(zr),preset=preset,force=True)
  with pysam.TabixFile(str(zr)) as tf:ref=[list(tf.fetch(c,b,e)) for c,b,e in queries]
 assert got==ref,(p.name,'htslib mismatch',[(queries[i],len(a),len(b)) for i,(a,b) in enumerate(zip(got,ref)) if a!=b][:6])
 # Zero-width BED intervals at exact boundaries may have an external htslib
 # convention distinct from a simple overlap predicate. Report rather than hide.
 diffs=[i for i,(a,b) in enumerate(zip(got,expected)) if a!=b]
 print(json.dumps(dict(file=p.name,sha256=bg.sha(raw),queries=len(queries),external_equal=True,independent_equal=not diffs,independent_diff=[queries[i] for i in diffs[:12]],index_bytes=before),sort_keys=True),flush=True)
 if diffs and p.name!="bed-control.bed":raise AssertionError((p.name,diffs))
