"""Public immutable OCI fixture recovery; verify every byte before use."""
import hashlib,json,pathlib,urllib.request,urllib.parse,subprocess,sys
root=pathlib.Path(sys.argv[1]);root.mkdir(parents=True,exist_ok=True)
gzipout=pathlib.Path(sys.argv[2]);gzipout.parent.mkdir(parents=True,exist_ok=True)
repo='stargz-containers/alpine'
manifest='e7a15ac417a13d1df055ab76d1bde8781254de89c770c5990f205b11b83990b6'
config='49dd92c9fa44bdb94958f96f88ac51e95dc7b64ae5b934775619eb98624d6009'
layer='0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff'
diff='9efc800a28724ad1ee1f3ee2516af1b103633e855a1aec99a8680015d02113b4'
gz='470d7c989b62f1717a80d98d336793df663f9cb7b7a7b8fe244ac5181a789e80'
class StripRedirect(urllib.request.HTTPRedirectHandler):
 def redirect_request(self,req,fp,code,msg,headers,newurl):
  new=super().redirect_request(req,fp,code,msg,headers,newurl)
  if new and urllib.parse.urlsplit(req.full_url).netloc!=urllib.parse.urlsplit(newurl).netloc:new.remove_header('Authorization')
  return new
op=urllib.request.build_opener(StripRedirect());token=None
def sha(b):return hashlib.sha256(b).hexdigest()
def fetch(kind,h,path,limit,exact=None):
 global token
 if path.exists():
  b=path.read_bytes()
 else:
  if token is None:
   with op.open('https://ghcr.io/token?'+urllib.parse.urlencode({'service':'ghcr.io','scope':'repository:'+repo+':pull'}),timeout=20) as f:token=json.loads(f.read(65536))['token']
  req=urllib.request.Request(f'https://ghcr.io/v2/{repo}/{kind}/sha256:{h}',headers={'Authorization':'Bearer '+token,'Accept':'application/vnd.oci.image.manifest.v1+json'})
  with op.open(req,timeout=45) as f:b=f.read(limit+1)
  assert len(b)<=limit and sha(b)==h and (exact is None or len(b)==exact)
  path.write_bytes(b)
 assert len(b)<=limit and sha(b)==h and (exact is None or len(b)==exact)
 return b
m=json.loads(fetch('manifests',manifest,root/(manifest+'.json'),1<<20))
assert m['config']['digest']=='sha256:'+config and m['layers'][0]['digest']=='sha256:'+layer
c=json.loads(fetch('blobs',config,root/(config+'.json'),1<<20,m['config']['size']))
assert c['rootfs']['diff_ids']==['sha256:'+diff]
compressed=root/(layer+'.zst');fetch('blobs',layer,compressed,2863042,2863042)
tar=root/(layer+'.tar')
if not tar.exists():
 proc=subprocess.Popen(['zstd','-q','-d','-c',str(compressed)],stdout=subprocess.PIPE,stderr=subprocess.PIPE)
 b=proc.stdout.read(5843969)
 if len(b)>5843968:proc.kill();proc.wait();raise RuntimeError('decoded bound')
 assert proc.wait()==0 and len(b)==5843968 and sha(b)==diff
 tar.write_bytes(b)
assert len(tar.read_bytes())==5843968 and sha(tar.read_bytes())==diff
if not gzipout.exists():
 p=subprocess.run(['gzip','-n','-6','-c',str(tar)],check=True,stdout=subprocess.PIPE)
 assert len(p.stdout)==2716420 and sha(p.stdout)==gz
 gzipout.write_bytes(p.stdout)
assert gzipout.stat().st_size==2716420 and sha(gzipout.read_bytes())==gz
print('exact manifest, config, compressed layer, DiffID and GNU gzip 1.13 fixture verified')
