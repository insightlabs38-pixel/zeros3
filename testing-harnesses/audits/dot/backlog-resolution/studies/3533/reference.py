import pathlib,sys,json,hashlib,subprocess,os,tempfile
base=pathlib.Path(sys.argv[1]);sif=base/'zs-sif3530';sq=base/'zs-squashfs3511';er=base/'zs-erofs3448'
refs=json.load(open(pathlib.Path(__file__).parent.parent/'3530/out/result.json'))
def digest(f):
 h=hashlib.sha256();n=0
 while b:=f.read(1<<20):h.update(b);n+=len(b)
 return n,h.hexdigest()
rows=[]
for x in refs:
 image=sif/(x['Profile']+'-a.sif')
 for d in x['Items']:
  if d['FSType'] not in (1,4):continue
  hold=d['Name'] in ('science.sqfs','data.sqfs')
  root=er/('hybrid3495-holdout' if hold else 'source')
  with tempfile.TemporaryDirectory(dir=base) as tmp:
   p=pathlib.Path(tmp)/'selected';out=pathlib.Path(tmp)/'out'
   with p.open('wb') as f:subprocess.run([str(sif/'root/usr/bin/siftool'),'dump',str(d['ID']),str(image)],stdout=f,check=True)
   with p.open('rb') as f:assert digest(f)==(d['Size'],d['SHA256'])
   if d['FSType']==4:
    out.mkdir();subprocess.run([str(er/'root/usr/bin/fsck.erofs'),'--extract='+str(out),'--xattrs','--no-preserve-owner',str(p)],stdout=subprocess.DEVNULL,stderr=subprocess.PIPE,check=True)
   files=['large.bin','nested/hard.bin','repeat.bin','tail.bin','tiny.txt','empty']
   if hold:files.append('large-sparse.bin')
   checked=[]
   for name in files:
    with (root/name).open('rb') as f:expected=digest(f)
    if d['FSType']==1:
     proc=subprocess.Popen([str(sq/'root/usr/bin/sqfscat'),str(p),name],env=dict(os.environ,LD_LIBRARY_PATH=str(sq/'root/usr/lib/x86_64-linux-gnu')),stdout=subprocess.PIPE,stderr=subprocess.PIPE)
     actual=digest(proc.stdout);assert proc.wait()==0,proc.stderr.read()
    else:
     with (out/name).open('rb') as f:actual=digest(f)
    assert actual==expected,(x['Profile'],d['ID'],name,actual,expected)
    checked.append({'path':name,'bytes':actual[0],'sha256':actual[1]})
   rows.append({'profile':x['Profile'],'id':d['ID'],'offset':d['Offset'],'partition_bytes':d['Size'],'partition_sha256':d['SHA256'],'filesystem':'SquashFS' if d['FSType']==1 else 'explicit raw EROFS','files':checked})
print(json.dumps(rows,indent=2))
