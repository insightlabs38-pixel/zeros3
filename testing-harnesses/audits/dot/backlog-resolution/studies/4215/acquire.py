import concurrent.futures,hashlib,json,pathlib,subprocess,sys
root=pathlib.Path(sys.argv[1]);rows=json.loads(pathlib.Path(__file__).with_name('sources.json').read_text())
def work(x):
 p=root/x['local'];p.parent.mkdir(parents=True,exist_ok=True)
 def ok():
  if not p.is_file() or p.stat().st_size!=x['size']:return False
  b=p.read_bytes();return hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()==x['git']
 if not ok():
  url=f"https://raw.githubusercontent.com/{x['repo']}/{x['rev']}/{x['path']}"
  tmp=p.with_suffix(p.suffix+'.tmp');subprocess.run(['curl','-fsSL','--retry','2','--max-time','90',url,'-o',str(tmp)],check=True);tmp.replace(p)
 assert ok(),x
 return hashlib.sha256(p.read_bytes()).hexdigest(),x['local']
with concurrent.futures.ThreadPoolExecutor(4) as ex:
 for sha,name in ex.map(work,rows):print(sha+'  '+name)
