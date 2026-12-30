"""Independent HDF5 contiguous VLEN heap descriptor and object data proof."""
import pathlib,sys,hashlib,json,struct,math,itertools
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4518/reference.py').read_text();exec(s[s.index('s=pathlib.Path'):s.index('rows=[]\nfor study')])
rows=[]
for q in json.load(open('studies/4529/out/result.json'))['rows']:
 b=(root/q['file']).read_bytes();assert sha(b)==q['fileSHA'];ds,m=modern(b,'weather') if q['modern'] else parse_legacy(b,'weather');dt=m[3][0];assert dt[0]&15==9 and int.from_bytes(dt[4:8],'little')==16 and dt[8]&15==0;unit=int.from_bytes(dt[12:16],'little');kind=dt[1]&15;assert (unit,kind)==((2,0) if q['mode']=='numeric' else (1,1))
 l=m[8][0];assert l[0] in (3,4) and l[1]==1;off,n=struct.unpack_from('<QQ',l,2);assert (off,n)==(q['offset'],q['descriptorBytes']) and sha(b[off:off+n])==q['descriptorSHA']
 heaps={};objects={};records=[]
 def parse(heap):
  assert heap+16<=len(b) and b[heap:heap+8]==b'GCOL\x01\0\0\0';size=int.from_bytes(b[heap+8:heap+16],'little');assert size>=16 and heap+size<=len(b)
  p=heap+16;end=heap+size;count=0
  while p<end:
   if end-p<16:assert not any(b[p:end]);break
   ix,ref,res,size=struct.unpack_from('<HHIQ',b,p);assert res==0
   if ix==0:assert size==end-p;break
   assert (heap,ix) not in objects and size<=end-p-16
   at=p+16;objects[(heap,ix)]=(at,size);p=at+(size+7)//8*8;assert p<=end;count+=1
  heaps[heap]=dict(offset=heap,bytes=end-heap,objects=count)
 for i,v in enumerate(q['values']):
  count,heap,ix=struct.unpack_from('<IQI',b,off+16*i)
  if heap==0:assert (count,ix)==(0,0) and v['bytes']==0;records.append(dict(index=i,count=0,heap=0,object=0,offset=None,bytes=0,sha=v['sha']));continue
  if heap not in heaps:parse(heap)
  at,n=objects[(heap,ix)];assert n==count*unit and n==v['bytes'] and sha(b[at:at+n])==v['sha'];records.append(dict(index=i,count=count,heap=heap,object=ix,offset=at,bytes=n,sha=v['sha']))
 rows.append(dict(file=q['file'],fileSHA=q['fileSHA'],objectHeader=ds,descriptorOffset=q['offset'],descriptorBytes=q['descriptorBytes'],baseElementBytes=unit,kind=kind,heaps=list(heaps.values()),records=records))
print(json.dumps(dict(rows=rows,files=len(rows),values=sum(len(r['records']) for r in rows),heaps=sum(len(r['heaps']) for r in rows),wireBytes=sum(v['bytes'] for r in rows for v in r['records']),nil=sum(v['heap']==0 for r in rows for v in r['records'])),separators=(',',':')))
