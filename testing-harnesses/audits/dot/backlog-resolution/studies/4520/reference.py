"""Independent original-byte compact/contiguous receipt, legacy and modern."""
import json,pathlib,sys,hashlib,struct,math,itertools
roots={4519:pathlib.Path(sys.argv[1])};sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4485/reference.py').read_text();code=s[s.index('def parse_legacy'):s.index('M=(1<<32)')]
code=code[:code.index('shape=[int.from_bytes')]+'''return ds,dm\n'''
code=code.replace('result[ty]=(span(pos+8,sz),flags)','result[ty]=(span(pos+8,sz),flags,pos+8)').replace('assert 1<=rank<=8','assert 0<=rank<=32');exec(code)
s=pathlib.Path('studies/4464/reference.py').read_text();exec(s[s.index('M=(1<<32)'):s.index('def parse(')])
def modern(b,target):
 def span(a,n):assert 0<=a<=len(b) and 0<=n<=len(b)-a;return b[a:a+n]
 def u(a,n):return int.from_bytes(span(a,n),'little')
 assert span(0,8)==b'\x89HDF\r\n\x1a\n' and b[8] in (2,3) and b[9:11]==b'\x08\x08' and u(12,8)==0 and u(28,8)==len(b) and lookup3(b[:44])==u(44,4)
 def messages(a):
  assert span(a,5)==b'OHDR\x02';f=b[a+5];p=a+6+(16 if f&32 else 0)+(4 if f&16 else 0);n=1<<(f&3);length=u(p,n);p+=n;end=p+length;assert lookup3(span(a,end-a))==u(end,4);m={}
  while p+4<=end:
   ty=b[p];sz=u(p+1,2);hdr=6 if f&4 else 4;assert p+hdr+sz<=end
   if ty:assert ty not in m;m[ty]=(span(p+hdr,sz),b[p+3],p+hdr)
   p+=hdr+sz
  return m
 rm=messages(u(36,8));link=rm[6][0];assert link[:2]==b'\x01\0' and link[3:-8].decode()==target;ds=int.from_bytes(link[-8:],'little');return ds,messages(ds)
rows=[]
for study,root in roots.items():
 for q in json.load(open(f'studies/{study}/out/result.json'))['rows']:
  b=(root/q['file']).read_bytes();assert sha(b)==q['fileSHA'];target=q.get('path','weather')
  ds,m=(modern(b,target) if b[8] in (2,3) else parse_legacy(b,target));l,_,loc=m[8];d=m[1][0];dt=m[3][0];elem=int.from_bytes(dt[4:8],'little')
  if d[0]==1:shape=[int.from_bytes(d[8+8*i:16+8*i],'little') for i in range(d[1])]
  else:assert d[0]==2;shape=[int.from_bytes(d[4+8*i:12+8*i],'little') for i in range(d[1])]
  assert shape==q['shape'] and elem==q['elementBytes'];kind=q['layout'];v=l[0];assert v in (1,2,3,4);print(q['file'],target,v,l[:28].hex(),file=sys.stderr)
  # Modern and late legacy layout versions use the class byte first.
  if v in (3,4):
   assert l[1]==kind
   if kind==0:n=int.from_bytes(l[2:4],'little');off=loc+4;wire=b[off:off+n]
   else:off=int.from_bytes(l[2:10],'little');n=int.from_bytes(l[10:18],'little');wire=b[off:off+n] if off!=(1<<64)-1 else b''
  else:
   assert l[2]==kind;raise AssertionError('older contiguous layout held')
  if q.get('externalFiles',0):assert 7 in m;status='external-held';n=0;off=None;wire=b''
  elif q['storageBytes']==0:assert off==(1<<64)-1;status='unallocated';n=0;off=None;wire=b''
  else:
   assert len(wire)==n==q['storageBytes'] and sha(wire)==q['valueSHA'];assert kind==0 or off==q['offset'];status='exact'
  rows.append(dict(study=study,file=q['file'],path=target,fileSHA=q['fileSHA'],objectHeader=ds,shape=shape,elementBytes=elem,layout=kind,layoutVersion=v,status=status,offset=off,wireBytes=n,wireSHA=sha(wire) if wire else None,pages=[sha(wire[i:i+4096]) for i in range(0,len(wire),4096)]))
print(json.dumps(dict(rows=rows,exact=sum(r['status']=='exact' for r in rows),wireBytes=sum(r['wireBytes'] for r in rows),held=sum(r['status']!='exact' for r in rows)),separators=(',',':')))
