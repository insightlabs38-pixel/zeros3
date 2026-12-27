"""Offline exact public Go checksum database proof closure, across all orders of three real modules."""
import hashlib,http.server,itertools,json,os,pathlib,subprocess,tempfile,threading,urllib.parse
root=pathlib.Path('/workspace/scratch/59970b1bf780/zs-theta-modcache/cache/download')
go='/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go'
d=pathlib.Path(__file__).parent
r=json.loads((d.parent/'2173/results.json').read_text())
mods=sorted({x['module'] for x in r})
# Pinned full authenticated records only; no invented proof data.
used={a['path'] for x in r if not x['prefix'] and not x['sequential'] for a in x['trace'] if a['status']==200}
used.discard('sumdb/sum.golang.org/supported')
allcached={str(q.relative_to(root)) for q in (root/'sumdb/sum.golang.org').rglob('*') if q.is_file()}
modulefiles={q for q in used if not q.startswith('sumdb/')}
full=modulefiles|allcached
class Handler(http.server.BaseHTTPRequestHandler):
 def log_message(self,*x):pass
 def do_GET(self):
  rel=urllib.parse.unquote(urllib.parse.urlsplit(self.path).path).lstrip('/')
  if rel=='sumdb/sum.golang.org/supported':body=b''
  elif rel in self.server.allowed:body=(root/rel).read_bytes()
  else:
   self.server.missing.add(rel);self.send_error(404);return
  self.server.trace.add(rel);self.send_response(200);self.send_header('Content-Length',str(len(body)));self.end_headers();self.wfile.write(body)
def panel(allowed,label):
 results=[];new=set()
 for order in itertools.permutations(mods):
  with http.server.ThreadingHTTPServer(('127.0.0.1',0),Handler) as srv,tempfile.TemporaryDirectory(dir='/tmp') as scratch:
   srv.trace=set();srv.missing=set();srv.allowed=allowed
   thread=threading.Thread(target=srv.serve_forever,daemon=True);thread.start()
   try:
    env=dict(os.environ,GOENV='off',GOTOOLCHAIN='local',GOPATH=scratch+'/gopath',GOMODCACHE=scratch+'/modcache',GOCACHE=scratch+'/gocache',GOPROXY=f'http://127.0.0.1:{srv.server_port}',GOSUMDB='sum.golang.org',GONOSUMDB='none',GONOPROXY='none',GOPRIVATE='',GOWORK='off',GOFLAGS='',NO_PROXY='127.0.0.1,localhost')
    out=[]
    for mod in order:
     p=subprocess.run([go,'mod','download','-json',mod],cwd=scratch,env=env,capture_output=True,text=True,timeout=60)
     try:x=json.loads(p.stdout)
     except Exception:x={}
     out.append(dict(module=mod,exit=p.returncode,sum=x.get('Sum'),modsum=x.get('GoModSum'),error=x.get('Error')))
    row=dict(label=label,order=order,results=out,used=sorted(srv.trace),missing=sorted(srv.missing));results.append(row);new|=srv.trace
    print(json.dumps(row),flush=True)
   finally:srv.shutdown();thread.join()
 return results,new
base,first=panel(used,'fresh-only-union')
allorders,actual=panel(full,'all-cached')
actual.discard('sumdb/sum.golang.org/supported');final,again=panel(actual,'all-order-union')
def summary(paths):
 records=[p for p in paths if p.startswith('sumdb/')];return dict(count=len(records),bytes=sum((root/p).stat().st_size for p in records))
z=dict(fresh=summary(used),all_cached=summary(full),all_order_union=summary(actual),fresh_ok=sum(x['exit']==0 for r in base for x in r['results']),all_cached_ok=sum(x['exit']==0 for r in allorders for x in r['results']),all_order_union_ok=sum(x['exit']==0 for r in final for x in r['results']),paths=[dict(path=p,sha256=hashlib.sha256((root/p).read_bytes()).hexdigest(),bytes=(root/p).stat().st_size) for p in sorted(actual)],runs=base+allorders+final)
(d/'results.json').write_text(json.dumps(z,indent=2)+'\n');print(json.dumps({k:v for k,v in z.items() if k not in ('paths','runs')}))
assert z['all_order_union_ok']==18
