#!/usr/bin/env python3
"""fetch.py LIST OUTDIR: fetch public package files named by 'family kind args...' lines. Data only: nothing is unpacked or run.
kinds: npm PKG V.. | pypi PKG FILEREGEX V.. | crate NAME V.. | gem NAME V.. | nuget NAME V.. | url NAME URL | gomod MOD V.. |
oci REGISTRY REPO TAG.. (linux/amd64 layers)"""
import sys,os,re,json,hashlib,urllib.request,urllib.error
UA={"User-Agent":"corpus-fetch/1"}
class R(urllib.request.HTTPRedirectHandler):
    def redirect_request(self,*a):
        r=super().redirect_request(*a)
        if r: r.headers.pop("Authorization",None); r.unredirected_hdrs.pop("Authorization",None)
        return r
urllib.request.install_opener(urllib.request.build_opener(R))
def get(u,h={}):
    err=None
    for i in range(4):
        try: return urllib.request.urlopen(urllib.request.Request(u,headers={**UA,**h}),timeout=180).read()
        except urllib.error.HTTPError as e:
            if e.code in(400,401,403,404): print(e.code,e.url[:120]); raise
            err=e
        except Exception as e: err=e
    raise err
def save(fam,name,data,src):
    d=os.path.join(out,fam); os.makedirs(d,exist_ok=True)
    p=os.path.join(d,re.sub(r'[^A-Za-z0-9._+-]','_',name)); open(p,'wb').write(data)
    man.write(f"{hashlib.sha256(data).hexdigest()}  {len(data)}  {fam}/{os.path.basename(p)}  {src}\n"); man.flush()
    print(fam,name,len(data))
def oci(fam,reg,repo,tags):
    tok=None
    base=f"https://{'registry-1.docker.io' if reg=='docker.io' else reg}/v2/{repo}"
    try: get(base+"/manifests/"+tags[0])
    except urllib.error.HTTPError as e:
        ch=e.headers.get('WWW-Authenticate','')
        kv=dict(re.findall(r'(\w+)="([^"]*)"',ch))
        if kv: 
            j=json.loads(get(f"{kv['realm']}?service={kv.get('service','')}&scope=repository:{repo}:pull")); tok=j.get('token') or j.get('access_token')
    H={"Accept":"application/vnd.oci.image.index.v1+json,application/vnd.docker.distribution.manifest.list.v2+json,application/vnd.oci.image.manifest.v1+json,application/vnd.docker.distribution.manifest.v2+json"}
    if tok: H["Authorization"]="Bearer "+tok
    seen=set()
    for t in tags:
        m=json.loads(get(base+"/manifests/"+t,H))
        if 'manifests' in m:
            d=[x for x in m['manifests'] if x['platform'].get('architecture')=='amd64' and x['platform'].get('os')=='linux'][0]['digest']
            m=json.loads(get(base+"/manifests/"+d,H))
        for i,l in enumerate(m['layers']):
            if l['digest'] in seen or l['size']>60<<20: continue
            seen.add(l['digest'])
            b=get(base+"/blobs/"+l['digest'],H); assert 'sha256:'+hashlib.sha256(b).hexdigest()==l['digest']
            save(fam,f"{t}-{i:02d}",b,l['mediaType'])
lst,out=sys.argv[1:3]; os.makedirs(out,exist_ok=True); man=open(os.path.join(out,"MANIFEST"),"a")
for ln in open(lst):
    a=ln.split('#')[0].split()
    if not a: continue
    fam,k,a=a[0],a[1],a[2:]
    if os.path.isdir(os.path.join(out,fam)): continue
    try:
        if k=='npm':
            for v in a[1:]:
                u=f"https://registry.npmjs.org/{a[0]}/-/{a[0].split('/')[-1]}-{v}.tgz"; save(fam,v+'.tgz',get(u),u)
        elif k=='pypi':
            j=json.loads(get(f"https://pypi.org/simple/{a[0]}/",{"Accept":"application/vnd.pypi.simple.v1+json"}))
            for v in a[2:]:
                for f in j['files']:
                    if re.search(a[1],f['filename']) and re.search(r'-'+re.escape(v)+r'(-|\.tar)',f['filename']): save(fam,f['filename'],get(f['url']),f['url'])
        elif k=='crate':
            for v in a[1:]:
                u=f"https://static.crates.io/crates/{a[0]}/{a[0]}-{v}.crate"; save(fam,v+'.crate',get(u),u)
        elif k=='gem':
            for v in a[1:]:
                u=f"https://rubygems.org/gems/{a[0]}-{v}.gem"; save(fam,v+'.gem',get(u),u)
        elif k=='nuget':
            for v in a[1:]:
                u=f"https://api.nuget.org/v3-flatcontainer/{a[0]}/{v}/{a[0]}.{v}.nupkg"; save(fam,v+'.nupkg',get(u),u)
        elif k=='gomod':
            for v in a[1:]:
                u=f"https://proxy.golang.org/{a[0]}/@v/{v}.zip"; save(fam,v+'.zip',get(u),u)
        elif k=='mvn':
            g,art=a[0].rsplit('/',1)
            for v in a[1:]:
                u=f"https://repo1.maven.org/maven2/{a[0]}/{v}/{art}-{v}.jar"; save(fam,v+'.jar',get(u),u)
        elif k=='url': save(fam,a[0],get(a[1]),a[1])
        elif k=='urls':
            for u in a: save(fam,u.split('/')[-1],get(u),u)
        elif k=='oci': oci(fam,a[0],a[1],a[2:])
    except Exception as e: print("ERR",fam,repr(e))
