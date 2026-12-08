import pathlib,re,statistics,sys
root=pathlib.Path(sys.argv[1])
regex=r'MA627 shape=(\w+) sample=(\d+) cpuNS=(\d+) wallNS=(\d+) allocB=(\d+) flush=(\d+) packs=(\d+) report=([a-f0-9]{64}) fileSet=([a-f0-9]{64})'
def rows(df,p,arm,n,parity):
 text=(df/(f'{arm}.log' if p!='smoke' else f'smoke-{arm}.log')).read_text()
 assert text.strip().endswith('PASS'),(df,p,arm)
 for shape in ('loose','production'):
  records=[r for r in re.findall(regex,text) if r[0]==shape]
  assert len(records)==n and list(sorted(int(r[1]) for r in records))==list(range(n)),(df,p,arm,shape)
  for x in records:
   assert min(map(int,x[5:7]))>=3
   assert x[5:]==parity.setdefault(shape,x[5:]),(df,p,arm,x)
  x=records[0]
  yield (p,arm,shape, *(int(statistics.median(int(x[i]) for x in records)) for i in (2,3,4)), *x[5:])
print('acquisition\tarm\tshape\tcpu_ns\twall_ns\talloc_B\tflush\tpack_count\treport_sha\tfile_set_sha')
smoke={};scale={}
for arm in ('base','alias','native'):
 for x in rows(root,'smoke',arm,1,smoke):print(*x,sep='\t')
pins=sorted(root.glob('pin-*'));assert len(pins)==2
for d in pins:
 for arm in ('base','alias','native'):
  for x in rows(d,d.name,arm,5,scale):print(*x,sep='\t')
