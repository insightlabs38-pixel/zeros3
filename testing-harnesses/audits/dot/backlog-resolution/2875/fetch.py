import gzip,hashlib,io,json,pathlib,urllib.request,urllib.parse,sys
p=pathlib.Path(sys.argv[1]);p.mkdir(parents=True,exist_ok=True)
repo="stargz-containers/alpine";tag="3.15.3-esgz";base="https://ghcr.io/v2/"+repo
class StripRedirect(urllib.request.HTTPRedirectHandler):
 def redirect_request(self,req,fp,code,msg,headers,newurl):
  r=super().redirect_request(req,fp,code,msg,headers,newurl)
  if r and urllib.parse.urlsplit(req.full_url).netloc!=urllib.parse.urlsplit(newurl).netloc:r.remove_header("Authorization")
  return r
op=urllib.request.build_opener(StripRedirect())
with op.open("https://ghcr.io/token?"+urllib.parse.urlencode({"service":"ghcr.io","scope":"repository:"+repo+":pull"}),timeout=20) as f: token=json.loads(f.read(65536))["token"]
accept="application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json, application/vnd.oci.image.manifest.v1+json, application/vnd.docker.distribution.manifest.v2+json"
def get(path,limit,want=None):
 req=urllib.request.Request(base+path,headers={"Authorization":"Bearer "+token,"Accept":accept})
 with op.open(req,timeout=30) as f:
  b=f.read(limit+1);h=f.headers.get("Docker-Content-Digest")
 assert len(b)<=limit
 sha="sha256:"+hashlib.sha256(b).hexdigest()
 if want:assert sha==want
 if h:assert h==sha
 return b,sha
pin="sha256:176326e9d3f937607560dc756fc0635e52ab8aa3465689a314853f6805e5dd46"
idx,i=get("/manifests/"+pin,1<<20,pin);v=json.loads(idx);p.joinpath("tag.json").write_bytes(idx)
if "manifests" in v:
 d=next(x["digest"] for x in v["manifests"] if x["platform"]["os"]=="linux" and x["platform"]["architecture"]=="amd64")
else:d=i
b,m=get("/manifests/"+d,1<<20,d);v=json.loads(b);p.joinpath("manifest.json").write_bytes(b)
cfg,c=get("/blobs/"+v["config"]["digest"],1<<20,v["config"]["digest"]);p.joinpath("config.json").write_bytes(cfg)
config=json.loads(cfg);assert config.get("architecture")=="amd64" and config.get("os")=="linux"
layer=v["layers"][0];assert layer["size"]<20<<20
raw,sha=get("/blobs/"+layer["digest"],layer["size"],layer["digest"]);assert len(raw)==layer["size"]
g=gzip.GzipFile(fileobj=io.BytesIO(raw));plain=g.read((64<<20)+1);assert len(plain)<=64<<20
diff="sha256:"+hashlib.sha256(plain).hexdigest();assert diff==config["rootfs"]["diff_ids"][0]
p.joinpath("layer.tar.gz").write_bytes(raw)
print(json.dumps({"repository":repo,"tag":tag,"tag_digest":i,"manifest":m,"config":c,"layer":sha,"compressed":len(raw),"diffid":diff,"plain":len(plain),"media":layer.get("mediaType")},indent=2))
