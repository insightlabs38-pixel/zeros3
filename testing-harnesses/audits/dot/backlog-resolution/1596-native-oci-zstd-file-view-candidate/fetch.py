import hashlib,json,pathlib,urllib.request,urllib.parse,subprocess,sys
p=pathlib.Path(sys.argv[1]);repo='stargz-containers/alpine';digest='0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff';diff='9efc800a28724ad1ee1f3ee2516af1b103633e855a1aec99a8680015d02113b4'
class StripRedirect(urllib.request.HTTPRedirectHandler):
 def redirect_request(self,req,fp,code,msg,headers,newurl):
  new=super().redirect_request(req,fp,code,msg,headers,newurl)
  if new and urllib.parse.urlsplit(req.full_url).netloc!=urllib.parse.urlsplit(newurl).netloc:new.remove_header('Authorization')
  return new
op=urllib.request.build_opener(StripRedirect())
with op.open('https://ghcr.io/token?'+urllib.parse.urlencode({'service':'ghcr.io','scope':'repository:'+repo+':pull'}),timeout=20) as f: token=json.loads(f.read(65536))['token']
req=urllib.request.Request('https://ghcr.io/v2/'+repo+'/blobs/sha256:'+digest,headers={'Authorization':'Bearer '+token})
with op.open(req,timeout=30) as f: raw=f.read(2863043)
assert len(raw)==2863042 and hashlib.sha256(raw).hexdigest()==digest
path=p/(digest+'.zst');path.write_bytes(raw)
proc=subprocess.Popen(['zstd','-q','-d','-c',str(path)],stdout=subprocess.PIPE,stderr=subprocess.PIPE);plain=proc.stdout.read(5843969)
if len(plain)>5843968:proc.kill();proc.wait();raise ValueError('plain bound')
assert proc.wait()==0 and len(plain)==5843968 and hashlib.sha256(plain).hexdigest()==diff
(p/(digest+'.tar')).write_bytes(plain)
print(json.dumps({'repository':repo,'compressed_sha':digest,'compressed_bytes':len(raw),'diffid':diff,'plain_bytes':len(plain),'verified':True},indent=2))
