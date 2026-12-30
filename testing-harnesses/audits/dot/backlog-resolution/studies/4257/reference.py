import ctypes as C,pathlib,sys,json,hashlib,re,collections
ref=pathlib.Path('studies/4178/reference.py').read_text().split('result=[]\nfor p in sorted',1)[0];exec(ref)
lib.ffgkys.argtypes=[P,C.c_char_p,C.c_char_p,C.c_char_p,C.POINTER(I)]
roots=list(map(pathlib.Path,sys.argv[1:]));tables=json.loads(pathlib.Path('studies/4180/out/result.json').read_text())['tables']+[dict(file=x['file'],sourceSHA=x['sha'],hdu=x['hdu']) for x in json.loads(pathlib.Path('studies/4252/out/result.json').read_text())];out=[]
if len(roots)>3:
 q=json.loads(pathlib.Path("studies/4258/out/result.json").read_text());tables.append(dict(file=q["file"],sourceSHA=q["sha"],hdu=1))
def stringcard(card):
 if card[8:10]!=b'= ':raise ValueError('card equals')
 v=card[10:].lstrip()
 if not v.startswith(b"'"):raise ValueError('literal')
 i=1;s=bytearray()
 while i<len(v):
  x=v[i];i+=1
  if x==39:
   if i<len(v) and v[i]==39:s.append(39);i+=1;continue
   if v[i:].strip() and not v[i:].strip().startswith(b'/'):raise ValueError('trailing')
   return bytes(s).rstrip(b' ').decode('ascii')
  s.append(x)
 raise ValueError('unterminated')
for t in tables:
 p=next(r/t['file'] for r in roots if (r/t['file']).is_file());raw=p.read_bytes();assert sha(raw)==t['sourceSHA'];h=parse(raw)[t['hdu']]
 m={};count=None
 for off in range(h['head'],h['data'],80):
  c=raw[off:off+80];k=c[:8].decode().strip()
  if k=='END':break
  if k=='TFIELDS':count=int(c[10:].decode().split('/',1)[0].strip());continue
  if not k.startswith(('TTYPE','TUNIT','TDISP','TDIM')):continue
  v=stringcard(c)
  if k in m and m[k][0]!=v:raise ValueError('ambiguous')
  m[k]=(v,sha(c))
 assert count is not None;f=P();st=I();lib.ffopen(C.byref(f),str(p).encode(),0,C.byref(st));assert st.value==0;ty=I();lib.ffmahd(f,t['hdu']+1,C.byref(ty),C.byref(st));assert st.value==0
 desc=[]
 try:
  for j in range(1,count+1):
   meta={}
   for type in ('TTYPE','TUNIT','TDISP','TDIM'):
    key=type+str(j);v=C.create_string_buffer(256);comment=C.create_string_buffer(256);st=I();lib.ffgkys(f,key.encode(),v,comment,C.byref(st))
    if key not in m:assert st.value==202,(p,key,st.value);continue
    assert st.value==0 and v.value.decode()==m[key][0],(p,key,st.value,v.value,m[key])
    meta[type]=dict(text=m[key][0],cardSHA=m[key][1])
   desc.append(meta)
 finally:st=I();lib.ffclos(f,C.byref(st))
 out.append(dict(file=t['file'],sha=t['sourceSHA'],hdu=t['hdu'],fields=desc))
print(json.dumps(out,separators=(',',':')))
