import pathlib,sys,os,subprocess,tempfile,json,hashlib,struct
root=pathlib.Path(__file__).resolve().parent.parent
exec(compile((root/'3432/inspect.py').read_text().split('base=pathlib.Path(sys.argv[1]);')[0],'fat_reference','exec'))
base=pathlib.Path(sys.argv[1]);d=base/'zs-fat3433';d.mkdir(exist_ok=True);tools=base/'zs-fat3429/root'
env=dict(os.environ,PATH=f'{tools}/usr/bin:{tools}/usr/sbin:'+os.environ['PATH'],LC_ALL='C.UTF-8')
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def generate(folder):
 meta=json.loads(subprocess.check_output([sys.executable,str(root/'3433/one.py'),str(base),str(folder)]))
 result=[]
 for m in meta['receipts']:
  p=folder/m['file'];x=FAT(p);report=x.report();slots=x.dir_slots;x.f.close()
  # Controlled producer normalization only: DOS timestamp fields in live
  # and deleted short entries, never LFN slots or directory payload bytes.
  date=((2021-1980)<<9)|(1<<5)|7;tm=(1<<11)|(13<<5)|10
  with p.open('r+b')as f:
   for off,attr,first in slots:
    if attr==0x0f:continue
    f.seek(off+13);f.write(bytes([0])+struct.pack('<HHH',tm,date,date));f.seek(off+22);f.write(struct.pack('<HH',tm,date))
  subprocess.run(['fsck.fat','-n',str(p)],env=env,capture_output=True,check=True)
  y=FAT(p);r=y.report();y.f.close()
  for expected in m['rows']:
   q=next(z for z in r['records']if z['path']==expected['path']);assert q['sha']==expected['sha'] and q['size']==expected['size']
   with tempfile.TemporaryDirectory(dir=folder)as t:
    out=pathlib.Path(t)/'out';subprocess.run(['mcopy','-i',str(p),'::/'+q['path'],str(out)],env=env,capture_output=True,check=True);assert sha(out)==q['sha']
  result.append(dict(file=p.name,wire_sha=sha(p),format=r['format'],cluster=r['cluster'],records=r['records'],normalized_slots=len(slots)))
 return result
first=generate(d)
with tempfile.TemporaryDirectory(dir=d)as t:second=generate(pathlib.Path(t))
assert first==second,(first,second)
print(json.dumps(dict(receipts=first,replay='two actual fresh mtools FAT12/16/32 producers exact after DOS clock-only normalization'),indent=2,ensure_ascii=False))
