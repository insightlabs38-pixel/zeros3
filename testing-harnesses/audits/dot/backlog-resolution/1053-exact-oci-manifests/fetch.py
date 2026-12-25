# Read-only limited public manifest sample; official anonymous pull token; no user
# account credentials, no push, no runtime, no access control circumvention.
import hashlib,json,pathlib,sys,urllib.request,urllib.parse,urllib.error
p=pathlib.Path(__file__).parent;source=json.load(open(sys.argv[1]));out=[]
class StripRedirect(urllib.request.HTTPRedirectHandler):
 def redirect_request(self, req, fp, code, msg, headers, newurl):
  new=super().redirect_request(req,fp,code,msg,headers,newurl)
  if new is not None and urllib.parse.urlsplit(req.full_url).netloc!=urllib.parse.urlsplit(newurl).netloc:
   new.remove_header("Authorization")
  return new
op=urllib.request.build_opener(StripRedirect())
accept=', '.join(['application/vnd.oci.image.index.v1+json','application/vnd.docker.distribution.manifest.list.v2+json','application/vnd.oci.image.manifest.v1+json','application/vnd.docker.distribution.manifest.v2+json'])
tokens={}
def get(url,headers,maxn):
 r=urllib.request.Request(url,headers=headers)
 with op.open(r,timeout=15) as f:
  b=f.read(maxn+1);assert len(b)<=maxn
  return b,f.headers
def digest(b):return 'sha256:'+hashlib.sha256(b).hexdigest()
def token(repo):
 if repo not in tokens:
  q=urllib.parse.urlencode({'service':'registry.docker.io','scope':'repository:library/'+repo+':pull'})
  b,_=get('https://auth.docker.io/token?'+q,{},65536);tokens[repo]=json.loads(b)['token']
 return tokens[repo]
def object_(repo,kind,want,maxn):
 assert want.startswith('sha256:') and len(want)==71
 b,h=get('https://registry-1.docker.io/v2/library/'+repo+'/'+kind+'/'+want,{'Accept':accept,'Authorization':'Bearer '+token(repo)},maxn)
 assert digest(b)==want,(repo,kind,want,digest(b))
 advertised=h.get('Docker-Content-Digest')
 assert not advertised or advertised==want
 (p/(want[7:]+'.json')).write_bytes(b)
 return json.loads(b),len(b)
for r in source:
 if r['epoch'] not in (1,3):continue
 repo=r['family'].split(':')[0];i=[x for x in r['images'] if x['platform']=='linux; amd64']
 assert len(i)==1
 im=i[0];d={'family':r['family'],'epoch':r['epoch'],'commit':r['commit'],'index':r['index'],'manifest':im['manifest']}
 try:
  idx,n=object_(repo,'manifests',r['index'],4<<20)
  desc=[m for m in idx['manifests'] if m['digest']==im['manifest']]
  assert len(desc)==1 and desc[0]['platform']['architecture']=='amd64' and desc[0]['platform']['os']=='linux'
  mf,m=object_(repo,'manifests',im['manifest'],4<<20)
  assert desc[0]['size']==m
  got=[(x['digest'],x['size'],x['mediaType']) for x in mf['layers']]
  expected=[(x['id'],x['n'],x['mime']) for x in im['layers']]
  # Store both forms; report generator may normalize MIME label, digest and size remain exact.
  assert [(a,b) for a,b,_ in got]==[(a,b) for a,b,_ in expected]
  cfg,c=object_(repo,'blobs',mf['config']['digest'],4<<20);assert c==mf['config']['size']
  diff=cfg['rootfs']['diff_ids'];assert len(diff)==len(got) and all(len(x)==71 and x.startswith('sha256:') for x in diff)
  d.update(status='verified',index_bytes=n,manifest_bytes=m,config_bytes=c,config=mf['config']['digest'],layers=len(got),mime_matches=sum(x==y for x,y in zip(got,expected)),diff_ids=diff)
 except urllib.error.HTTPError as e:
  d.update(status='http_unavailable',code=e.code);out.append(d);print(json.dumps(out,indent=2))
  # Stop on rate limits or auth/access-denial. Do not retry across identities.
  if e.code in (401,403,429):sys.exit(0)
  continue
 except (TimeoutError,urllib.error.URLError) as e:
  d.update(status='network_unavailable',error_type=type(e).__name__);out.append(d);print(json.dumps(out,indent=2));sys.exit(0)
 out.append(d)
print(json.dumps(out,indent=2))
