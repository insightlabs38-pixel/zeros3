import hashlib,json,pathlib,urllib.request,urllib.parse,urllib.error,subprocess,sys
p=pathlib.Path(__file__).parent;data=pathlib.Path('/tmp/zs-oci1055-corpus')
repo='stargz-containers/alpine';tag='3.10.2-zstdchunked'
accept=', '.join(['application/vnd.oci.image.index.v1+json','application/vnd.docker.distribution.manifest.list.v2+json','application/vnd.oci.image.manifest.v1+json','application/vnd.docker.distribution.manifest.v2+json'])
class StripRedirect(urllib.request.HTTPRedirectHandler):
 def redirect_request(self,req,fp,code,msg,headers,newurl):
  new=super().redirect_request(req,fp,code,msg,headers,newurl)
  if new and urllib.parse.urlsplit(req.full_url).netloc!=urllib.parse.urlsplit(newurl).netloc:new.remove_header('Authorization')
  return new
op=urllib.request.build_opener(StripRedirect())
def request(url,headers,lim):
 with op.open(urllib.request.Request(url,headers=headers),timeout=20) as f:
  raw=f.read(lim+1);assert len(raw)<=lim;return raw,f.headers
def dig(b):return 'sha256:'+hashlib.sha256(b).hexdigest()
receipt={'repo':repo,'tag':tag}
try:
 raw,_=request('https://ghcr.io/token?'+urllib.parse.urlencode({'service':'ghcr.io','scope':'repository:'+repo+':pull'}),{},65536)
 token=json.loads(raw)['token']
 def obj(kind,ref,lim,expected=None):
  raw,h=request('https://ghcr.io/v2/'+repo+'/'+kind+'/'+ref,{'Authorization':'Bearer '+token,'Accept':accept},lim)
  d=dig(raw);advertised=h.get('Docker-Content-Digest');assert not advertised or advertised==d
  if expected is not None:assert expected==d
  return raw,d
 raw,d=obj('manifests',tag,4<<20);receipt['tag_digest']=d;(p/(d[7:]+'.json')).write_bytes(raw);m=json.loads(raw)
 if 'manifests' in m:
  x=[a for a in m['manifests'] if a.get('platform',{}).get('os')=='linux' and a.get('platform',{}).get('architecture')=='amd64'];assert len(x)==1
  v=x[0];raw,d=obj('manifests',v['digest'],4<<20,v['digest']);assert len(raw)==v['size'];(p/(d[7:]+'.json')).write_bytes(raw);m=json.loads(raw)
 receipt['manifest_digest']=d
 cfg=m['config'];raw,d=obj('blobs',cfg['digest'],4<<20,cfg['digest']);assert len(raw)==cfg['size'];(p/(d[7:]+'.json')).write_bytes(raw)
 diff=json.loads(raw)['rootfs']['diff_ids'];assert len(diff)==len(m['layers'])
 receipt['layers']=[]
 for i,l in enumerate(m['layers']):
  rec={'digest':l['digest'],'bytes':l['size'],'media':l['mediaType'],'diffid':diff[i],'annotations':{k:v for k,v in l.get('annotations',{}).items() if k.startswith('io.containers.zstd-chunked.')}}
  if l['mediaType']=='application/vnd.oci.image.layer.v1.tar+zstd' and l['size']<=8<<20:
   b,d=obj('blobs',l['digest'],8<<20,l['digest']);assert len(b)==l['size'];f=data/(d[7:]+'.zst');f.write_bytes(b)
   # Bounded external decode. Never extract or execute any tar member.
   proc=subprocess.Popen(['zstd','-q','-d','-c',str(f)],stdout=subprocess.PIPE,stderr=subprocess.PIPE)
   plain=proc.stdout.read((64<<20)+1)
   if len(plain)>64<<20:proc.kill();proc.wait();raise ValueError('plain bound')
   assert proc.wait()==0 and dig(plain)==diff[i]
   (data/(d[7:]+'.tar')).write_bytes(plain);rec.update(decoded_bytes=len(plain),status='exact')
  else:rec.update(status='not_selected')
  receipt['layers'].append(rec)
 receipt['status']='complete'
except urllib.error.HTTPError as e:receipt.update(status='http_unavailable',code=e.code)
except (TimeoutError,urllib.error.URLError) as e:receipt.update(status='network_unavailable',error_type=type(e).__name__)
print(json.dumps(receipt,indent=2))
