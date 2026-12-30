import pathlib,sys,json,struct,csv,hashlib
p=pathlib.Path('studies/4823/reference.py').read_text();g={};exec(p[:p.index('\nout=[]')],g);crc32c=g['crc32c'];Ctrl=g['Ctrl'];p=pathlib.Path('studies/4793/reference.py').read_text();g={};exec(p[:p.index('\ndef items')],g);checksum=g['checksum'];sha=lambda b:hashlib.sha256(b).hexdigest();root=pathlib.Path(sys.argv[1]);out=[]
for a in json.load(open('studies/4849/out/source.json')):
 d=root/a['stage'];m={x['file']:x for x in a['files']}
 for f,x in m.items():assert sha((d/f).read_bytes())==x['sourceSHA']
 p=(d/'control.bin').read_bytes();c=Ctrl.from_buffer_copy(p);assert crc32c(p[:288])==c.crc and c.checksums==int(a['checks']);files=[]
 for name in ('heap','index'):
  p=(d/(name+'.bin')).read_bytes();oracle=list(csv.DictReader(open(d/(name+'-pages.csv'))));assert len(oracle)==len(p)//8192;pages=[]
  for i,ro in enumerate(oracle):
   b=p[i*8192:(i+1)*8192];hi,lo,cval,flags,lower,upper,special,ver,prune=struct.unpack_from('<II6HI',b);computed=checksum(b,i)
   assert int(ro['b'])==i and (int(ro['computed'])&65535)==computed
   if a['checks']:assert cval==computed
   else:assert cval==0
   assert (lower,upper,special,ver)==(int(ro['lower']),int(ro['upper']),int(ro['special']),8196)
   pages.append(dict(block=i,sha=sha(b),checksum=cval,computed=computed))
  ranges=[dict(offset=o,count=n,sha=sha(p[o:o+n])) for o,n in [(0,24),(8200,min(100,max(0,len(p)-8200))),(max(0,len(p)-61),61),(0,len(p))] if o+n<=len(p)]
  files.append(dict(name=name,sourceSHA=sha(p),sourceBytes=len(p),pages=pages,ranges=ranges))
 out.append(dict(stage=a['stage'],checksums=c.checksums,controlSHA=sha((d/'control.bin').read_bytes()),files=files))
print(json.dumps(out,separators=(',',':')))
