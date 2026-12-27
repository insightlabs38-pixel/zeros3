import base64,hashlib,http.server,json,os,pathlib,subprocess,tempfile,threading,urllib.parse
parent=pathlib.Path('/tmp/zs-resume/studies/2182');d=pathlib.Path(__file__).parent
manifest=json.loads((parent/'manifest.json').read_text());npmbin='/opt/codex/runtimes/codex-primary-runtime/dependencies/node/bin/npm'
class H(http.server.BaseHTTPRequestHandler):
 def log_message(self,*a):pass
 def do_GET(self):
  path=urllib.parse.unquote(urllib.parse.urlsplit(self.path).path);b=None
  if path.startswith('/npm/'):
   path2=path[len('/npm'):]
   for q in manifest:
    if urllib.parse.unquote(urllib.parse.urlparse(q['public_url']).path)==path2:b=(parent/'tar'/q['file']).read_bytes();break
  self.server.trace.append(dict(path=path,status=200 if b else 404,bytes=len(b) if b else 0))
  if b is None:self.send_error(404);return
  self.send_response(200);self.send_header('Content-Length',str(len(b)));self.end_headers();self.wfile.write(b)
results=[]
for project in ['colors','combined']:
 with http.server.ThreadingHTTPServer(('127.0.0.1',0),H) as srv,tempfile.TemporaryDirectory(dir='/tmp') as tmp:
  srv.trace=[];th=threading.Thread(target=srv.serve_forever,daemon=True);th.start()
  try:
   q=pathlib.Path(tmp);p=parent/project;lock=(p/'package-lock.json').read_bytes();(q/'package-lock.json').write_bytes(lock);(q/'package.json').write_bytes((p/'package.json').read_bytes())
   e=dict(os.environ,npm_config_registry=f'http://127.0.0.1:{srv.server_port}/npm/',npm_config_cache=str(q/'cache'),npm_config_userconfig=str(q/'empty.npmrc'),npm_config_globalconfig=str(q/'empty-global.npmrc'),npm_config_audit='false',npm_config_fund='false',npm_config_ignore_scripts='true',npm_config_update_notifier='false',npm_config_fetch_retries='0',npm_config_fetch_timeout='15000',npm_config_loglevel='error',NO_PROXY='127.0.0.1,localhost',npm_config_proxy='http://127.0.0.1:9',npm_config_https_proxy='http://127.0.0.1:9',HTTP_PROXY='http://127.0.0.1:9',HTTPS_PROXY='http://127.0.0.1:9',ALL_PROXY='http://127.0.0.1:9')
   x=subprocess.run([npmbin,'ci','--ignore-scripts','--no-audit','--no-fund'],cwd=q,env=e,capture_output=True,text=True,timeout=90)
   assert (q/'package-lock.json').read_bytes()==lock
   z=dict(project=project,exit=x.returncode,stdout=x.stdout,stderr=x.stderr,trace=srv.trace,lock_sha256=hashlib.sha256(lock).hexdigest());results.append(z);print(json.dumps(z),flush=True)
  finally:srv.shutdown();th.join()
(d/'results.json').write_text(json.dumps(results,indent=2)+'\n');assert all(x['exit']==0 for x in results)
