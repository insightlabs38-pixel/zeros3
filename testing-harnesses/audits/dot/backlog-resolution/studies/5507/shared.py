import pathlib,struct,collections,hashlib,gzip,io,json,statistics
P=pathlib.Path(__file__).resolve().parents[1];out=pathlib.Path(__file__).parent/'out'
p=P/'5506/degree.py';ns={'__file__':str(p)};exec(p.read_text().split('\ncarriers=[]')[0],ns)
meta=ns['meta'];hu=ns['hu'];vu=ns['vu'];zz=ns['zz'];oldtable=ns['table'];oldpayload=ns['payload'];adj=ns['adjacency'];degree=ns['decode']
rel={-1:1,0:0,1:-1,2:2};mapbytes=bytes([rel[x]+1 for x in (-1,0,1,2)])
fmt='<IIB3xQQI32sQQI32s';width=struct.calcsize(fmt);assert width==116
def transform(m,k):
 if k==0:return {v:sorted((w,rel[l],sp)for w,l,sp in ls)for v,ls in m.items()}
 return {v:{rel[l]:ls for l,ls in ds.items()}for v,ds in m.items()}
def decode(v,r,k):return adj(v)if k==0 else degree(v,r)
def raw(m,k):
 r=bytearray(vu(len(m)));pv=0
 for v,ls in m.items():
  r+=vu(v-pv);pv=v;r+=vu(len(ls))
  if k==0:
   near=0
   for w,l,sp in sorted(ls):
    r+=vu(w-near)+bytes([l+1])+vu(len(sp));near=w;end=0
    for a,b in sp:r+=vu(a-end)+vu(b-a);end=b
  else:
   for l,ev in sorted(ls.items()):
    r+=bytes([l+1])+vu(len(ev));pt=0;pd=0
    for t,n in ev:r+=vu(t-pt)+vu(zz(n-pd));pt=t;pd=n
 return bytes(r)
def compress(r):return gzip.compress(r,compresslevel=6,mtime=0)
def pack(k,entries):
 h=struct.pack('<4sIII',b'ZGS1',k,len(meta),len(entries))+mapbytes+hu(meta)+meta;off=len(h)+width*len(entries)+32;tb=bytearray();members=[]
 for a,b,lraw,lz,rraw,rz,alias in entries:
  lc=(off,lraw,len(lz),hu(lz));off+=len(lz);members.append(lz)
  if alias:rc=(0,0,0,b'\0'*32)
  else:rc=(off,rraw,len(rz),hu(rz));off+=len(rz);members.append(rz)
  tb+=struct.pack(fmt,a,b,int(alias),*lc,*rc)
 blob=h+tb+hu(tb)+b''.join(members);assert len(blob)==off;return blob
def open_(blob,k):
 if len(blob)<84:raise ValueError('header')
 magic,kind,ml,n=struct.unpack_from('<4sIII',blob)
 if magic!=b'ZGS1'or kind!=k or ml!=len(meta)or n>4096 or blob[16:20]!=mapbytes or hu(meta)!=blob[20:52]or blob[52:52+ml]!=meta:raise ValueError('source/map')
 p=52+ml;tb=blob[p:p+width*n];off=p+width*n+32
 if len(tb)!=width*n or hu(tb)!=blob[off-32:off]:raise ValueError('table')
 rows=[];last=-1
 for i in range(n):
  a,b,alias,lo,lr,ln,lh,ro,rr,rn,rh=struct.unpack_from(fmt,tb,width*i)
  if a<=last or b<a or alias not in(0,1)or lo!=off or not 0<ln<=len(blob)-off or lr>16<<20:raise ValueError('left geometry')
  off+=ln;last=b
  if alias:
   if (ro,rr,rn,rh)!=(0,0,0,b'\0'*32):raise ValueError('alias entry')
  else:
   if ro!=off or not 0<rn<=len(blob)-off or rr>16<<20:raise ValueError('right geometry')
   off+=rn
  rows.append((a,b,alias,(a,b,0,122,lo,lr,ln,lh),(a,b,0,122,ro,rr,rn,rh)))
 if off!=len(blob):raise ValueError('tail')
 return rows
