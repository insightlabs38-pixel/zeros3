import pathlib,sys,ctypes as C,hashlib,json,shutil,tempfile
exec(pathlib.Path('studies/4178/reference.py').read_text().split('result=[]\nfor p in sorted',1)[0])
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True)
lib.ffinit.argtypes=[C.POINTER(P),C.c_char_p,C.POINTER(I)];lib.ffprec.argtypes=[P,C.c_char_p,C.POINTER(I)]
lib.fits_compress_table.argtypes=[P,P,C.POINTER(I)];lib.fits_uncompress_table.argtypes=[P,P,C.POINTER(I)];lib.ffcrim.argtypes=[P,I,I,C.POINTER(C.c_long),C.POINTER(I)]
mf=json.loads(pathlib.Path('studies/4252/out/result.json').read_text());rows=[]
def cards(b,h):
 m={}
 for at in range(h['head'],h['data'],80):
  p=b[at:at+80];k=p[:8].decode().strip()
  if k=='END':break
  if p[8:10]!=b'= ':continue
  v=p[10:].decode().strip();m[k]=v.split("'",2)[1].strip() if v.startswith("'") else v.split('/',1)[0].strip()
 return m
for f in mf:
 source=root/f['file'];b=source.read_bytes();assert sha(b)==f['sha'];t=parse(b)[1];assert t['tableRows']==f['rows'];orig=b[t['data']:t['data']+t['logical']]
 for requested,algorithm in [(4096,"GZIP_1"),(4096,"RICE_1")]:
  name=f['file']+f'-tile-{requested}-{algorithm}.fits';dest=out/name
  with tempfile.TemporaryDirectory(dir=out) as tmp:
   inp=pathlib.Path(tmp)/'input.fits';restored=pathlib.Path(tmp)/'restored.fits';shutil.copyfile(source,inp)
   st=I();src=P();dst=P();typ=I()
   def ok():assert st.value==0,(name,st.value)
   lib.ffopen(C.byref(src),str(inp).encode(),1,C.byref(st));ok();lib.ffmahd(src,2,C.byref(typ),C.byref(st));ok()
   for k,v in [('FZTILELN',str(requested)),('FZALGOR',"'"+algorithm+"'")]:lib.ffprec(src,f'{k:<8}= {v:>20}'.ljust(80).encode(),C.byref(st));ok()
   lib.ffinit(C.byref(dst),('!'+str(dest)).encode(),C.byref(st));ok();lib.ffcrim(dst,8,0,None,C.byref(st));ok();lib.fits_compress_table(src,dst,C.byref(st));ok();lib.ffclos(dst,C.byref(st));ok();lib.ffclos(src,C.byref(st));ok()
   z=dest.read_bytes();h=parse(z)[1];m=cards(z,h);assert m['ZTABLE']=='T' and int(m['ZNAXIS1'])==f['rowBytes'] and int(m['ZNAXIS2'])==f['rows']
   src=P();dst=P();lib.ffopen(C.byref(src),str(dest).encode(),0,C.byref(st));ok();lib.ffmahd(src,2,C.byref(typ),C.byref(st));ok();lib.ffinit(C.byref(dst),('!'+str(restored)).encode(),C.byref(st));ok();lib.ffcrim(dst,8,0,None,C.byref(st));ok();lib.fits_uncompress_table(src,dst,C.byref(st));ok();lib.ffclos(dst,C.byref(st));ok();lib.ffclos(src,C.byref(st));ok()
   r=restored.read_bytes();q=parse(r)[1];actual=r[q['data']:q['data']+q['logical']];assert actual==orig,(name,len(actual),len(orig))
   rows.append(dict(file=name,original=f['file'],sourceSHA=f['sha'],compressedSHA=sha(z),compressedBytes=len(z),originalRawSHA=sha(orig),originalRawBytes=len(orig),rows=f['rows'],rowBytes=f['rowBytes'],requested=requested,actualTile=int(m['ZTILELEN']),tileRows=h['tableRows'],algorithms=[m['ZCTYP'+str(i)] for i in range(1,21)],forms=[m['ZFORM'+str(i)] for i in range(1,21)]))
print(json.dumps(rows,separators=(',',':')))
