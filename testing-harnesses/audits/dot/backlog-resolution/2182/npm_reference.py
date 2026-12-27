"""Actual npm lockfile v3, public registry metadata/tarballs and owned loopback no-script install."""
import base64,hashlib,http.server,json,os,pathlib,subprocess,tempfile,threading,urllib.parse,urllib.request
d=pathlib.Path(__file__).parent;cache=d/'tar';cache.mkdir(exist_ok=True)
npm='/opt/codex/runtimes/codex-primary-runtime/dependencies/node/bin/npm'
projects={'colors':{'chalk':'4.1.2','minimist':'1.2.8','picocolors':'1.1.1'},'combined':{'chalk':'4.1.2','semver':'7.7.2','@types/semver':'7.7.0','yaml':'2.8.1'}}
manifest={};packuments={};locks={}
def cfg(tmp,registry,blocked=False):
 e=dict(os.environ,npm_config_registry=registry,npm_config_cache=str(pathlib.Path(tmp)/'cache'),npm_config_userconfig=str(pathlib.Path(tmp)/'empty.npmrc'),npm_config_globalconfig=str(pathlib.Path(tmp)/'empty-global.npmrc'),npm_config_audit='false',npm_config_fund='false',npm_config_ignore_scripts='true',npm_config_update_notifier='false',npm_config_fetch_retries='0',npm_config_fetch_timeout='30000',npm_config_loglevel='error',NO_PROXY='127.0.0.1,localhost')
 if blocked:e.update(npm_config_proxy='http://127.0.0.1:9',npm_config_https_proxy='http://127.0.0.1:9',HTTP_PROXY='http://127.0.0.1:9',HTTPS_PROXY='http://127.0.0.1:9',ALL_PROXY='http://127.0.0.1:9')
 return e
for name,deps in projects.items():
 p=d/name;p.mkdir(exist_ok=True);(p/'package.json').write_text(json.dumps({'name':'zeros3-offline-'+name,'version':'1.0.0','private':True,'dependencies':deps},indent=2)+'\n')
 if not (p/'package-lock.json').exists():
  with tempfile.TemporaryDirectory(dir='/tmp') as tmp:
   x=subprocess.run([npm,'install','--package-lock-only','--ignore-scripts','--no-audit','--no-fund'],cwd=p,env=cfg(tmp,'https://registry.npmjs.org/'),capture_output=True,text=True,timeout=120)
   print('lock preparation',name,x.returncode,x.stdout,x.stderr,flush=True);assert x.returncode==0
 b=(p/'package-lock.json').read_bytes();o=json.loads(b);assert o['lockfileVersion']==3;locks[name]=(p,b,o)
 for path,v in o['packages'].items():
  if not path:continue
  key=path.rsplit('node_modules/',1)[-1];ver=v['version'];url=v['resolved'];integ=v['integrity'];assert urllib.parse.urlparse(url).hostname=='registry.npmjs.org'
  if (key,ver) in manifest:continue
  encoded=urllib.parse.quote(key,safe='')
  with urllib.request.urlopen(f'https://registry.npmjs.org/{encoded}/{ver}',timeout=30) as r:m=json.load(r)
  assert m['name']==key and m['version']==ver and m['dist']['integrity']==integ and m['dist']['tarball']==url
  f=cache/(key.replace('/','__')+'-'+ver+'.tgz')
  if not f.exists():
   with urllib.request.urlopen(url,timeout=30) as r:f.write_bytes(r.read())
  body=f.read_bytes();alg,digest=integ.split('-',1);assert alg=='sha512' and base64.b64encode(hashlib.sha512(body).digest()).decode()==digest
  row=dict(name=key,version=ver,public_url=url,integrity=integ,sha256=hashlib.sha256(body).hexdigest(),bytes=len(body),file=f.name)
  # Preserve installation fields only; do not copy unrelated registrant metadata.
  fields=['name','version','dependencies','optionalDependencies','peerDependencies','peerDependenciesMeta','engines','os','cpu','bin','deprecated','dist','hasInstallScript','_hasShrinkwrap']
  m={k:m[k] for k in fields if k in m};m['dist']={k:m['dist'][k] for k in ['tarball','integrity','shasum'] if k in m['dist']}
  row['record']=m;manifest[(key,ver)]=row
(d/'manifest.json').write_text(json.dumps(list(manifest.values()),indent=2)+'\n')
class H(http.server.BaseHTTPRequestHandler):
 def log_message(self,*x):pass
 def do_GET(self):
  p=urllib.parse.unquote(urllib.parse.urlsplit(self.path).path);body=None;ct='application/octet-stream'
  for q in manifest.values():
   if q['name'] in self.server.allowed and p==urllib.parse.unquote(urllib.parse.urlparse(q['public_url']).path):
    body=(cache/q['file']).read_bytes();break
  if body is None and self.server.metadata and p.lstrip('/') in self.server.allowed:
   name=p.lstrip('/');v={}
   for q in manifest.values():
    if q['name']==name:
     m=json.loads(json.dumps(q['record']));m['dist']['tarball']=f'http://127.0.0.1:{self.server.server_port}'+urllib.parse.urlparse(q['public_url']).path;v[q['version']]=m
   if v:body=json.dumps(dict(name=name,versions=v,**{'dist-tags':{'latest':sorted(v)[-1]}})).encode();ct='application/json'
  status=200 if body is not None else 404
  self.server.trace.append(dict(path=p,status=status,bytes=len(body) if body else 0))
  if body is None:self.send_error(404);return
  self.send_response(200);self.send_header('Content-Length',str(len(body)));self.send_header('Content-Type',ct);self.end_headers();self.wfile.write(body)
results=[]
for name,(p,b,o) in locks.items():
 allowed={k.rsplit('node_modules/',1)[-1] for k in o['packages'] if k}
 for metadata in [False,True]:
  with http.server.ThreadingHTTPServer(('127.0.0.1',0),H) as srv,tempfile.TemporaryDirectory(dir='/tmp') as tmp:
   srv.allowed=allowed;srv.metadata=metadata;srv.trace=[];thread=threading.Thread(target=srv.serve_forever,daemon=True);thread.start()
   try:
    q=pathlib.Path(tmp);(q/'package.json').write_bytes((p/'package.json').read_bytes());(q/'package-lock.json').write_bytes(b)
    url=f'http://127.0.0.1:{srv.server_port}/';env=cfg(tmp,url,True)
    x=subprocess.run([npm,'ci','--ignore-scripts','--no-audit','--no-fund'],cwd=q,env=env,capture_output=True,text=True,timeout=100)
    assert (q/'package-lock.json').read_bytes()==b
    selected=[]
    if x.returncode==0:
     for path,v in o['packages'].items():
      if not path:continue
      pkg=json.loads((q/path/'package.json').read_text());assert pkg['version']==v['version'];selected.append(dict(path=path,name=pkg['name'],version=pkg['version']))
    z=dict(project=name,metadata=metadata,exit=x.returncode,stdout=x.stdout,stderr=x.stderr,lock_sha256=hashlib.sha256(b).hexdigest(),installed=selected,trace=srv.trace)
    results.append(z);print(json.dumps(z),flush=True)
   finally:srv.shutdown();thread.join()
(d/'results.json').write_text(json.dumps(results,indent=2)+'\n')
assert all(x['exit']==0 for x in results)
