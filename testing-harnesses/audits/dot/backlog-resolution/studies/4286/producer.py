import pathlib,sys,ctypes as C,hashlib,json,shutil,tempfile,struct,re,collections
exec(pathlib.Path('studies/4178/reference.py').read_text().split('result=[]\nfor p in sorted',1)[0])
p=pathlib.Path('studies/4180/reference.py').read_text();exec(p[p.index('sizes='):p.index('results=[];')])
p=pathlib.Path('studies/4282/producer.py').read_text();exec(p[p.index('def cards('):p.index('for f in mf:')])
lib.ffinit.argtypes=[C.POINTER(P),C.c_char_p,C.POINTER(I)];lib.ffprec.argtypes=[P,C.c_char_p,C.POINTER(I)]
lib.fits_compress_table.argtypes=[P,P,C.POINTER(I)];lib.fits_uncompress_table.argtypes=[P,P,C.POINTER(I)];lib.ffcrim.argtypes=[P,I,I,C.POINTER(C.c_long),C.POINTER(I)]
real=pathlib.Path(sys.argv[1]);extra=pathlib.Path(sys.argv[2]);out=pathlib.Path(sys.argv[3]);out.mkdir(exist_ok=True)
mf=json.loads(pathlib.Path('studies/4180/out/result.json').read_text())['tables'];rows=[]
for name,source in [('theap-gap.fits',real/'theap-gap.fits'),('q-derived.fits',extra/'q-derived.fits')]:
 if '--only-valid' in sys.argv[4:] and name!='q-derived.fits':continue
 f=next(x for x in mf if x['file']==name);b=source.read_bytes();assert sha(b)==f['sourceSHA'];h=parse(b)[1];cols=schema(b,h);assert h['tableRows']==500
 for tile in (64,500):
  filename=f'{name}-tile-{tile}.fits';dest=out/filename
  with tempfile.TemporaryDirectory(dir=out) as tmp:
   inp=pathlib.Path(tmp)/'input.fits';res=pathlib.Path(tmp)/'restored.fits';shutil.copyfile(source,inp);st=I();src=P();dst=P();typ=I()
   def ok():assert st.value==0,(filename,st.value)
   lib.ffopen(C.byref(src),str(inp).encode(),1,C.byref(st));ok();lib.ffmahd(src,2,C.byref(typ),C.byref(st));ok()
   for k,v in [('FZTILELN',str(tile)),('FZALGOR',"'GZIP_2'")]:lib.ffprec(src,f'{k:<8}= {v:>20}'.ljust(80).encode(),C.byref(st));ok()
   lib.ffinit(C.byref(dst),('!'+str(dest)).encode(),C.byref(st));ok();lib.ffcrim(dst,8,0,None,C.byref(st));ok();lib.fits_compress_table(src,dst,C.byref(st));ok();lib.ffclos(dst,C.byref(st));ok();lib.ffclos(src,C.byref(st));ok()
   z=dest.read_bytes()
   try:hz=parse(z)[1]
   except ValueError as error:
    # Preserve the observed producer boundary. Do not pass a structurally
    # inconsistent output into an external decoder or relax the parser.
    pre=next((k for k in range(2880,len(z),80) if z[k:k+8]==b'END     '),None);assert pre is not None
    data=(pre+80+2879)//2880*2880;mm=cards(z,dict(head=2880,data=data))
    declared=int(mm['NAXIS1'])*int(mm['NAXIS2'])+int(mm['PCOUNT']);end=data+(declared+2879)//2880*2880
    rows.append(dict(file=filename,original=name,sourceSHA=f['sourceSHA'],compressedSHA=sha(z),compressedBytes=len(z),status='producer output failed independent physical envelope',reason=str(error),declaredRowBytes=int(mm['NAXIS1']),declaredRows=int(mm['NAXIS2']),declaredHeapOffset=int(mm.get('THEAP','0')),declaredPCount=int(mm['PCOUNT']),declaredEnd=end,actualEnd=len(z)));continue
   m=cards(z,hz)
   if m.get('ZTABLE')!='T':rows.append(dict(file=filename,sourceSHA=f['sourceSHA'],compressedSHA=sha(z),status='producer preserved uncompressed'));continue
   src=P();dst=P();lib.ffopen(C.byref(src),str(dest).encode(),0,C.byref(st));ok();lib.ffmahd(src,2,C.byref(typ),C.byref(st));ok();lib.ffinit(C.byref(dst),('!'+str(res)).encode(),C.byref(st));ok();lib.ffcrim(dst,8,0,None,C.byref(st));ok();lib.fits_uncompress_table(src,dst,C.byref(st));ok();lib.ffclos(dst,C.byref(st));ok();lib.ffclos(src,C.byref(st));ok()
   r=res.read_bytes();hr=parse(r)[1];cr=schema(r,hr);assert hr['tableRows']==h['tableRows'] and cr==cols
   original=b[h['data']:h['data']+h['logical']];restored=r[hr['data']:hr['data']+hr['logical']]
   descs=0;fixed=0;offsetSame=0;payloadSame=0
   for i in range(h['tableRows']):
    for c in cols:
     a=h['data']+i*h['rowBytes']+c['offset'];q=hr['data']+i*hr['rowBytes']+c['offset']
     if c['code'] in 'PQ':
      fmt='>ii' if c['code']=='P' else '>qq';n,o=struct.unpack_from(fmt,b,a);n2,o2=struct.unpack_from(fmt,r,q);assert n==n2;descs+=1;offsetSame+=o==o2
      count=width(c['element'],n);p0=h['data']+h['heapOffset']+o;p1=hr['data']+hr['heapOffset']+o2
      assert b[p0:p0+count]==r[p1:p1+count];payloadSame+=1
     else:assert b[a:a+c['size']]==r[q:q+c['size']];fixed+=1
   rows.append(dict(file=filename,original=name,sourceSHA=f['sourceSHA'],compressedSHA=sha(z),compressedBytes=len(z),status='compressed',tileRequested=tile,tileActual=int(m['ZTILELEN']),rows=hz['tableRows'],algorithms=[m['ZCTYP'+str(i)] for i in range(1,len(cols)+1)],originalGeometry=[h['rowBytes'],h['tableRows'],h['heapOffset'],h['heapBytes']],restoredGeometry=[hr['rowBytes'],hr['tableRows'],hr['heapOffset'],hr['heapBytes']],originalRawSHA=sha(original),restoredRawSHA=sha(restored),wholePhysicalExact=original==restored,fixed=fixed,descriptors=descs,offsetSame=offsetSame,payloadSame=payloadSame,originalRawBytes=len(original),restoredRawBytes=len(restored)))
print(json.dumps(rows,separators=(',',':')))
