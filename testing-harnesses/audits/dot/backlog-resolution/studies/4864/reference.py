import pathlib,sys,json,struct,csv,hashlib,decimal
from decimal import Decimal
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
def field(b):return struct.pack('<I',len(b))+b
def numeric(v):
 t=v.as_tuple();scale=max(0,-t.exponent);s=format(abs(v),'f');a,_,b=s.partition('.');a=a.lstrip('0') or '0';a='0'*((-len(a))%4)+a;b=b+'0'*((-len(b))%4);left=[int(a[i:i+4]) for i in range(0,len(a),4)];right=[int(b[i:i+4]) for i in range(0,len(b),4)];w=len(left)-1;ds=left+right
 while ds and ds[0]==0:ds.pop(0);w-=1
 while ds and ds[-1]==0:ds.pop()
 if not ds:w=0
 return struct.pack('>HhHH',len(ds),w,0x4000 if t.sign and ds else 0,scale)+struct.pack('>'+'H'*len(ds),*ds)
def canon(v):
 if v is None:return b'\0'
 if v is False:return b'\1'
 if v is True:return b'\2'
 if isinstance(v,str):return b'\3'+field(v.encode())
 if isinstance(v,Decimal):return b'\4'+field(numeric(v))
 if isinstance(v,list):return b'\5'+struct.pack('<I',len(v))+b''.join(canon(x) for x in v)
 keys=sorted(v,key=lambda x:(len(x.encode()),x.encode()));return b'\6'+struct.pack('<I',len(keys))+b''.join(canon(x) for x in keys)+b''.join(canon(v[x]) for x in keys)
out=[]
for r in list(csv.reader(open(root/'oracle.csv')))[1:]:
 if r[2]=='-':continue
 raw=bytes.fromhex(r[2]);v=json.loads(raw[1:],parse_float=Decimal,parse_int=Decimal);paths=[[]]
 if isinstance(v,list):paths += [[i] for i in (0,1,3,31,32,69,70)];paths += [[1,'a'],[2,'á']]
 elif isinstance(v,dict):paths += [[x] for x in ('k1','k30','k32','k45','k46','z','empty','nonexistent')];paths += [['z','a',1,'negative'],['k1',0],['k32',2]]
 else:paths += [[0],['x']]
 queries=[]
 for path in paths:
  cur=v;ok=True
  for step in path:
   if isinstance(step,int) and isinstance(cur,list) and 0<=step<len(cur):cur=cur[step]
   elif isinstance(step,str) and isinstance(cur,dict) and step in cur:cur=cur[step]
   else:ok=False;break
  queries.append(dict(path=[dict(index=x) if isinstance(x,int) else dict(key=x) for x in path],found=ok,sha=sha(canon(cur)) if ok else None))
 out.append(dict(ctid=r[0],key=r[1],fullSHA=sha(canon(v)),queries=queries))
print(json.dumps(out,separators=(',',':')))