def read(blob,row,d,k):
 a,b,alias,l,r=row;desc=l if d==0 or alias else r
 m=decode(oldpayload(blob,desc),desc,k)
 if not m or min(m)!=a or max(m)!=b:raise ValueError('extent')
 return transform(m,k)if d and alias else m
def refused(fn):
 try:fn()
 except (ValueError,AssertionError,EOFError,IndexError,struct.error):return
 raise AssertionError('accepted malformed')
def changed(m,k):
 # Copy only selected real vertex and curve. Right control is not original source.
 m=dict(m)
 if k==0:
  u=next(v for v,ls in m.items()if len(ls)>1);ls=list(m[u]);ls.pop(len(ls)//2);m[u]=ls
 else:
  u=next(iter(m));ds=dict(m[u]);l=next(iter(ds));ev=list(ds[l]);t,n=ev[0];assert n>0;ev=[(t,n+1 if n else 0)for t,n in ev];ds[l]=ev;m[u]=ds
 return m
results=[]
for k in range(2):
 if k==0:https=[P/f'5486/out/dir{d}.carrier'for d in range(2)];magic=b'ZGT1'
 else:https=[P/f'5506/out/degree{d}.carrier'for d in range(2)];magic=b'ZGD1'
 old=[p.read_bytes()for p in https];tables=[oldtable(old[d],magic,d,60)[0]for d in range(2)];assert len(tables[0])==len(tables[1])
 base=[]
 for l,r in zip(*tables):
  assert l[:2]==r[:2];a,b=l[:2];lv=oldpayload(old[0],l);rv=oldpayload(old[1],r)
  lm=decode(lv,l,k);rm=decode(rv,r,k);base.append((a,b,lv,old[0][l[4]:l[4]+l[6]],rv,old[1][r[4]:r[4]+r[6]],lm,rm))
 for mode in ('actual','eighth','all'):
  entries=[];want=[]
  for i,(a,b,lv,lz,rv,rz,lm,rm)in enumerate(base):
   if mode=='all'or mode=='eighth'and i%8==0:
    rm=changed(rm,k);rv=raw(rm,k);rz=compress(rv)
    assert decode(rv,(a,b),k)==rm
   alias=transform(lm,k)==rm
   entries.append((a,b,len(lv),lz,len(rv),rz,alias));want.append((lm,rm))
  blob=pack(k,entries);rows=open_(blob,k);assert len(rows)==len(entries)
  for row,m in zip(rows,want):
   for d in range(2):assert read(blob,row,d,k)==m[d]
  aliases=sum(x[2]for x in rows);expected=len(rows) if mode=='actual'else len(rows)-(len(rows)+7)//8 if mode=='eighth'else 0
  # Actual graph could be asymmetric: alias count is empirical, not assumed.
  if mode=='all':assert aliases==0
  if mode=='eighth':assert all(not row[2]for i,row in enumerate(rows)if i%8==0)
  bad=bytearray(blob);bad[17]^=1;refused(lambda:open_(bytes(bad),k));refused(lambda:open_(blob[:-1],k))
  bad=bytearray(blob);bad[rows[0][3][4]]^=1;refused(lambda:read(bytes(bad),rows[0],0,k))
  # Even a self-consistent table digest cannot authorize invalid alias metadata.
  bad=bytearray(blob);p=52+len(meta);n=len(rows);bad[p+8]=2;bad[p+width*n:p+width*n+32]=hu(bad[p:p+width*n]);refused(lambda:open_(bytes(bad),k))
  sep=sum(len(b)for b in old) if mode=='actual'else sum(len(x[3])+len(x[5])for x in entries)+sum(48+len(meta)+60*len(entries)+32 for _ in range(2))
  res={'kind':k,'mode':mode,'alias_blocks':aliases,'total_blocks':len(rows),'joint_bytes':len(blob),'separate_bytes':sep,'ratio':len(blob)/sep,'sha256':hu(blob).hex()}
  results.append(res);print(res,flush=True)
  if mode=='actual':(out/f'shared{k}.carrier').write_bytes(blob)
(out/'shared.json').write_text(json.dumps(results,indent=2)+'\n')
