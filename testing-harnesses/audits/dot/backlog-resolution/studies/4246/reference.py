import ctypes as C,pathlib,sys,json,hashlib,struct,math,collections
# Reuse exact physical metadata scanner, not the old selection implementation.
ref=pathlib.Path('studies/4178/reference.py').read_text().split('result=[]\nfor p in sorted',1)[0];exec(ref)
lib.ffgcfd.argtypes=[P,I,L,L,L,C.POINTER(C.c_double),C.POINTER(C.c_char),C.POINTER(I),C.POINTER(I)]
roots=list(map(pathlib.Path,sys.argv[1:3]));tables=json.loads(pathlib.Path('studies/4180/out/result.json').read_text())['tables'];out=[];stats=collections.Counter()
types={'B':'B','I':'h','J':'i','K':'q','E':'f','D':'d'}
def metadata(raw,h):
 m={}
 for i in range(h['head'],h['data'],80):
  b=raw[i:i+80];k=b[:8].decode().strip()
  if k=='END':break
  if b[8:10]!=b'= ' or not k.startswith(('TSCAL','TZERO','TNULL')):continue
  v=b[10:].decode().split('/',1)[0].strip()
  if k in m and m[k]!=v:raise ValueError('ambiguous numeric metadata')
  m[k]=v
 return m
def value(x):return float(x.replace('D','E').replace('d','e'))
def bits(x):return struct.pack('>d',x).hex()
for t in tables:
 if t['zimage']:continue
 p=next(r/t['file'] for r in roots if (r/t['file']).is_file());raw=p.read_bytes();assert sha(raw)==t['sourceSHA'];h=parse(raw)[t['hdu']];m=metadata(raw,h)
 f=P();st=I();lib.ffopen(C.byref(f),str(p).encode(),0,C.byref(st));assert st.value==0;typ=I();lib.ffmahd(f,t['hdu']+1,C.byref(typ),C.byref(st));assert st.value==0
 try:
  for c in t['columns']:
   tag=c['code'];n=c['repeat'];col=c['index']+1
   if tag not in types or n==0:continue
   if n>4096:stats['largeSkipped']+=1;continue
   scaleText=m.get('TSCAL'+str(col),'1');zeroText=m.get('TZERO'+str(col),'0');nullText=m.get('TNULL'+str(col));scale=value(scaleText);zero=value(zeroText);null=int(nullText) if nullText is not None else None
   if not math.isfinite(scale) or not math.isfinite(zero):stats['nonfiniteMetadata']+=1;continue
   sels=[]
   for a in t['fixed']:
    if a['col']!=c['index']:continue
    off=h['data']+a['row']*h['rowBytes']+c['offset'];data=raw[off:off+c['size']];assert sha(data)==a['sha']
    rawvals=struct.unpack('>'+str(n)+types[tag],data);dest=(C.c_double*n)();mask=(C.c_char*n)();anynul=I();st=I()
    lib.ffgcfd(f,col,a['row']+1,1,n,dest,mask,C.byref(anynul),C.byref(st))
    if st.value!=0:stats['oracleErrors']+=1;sels.append(dict(row=a['row'],status=st.value));continue
    exact=0;numeric=0;nulls=0;inf_oracle_null=0;diff=[]
    for i,x in enumerate(rawvals):
     wantnull=(tag in 'BIJK' and null is not None and x==null) or (tag in 'ED' and math.isnan(x))
     gotnull=mask[i]!=b'\x00'
     if gotnull!=wantnull:
      if tag in 'ED' and math.isinf(x) and gotnull:inf_oracle_null+=1
      else:diff.append(dict(index=i,kind='null',raw=repr(x),expected=wantnull,got=gotnull))
     if gotnull or wantnull:nulls+=1;continue
     expected=float(x)*scale+zero;got=dest[i];numeric+=1
     if bits(expected)==bits(got):exact+=1
     elif expected==got:stats['sameNumericDifferentBits']+=1
     elif math.isfinite(expected) and math.isfinite(got) and abs(expected-got)<=math.ulp(expected):stats['oneUlp']+=1;diff.append(dict(index=i,kind='oneULP',raw=repr(x),expected=bits(expected),got=bits(got)))
     else:diff.append(dict(index=i,kind='numeric',raw=repr(x),expected=bits(expected),got=bits(got)))
    stats['exactBits']+=exact;stats['numeric']+=numeric;stats['nulls']+=nulls;stats['infOracleNull']+=inf_oracle_null;stats['cells']+=1
    stats['unresolved']+=sum(d['kind'] not in ('oneULP',) for d in diff)
    # Exact oracle bits/mask excluding undefined destination bytes.
    oracle=b''.join(bytes([int(mask[i]!=b'\x00')])+ (bytes(8) if mask[i]!=b'\x00' else struct.pack('>d',dest[i])) for i in range(n))
    sels.append(dict(row=a['row'],values=n,exact=exact,numeric=numeric,nulls=nulls,infOracleNull=inf_oracle_null,oracleSHA=sha(oracle),diff=diff))
   if sels:out.append(dict(file=t['file'],sourceSHA=t['sourceSHA'],hdu=t['hdu'],column=c['index'],type=tag,repeat=n,scale=scaleText,zero=zeroText,null=nullText,selected=sels))
 finally:st=I();lib.ffclos(f,C.byref(st))
print(json.dumps(dict(stats=dict(stats),columns=out),separators=(',',':')))
