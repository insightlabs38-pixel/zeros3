"""Cargo sparse mirror reference using public cached crates/index only; no package code executed."""
import hashlib,http.server,json,os,pathlib,subprocess,tempfile,threading,tomllib,urllib.parse
root=pathlib.Path('/workspace/scratch/59970b1bf780/.ravel-toolchain')
cache=next((root/'cargo/registry/cache').iterdir());index=next((root/'cargo/registry/index').iterdir())/'.cache'
cargo=root/'rustup/toolchains/1.85.1-x86_64-unknown-linux-gnu/bin/cargo'; binpath=str(cargo.parent)
d=pathlib.Path(__file__).parent
rows={};allrows={};receipts={}
for p in sorted(index.rglob('*')):
 if not p.is_file():continue
 b=p.read_bytes()
 if b[:5]!=b'\x03\x02\x00\x00\x00':continue
 parts=b[5:].split(b'\0'); assert parts[-1]==b''; pairs=parts[1:-1]; assert len(pairs)%2==0
 key=str(p.relative_to(index));selected=[]
 for version,raw in zip(pairs[::2],pairs[1::2]):
  x=json.loads(raw);assert x['vers']==version.decode()
  crate=cache/(x['name']+'-'+x['vers']+'.crate')
  if not crate.is_file():continue
  body=crate.read_bytes();sha=hashlib.sha256(body).hexdigest();assert sha==x['cksum']
  selected.append(raw); receipts[(x['name'],x['vers'])]=dict(name=x['name'],version=x['vers'],sha256=sha,bytes=len(body),index=key,record=raw.decode(),url=f'https://static.crates.io/crates/{x["name"]}/{crate.name}')
 if selected:rows[key]=selected
 allrows[key]=pairs[1::2]
class Handler(http.server.BaseHTTPRequestHandler):
 def log_message(self,*args):pass
 def do_GET(self):
  p=urllib.parse.unquote(urllib.parse.urlsplit(self.path).path).lstrip('/');body=None
  if p=='index/config.json':body=json.dumps(dict(dl=f'http://127.0.0.1:{self.server.server_port}/crate/{{crate}}/{{version}}',api=None)).encode()
  elif p.startswith('index/'):
   arr=self.server.rows.get(p[6:]);body=b'\n'.join(arr)+b'\n' if arr else None
  elif p.startswith('crate/'):
   parts=p.split('/')
   if len(parts)==3 and (parts[1],parts[2]) in receipts and (parts[1],parts[2]) in self.server.allowed:
    body=(cache/(parts[1]+'-'+parts[2]+'.crate')).read_bytes()
  status=200 if body is not None else 404
  self.server.trace.append(dict(path=p,status=status,bytes=len(body) if body is not None else 0))
  if body is None:self.send_error(404);return
  self.send_response(200);self.send_header('Content-Length',str(len(body)));self.end_headers();self.wfile.write(body)
projects={
 'serde':'serde_json = "=1.0.140"\nserde = { version="=1.0.219", features=["derive"] }\nitoa="=1.0.19"\nryu="=1.0.23"\n',
 'combined':'blake3="=1.6.1"\nbytes="=1.12.2"\nserde_json="=1.0.140"\nserde={version="=1.0.228",features=["derive"]}\n'
}
def run(label,proj,dep,rows,allowed,lock=None):
 with http.server.ThreadingHTTPServer(('127.0.0.1',0),Handler) as srv,tempfile.TemporaryDirectory(dir='/tmp') as tmp:
  srv.rows=rows;srv.allowed=allowed;srv.trace=[];th=threading.Thread(target=srv.serve_forever,daemon=True);th.start()
  try:
   p=pathlib.Path(tmp);(p/'src').mkdir();(p/'src/lib.rs').write_text('pub fn placeholder() {}\n')
   (p/'Cargo.toml').write_text('[package]\nname="offline-probe"\nversion="0.0.0"\nedition="2021"\nrust-version="1.85"\n[dependencies]\n'+dep)
   (p/'.cargo').mkdir();(p/'.cargo/config.toml').write_text('[source.crates-io]\nreplace-with="offline-mirror"\n[source.offline-mirror]\nregistry="sparse+http://127.0.0.1:'+str(srv.server_port)+'/index/"\n')
   env=dict(os.environ,CARGO_HOME=str(p/'home'),RUSTC=binpath+'/rustc',PATH=binpath+':'+os.environ['PATH'],CARGO_NET_RETRY='0',CARGO_HTTP_TIMEOUT='15',NO_PROXY='127.0.0.1,localhost',CARGO_TERM_COLOR='never')
   if lock is not None:(p/'Cargo.lock').write_bytes(lock)
   commands=[['generate-lockfile'],['fetch','--locked']] if lock is None else [['fetch','--locked'],['fetch','--locked','--offline']]
   out=[]
   for cmd in commands:
    a=subprocess.run([str(cargo),*cmd],cwd=p,env=env,capture_output=True,text=True,timeout=120)
    out.append(dict(command=cmd,exit=a.returncode,stderr=a.stderr,stdout=a.stdout))
    if a.returncode:break
   b=(p/'Cargo.lock').read_bytes() if (p/'Cargo.lock').exists() else b''
   if lock is not None: assert b==lock
   crates={}
   for q in (p/'home/registry/cache').rglob('*.crate') if (p/'home/registry/cache').exists() else []:crates[q.name]=hashlib.sha256(q.read_bytes()).hexdigest()
   result=dict(project=proj,label=label,commands=out,index_bytes=sum(x['bytes'] for x in srv.trace if x['path'].startswith('index/')),crate_bytes=sum(x['bytes'] for x in srv.trace if x['path'].startswith('crate/')),trace=srv.trace,lock_sha=hashlib.sha256(b).hexdigest(),crates=crates)
   print(json.dumps(result),flush=True);return result,b
  finally:srv.shutdown();th.join()
results=[];manifest={}
for name,dep in projects.items():
 a,lock=run('available-cache-index',name,dep,rows,set(receipts))
 results.append(a)
 if any(x['exit']!=0 for x in a['commands']):continue
 entries=tomllib.loads(lock.decode())['package'];need={(x['name'],x['version']) for x in entries if 'checksum' in x}
 for x in entries:
  if 'checksum' in x:assert receipts[x['name'],x['version']]['sha256']==x['checksum']
 (d/(name+'.Cargo.lock')).write_bytes(lock)
 (d/(name+'.Cargo.toml')).write_text('[package]\nname="offline-probe"\nversion="0.0.0"\nedition="2021"\nrust-version="1.85"\n[dependencies]\n'+dep)
 reduced={}
 for k in sorted(need):
  x=receipts[k];reduced.setdefault(x['index'],[]).append(x['record'].encode());manifest[k]=x
 # Full index rows then exact locked subset, no replacement bytes changed.
 for label,ix,allowed in [('full-public-cached-index',allrows,set(receipts)),('locked-only-index',reduced,need)]:
  b,again=run(label,name,dep,ix,allowed,lock);results.append(b)
  assert b['lock_sha']==a['lock_sha']
  for k in need:
   x=receipts[k];crate=x['name']+'-'+x['version']+'.crate'
   if all(y['exit']==0 for y in b['commands']):assert b['crates'][crate]==x['sha256']
(d/'results.json').write_text(json.dumps(results,indent=2)+'\n')
(d/'manifest.json').write_text(json.dumps(list(manifest.values()),indent=2)+'\n')
assert len(results)==6 and all(all(y['exit']==0 for y in x['commands']) for x in results)
