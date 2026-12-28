import pathlib,sys,json,struct,hashlib,numpy as np
# Reuse only the independently verified producer tile decoder, not its oracle.
source=pathlib.Path('studies/3011/var-nullable-map.py').read_text();exec(source.split('def parse(root,oracle,capacity):')[0])
base=pathlib.Path(sys.argv[1]);records=json.load(open('studies/3017/out/result.json'));out=[]
for r in records:
 root=pathlib.Path(r['root']);f=root/'__fragments'/r['fragment']/'__fragment_metadata.tdb';b=f.read_bytes();data,_=tile(b,0,'gzip',True);fanout,levels=struct.unpack_from('<II',data);pos=8;tree=[]
 for i in range(levels):
  n=u64(data,pos);pos+=8;boxes=[]
  for j in range(n):
   ln,split=struct.unpack_from('<QQ',data,pos);pos+=16;assert split<=ln;low,high=data[pos:pos+split],data[pos+split:pos+ln];pos+=ln;a,z=struct.unpack_from('<ii',data,pos);pos+=8;assert low<=high and a<=z;boxes.append((low,high,a,z))
  tree.append(boxes)
 assert pos==len(data) and len(tree[-1])==len(r['tiles'])
 points=[]
 for i,x in enumerate(r['tiles']):
  raw={}
  for name in ('d0','d0_var','d1'):
   p=(f.parent/(name+'.tdb')).read_bytes();a,z=x['columns'][name]['byte_range'];raw[name],end=tile(p,a,'zstd');assert end==z and sha(raw[name])==x['columns'][name]['decoded_sha']
  off=list(struct.unpack('<'+'Q'*x['cells'],raw['d0']))+[len(raw['d0_var'])];keys=[raw['d0_var'][a:z] for a,z in zip(off,off[1:])];rows=np.frombuffer(raw['d1'],dtype='<i4');assert len(keys)==len(rows)==x['cells'];assert tree[-1][i]==(min(keys),max(keys),min(rows),max(rows));points.append(list(zip(keys,map(int,rows))))
 for i,(parents,kids) in enumerate(zip(tree,tree[1:])):
  assert len(parents)==(len(kids)+fanout-1)//fanout
  for j,p in enumerate(parents):
   group=kids[j*fanout:(j+1)*fanout];assert p==(min(x[0] for x in group),max(x[1] for x in group),min(x[2] for x in group),max(x[3] for x in group))
 queries=[]
 for lo,hi,a,z in [(b'station-001',b'station-002',0,89),(b'station-100',b'station-105',20,25),(b'station-055',b'station-060',60,89),(b'',b'zz',0,834),(b'station-127',b'station-127',0,89),(b'zzz',b'zzzz',0,834),(b'station-054',b'station-054',0,89)]:
  candidates=[i for i,(l,h,b0,b1) in enumerate(tree[-1]) if h>=lo and l<=hi and b1>=a and b0<=z];actual=[i for i,rows in enumerate(points) if any(lo<=s<=hi and a<=x<=z for s,x in rows)];assert set(actual)<=set(candidates)
  queries.append(dict(rect=[lo.decode(),hi.decode(),a,z],candidates=candidates,actual=actual))
 out.append(dict(root=str(root),fragment=r['fragment'],schema=r['schema'],fanout=fanout,levels=[[[a.decode(),b.decode(),int(x),int(y)] for a,b,x,y in level] for level in tree],queries=queries))
print(json.dumps(out,indent=2))
