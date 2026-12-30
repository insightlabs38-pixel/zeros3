import ctypes as C, pathlib,sys,json,hashlib,re,collections
lib=C.CDLL('libcfitsio.so.10');I=C.c_int;L=C.c_longlong;P=C.c_void_p
lib.ffopen.argtypes=[C.POINTER(P),C.c_char_p,I,C.POINTER(I)]
lib.ffthdu.argtypes=[P,C.POINTER(I),C.POINTER(I)]
lib.ffmahd.argtypes=[P,I,C.POINTER(I),C.POINTER(I)]
lib.ffghadll.argtypes=[P,C.POINTER(L),C.POINTER(L),C.POINTER(L),C.POINTER(I)]
lib.ffvcks.argtypes=[P,C.POINTER(I),C.POINTER(I),C.POINTER(I)]
lib.ffclos.argtypes=[P,C.POINTER(I)]
lib.ffvers.argtypes=[C.POINTER(C.c_float)];lib.ffvers.restype=C.c_float
version=C.c_float();lib.ffvers(C.byref(version))
sha=lambda b:hashlib.sha256(b).hexdigest()
def cfits(p):
 st=I();f=P()
 lib.ffopen(C.byref(f),str(p).encode(),0,C.byref(st))
 if st.value:return None,st.value
 try:
  n=I();lib.ffthdu(f,C.byref(n),C.byref(st))
  if st.value:return None,st.value
  arr=[]
  for k in range(n.value):
   typ=I();lib.ffmahd(f,k+1,C.byref(typ),C.byref(st))
   a,b,c=L(),L(),L();lib.ffghadll(f,C.byref(a),C.byref(b),C.byref(c),C.byref(st))
   if st.value:return None,st.value
   ds,hs=I(),I();lib.ffvcks(f,C.byref(ds),C.byref(hs),C.byref(st))
   if st.value:return None,st.value
   arr.append(dict(head=a.value,data=b.value,end=c.value,cfitsioType=typ.value,dataChecksum=ds.value,hduChecksum=hs.value))
  return arr,0
 finally:
  status=I();lib.ffclos(f,C.byref(status))
def parse(raw):
 a=[];off=0
 while off<len(raw):
  if len(raw)-off<2880:raise ValueError('short header')
  h=off;cards=[];m={};end=False
  while not end:
   if len(raw)-off<2880:raise ValueError('unterminated header')
   block=raw[off:off+2880];off+=2880
   for k in range(0,2880,80):
    card=block[k:k+80]
    if any(c<32 or c>126 for c in card):raise ValueError('non-ASCII header')
    name=card[:8].decode('ascii').rstrip()
    if name=='END':end=True;break
    cards.append(name)
    if card[8:10]!=b'= ':continue
    value=card[10:].decode('ascii').strip()
    if value.startswith("'"):
     # Only needed for short structural extension/class strings, not free text.
     q=value[1:].split("'",1)[0].strip()
    else:q=value.split('/',1)[0].strip()
    if name in m and m[name]!=q and (name in ('SIMPLE','XTENSION','BITPIX','NAXIS','PCOUNT','GCOUNT','GROUPS','THEAP','TFIELDS','ZIMAGE') or re.fullmatch('NAXIS[0-9]+',name)):raise ValueError('ambiguous geometry '+name)
    m[name]=q
  def integer(k,default=None):
   v=m.get(k,default)
   if v is None or not re.fullmatch(r'[+-]?\d+',str(v)):raise ValueError('integer '+k)
   return int(v)
  if not a:
   if cards[0]!='SIMPLE' or m.get('SIMPLE')!='T':raise ValueError('not standard primary')
   kind='PRIMARY'
  else:
   if cards[0]!='XTENSION':raise ValueError('extension')
   kind=m.get('XTENSION','')
  bp=integer('BITPIX');n=integer('NAXIS')
  if bp not in (8,16,32,64,-32,-64) or not 0<=n<=999:raise ValueError('geometry')
  axes=[integer('NAXIS'+str(i+1)) for i in range(n)]
  want=['SIMPLE' if not a else 'XTENSION','BITPIX','NAXIS']+['NAXIS'+str(i+1) for i in range(n)]
  if cards[:len(want)]!=want:raise ValueError('required keyword order')
  if any(v<0 for v in axes):raise ValueError('negative dim')
  groups=m.get('GROUPS')=='T'
  pc=integer('PCOUNT',0 if not a and not groups else None);gc=integer('GCOUNT',1 if not a and not groups else None)
  if pc<0 or gc<1:raise ValueError('group extent')
  if groups:
   if a or len(axes)<2 or axes[0]!=0:raise ValueError('random groups layout')
   axesprod=1
   for v in axes[1:]:axesprod*=v
  elif n==0:axesprod=0
  else:
   axesprod=1
   for v in axes:axesprod*=v
  length=(axesprod+pc)*gc*(abs(bp)//8)
  padded=((length+2879)//2880)*2880
  if length<0 or padded>len(raw)-off:raise ValueError('data extent')
  de=off+padded
  q=dict(head=h,data=off,end=de,logical=length,kind=kind,axes=axes,bitpix=bp,pcount=pc,gcount=gc,groups=groups,zimage=m.get('ZIMAGE')=='T',zcmptype=m.get('ZCMPTYPE',''),headerSHA=sha(raw[h:off]),dataSHA=sha(raw[off:off+length]),paddingSHA=sha(raw[off+length:de]),fullSHA=sha(raw[h:de]))
  if kind=='BINTABLE':
   if bp!=8 or len(axes)!=2 or gc!=1:raise ValueError('table geometry')
   rows=axes[0]*axes[1];heap=integer('THEAP',rows)
   if heap<rows or heap>length:raise ValueError('heap extent')
   q.update(tableRows=axes[1],rowBytes=axes[0],heapOffset=heap,heapBytes=length-heap)
  a.append(q);off=de
 assert off==len(raw)
 return a
result=[]
for p in sorted(pathlib.Path(sys.argv[1]).glob('*.fits')):
 raw=p.read_bytes();oracle,status=cfits(p)
 try:
  rows=parse(raw);err=''
 except (ValueError,IndexError) as e:rows=None;err=str(e)
 equal=rows is not None and oracle is not None and len(rows)==len(oracle) and all(all(q[k]==r[k] for k in ('head','data','end')) for q,r in zip(rows,oracle))
 result.append(dict(name=p.name,size=len(raw),sha=sha(raw),physical=rows,cfitsio=oracle,cfitsioStatus=status,exactPhysical=equal,error=err))
print(json.dumps(dict(cfitsioVersion=float(version.value),sources=result),indent=2))
