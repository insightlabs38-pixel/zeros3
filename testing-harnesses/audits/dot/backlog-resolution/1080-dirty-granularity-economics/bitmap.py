import gzip,hashlib,json,math,pathlib,sys,zlib
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(__file__).parent
pins={pathlib.Path(fn).name:sha for sha,fn in (l.split() for l in (root/'verified-source-sha256.txt').read_text().splitlines())}
names=['imageA','a1','a2','a3','imageB'];gs=[512,4096,16384,65536,262144,1048576];size=96<<20
result=[]
for before,after in zip(names,names[1:]):
 h=[hashlib.sha256(),hashlib.sha256()]
 maps={g:bytearray((math.ceil(size/g)+7)//8) for g in gs}
 reconstructed={g:hashlib.sha256() for g in gs};counts={g:0 for g in gs}
 raw_changed=0;pos=0
 with gzip.open(root/(before+'.ext4.gz'),'rb') as a,gzip.open(root/(after+'.ext4.gz'),'rb') as b:
  while True:
   x,y=a.read(1<<20),b.read(1<<20)
   assert len(x)==len(y)
   if not x:break
   h[0].update(x);h[1].update(y)
   changed=[i for i in range(0,len(x),512) if x[i:i+512]!=y[i:i+512]]
   raw_changed+=len(changed)*512
   for g in gs:
    dirty={i//g for i in changed}
    for i in dirty:
     j=pos//g+i;maps[g][j//8]|=1<<(j%8)
    counts[g]+=len(dirty)
    for i in range(0,len(x),g):
     reconstructed[g].update(y[i:i+g] if i//g in dirty else x[i:i+g])
   pos+=len(x)
 assert pos==size and h[0].hexdigest()==pins[before+'.ext4'] and h[1].hexdigest()==pins[after+'.ext4']
 d={'before':before,'after':after,'exact_sector_changed_bytes':raw_changed,'arms':[]}
 for g in gs:
  assert reconstructed[g].hexdigest()==pins[after+'.ext4']
  d['arms'].append({'granularity':g,'marked':counts[g],'logical_bytes':counts[g]*g,'inflation':counts[g]*g/max(1,raw_changed),'bitmap_bytes':len(maps[g]),'bitmap_deflate':len(zlib.compress(maps[g],6)),'exact_reconstructed_sha256':reconstructed[g].hexdigest()})
 result.append(d)
(out/'bitmap.json').write_text(json.dumps(result,indent=2));print(json.dumps(result,indent=2))
