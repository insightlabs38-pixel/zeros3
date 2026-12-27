"""Actual local Go module download with official checksum database records. No package code execution."""
import contextlib,hashlib,http.server,json,os,pathlib,re,subprocess,tempfile,threading,urllib.parse
root=pathlib.Path('/workspace/scratch/59970b1bf780/zs-theta-modcache/cache/download')
go='/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go'
dest=pathlib.Path(__file__).parent
mods=['golang.org/x/exp@v0.0.0-20250408133849-7e4ce0ab07d0','github.com/twmb/murmur3@v1.1.8','github.com/apache/datasketches-go@v0.2.0']
receipts=[]
for p in sorted((root/'sumdb/sum.golang.org').rglob('*')):
 if p.is_file():
  b=p.read_bytes();receipts.append(dict(path=str(p.relative_to(root)),bytes=len(b),sha256=hashlib.sha256(b).hexdigest()))
for mod in mods:
 name,version=mod.split('@')
 for ext in ['.info','.mod','.zip']:
  p=root/name/'@v'/(version+ext);b=p.read_bytes();receipts.append(dict(path=str(p.relative_to(root)),bytes=len(b),sha256=hashlib.sha256(b).hexdigest()))
(dest/'inputs.json').write_text(json.dumps(receipts,indent=2)+'\n')
class Server(http.server.ThreadingHTTPServer):
 daemon_threads=True
class Handler(http.server.BaseHTTPRequestHandler):
 def log_message(self,*x):pass
 def do_GET(self):
  rel=urllib.parse.unquote(urllib.parse.urlsplit(self.path).path).lstrip('/')
  if any(x in ('','.','..') for x in rel.split('/')):self.send_error(404);return
  p=root/rel; origin='exact';body=None
  if rel=='sumdb/sum.golang.org/supported':body=b'';origin='supported'
  elif p.is_file():body=p.read_bytes()
  elif self.server.prefix and (m:=re.fullmatch(r'(sumdb/sum\.golang\.org/tile/8/[0-9]+/(?:x[0-9]{3}/)*[0-9]{3})\.p/([0-9]+)',rel)):
   base=root/m[1];w=int(m[2]);candidates=[(256,base)] if base.is_file() else []
   partial=pathlib.Path(str(base)+'.p')
   if partial.is_dir():
    candidates.extend((int(q.name),q) for q in partial.iterdir() if q.is_file() and q.name.isdigit())
   for width,q in sorted(candidates):
    if 0<w<=width<=256 and len(b:=q.read_bytes())==width*32:
     body=b[:w*32];origin='hash-tile-prefix';break
  if body is None:
   status=404;self.send_error(status);n=0
  else:
   status=200;self.send_response(status);self.send_header('Content-Length',str(len(body)));self.end_headers();self.wfile.write(body);n=len(body)
  self.server.trace.append(dict(path=rel,status=status,source=origin,bytes=n))
results=[]
for prefix in [False,True]:
 for sequential in [False,True]:
  with Server(('127.0.0.1',0),Handler) as srv:
   srv.prefix=prefix;srv.trace=[];thread=threading.Thread(target=srv.serve_forever,daemon=True);thread.start()
   try:
    with contextlib.ExitStack() as stack:
     common=stack.enter_context(tempfile.TemporaryDirectory(dir='/tmp')) if sequential else None
     for mod in mods:
      scratch=common or stack.enter_context(tempfile.TemporaryDirectory(dir='/tmp'))
      env=dict(os.environ,GOENV='off',GOTOOLCHAIN='local',GOPATH=scratch+'/gopath',GOMODCACHE=scratch+'/modcache',GOCACHE=scratch+'/gocache',GOPROXY=f'http://127.0.0.1:{srv.server_port}',GOSUMDB='sum.golang.org',GONOSUMDB='none',GONOPROXY='none',GOPRIVATE='',GOWORK='off',GOFLAGS='',NO_PROXY='127.0.0.1,localhost')
      before=len(srv.trace)
      p=subprocess.run([go,'mod','download','-json',mod],cwd=scratch,env=env,capture_output=True,text=True,timeout=60)
      try:q=json.loads(p.stdout)
      except Exception:q={'output':p.stdout}
      # Normalize scratch paths, keep output hashes and error exactly meaningful.
      q={k:v for k,v in q.items() if k in ('Path','Version','Sum','GoModSum','Error','Origin','output')}
      r=dict(prefix=prefix,sequential=sequential,module=mod,exit=p.returncode,result=q,trace=srv.trace[before:],stderr=p.stderr)
      results.append(r);print(json.dumps(r),flush=True)
   finally:srv.shutdown();thread.join()
(dest/'results.json').write_text(json.dumps(results,indent=2)+'\n')
