import gzip,io,tarfile,json,hashlib,pathlib,posixpath,collections,sys
base=pathlib.Path(sys.argv[1]);raw=(base/"layer.tar.gz").read_bytes();manifest=json.load(open(base/"manifest.json"));l=manifest["layers"][0]
assert "sha256:"+hashlib.sha256(raw).hexdigest()==l["digest"]
with gzip.GzipFile(fileobj=io.BytesIO(raw)) as z:plain=z.read(64<<20)
with tarfile.open(fileobj=io.BytesIO(plain),mode="r:") as t:
 entries=t.getmembers();toc=t.extractfile("stargz.index.json").read()
assert "sha256:"+hashlib.sha256(toc).hexdigest()==l["annotations"]["containerd.io/snapshot/stargz/toc.digest"]
toc=json.loads(toc);assert toc["version"]==1
def path(n):return posixpath.normpath("/"+n).lstrip("/")
tarentries=[m for m in entries if m.name!="stargz.index.json"]
tocs=[m for m in toc["entries"] if m["type"]!="chunk"]
types={tarfile.REGTYPE:"reg",tarfile.AREGTYPE:"reg",tarfile.DIRTYPE:"dir",tarfile.SYMTYPE:"symlink",tarfile.LNKTYPE:"hardlink",tarfile.CHRTYPE:"char",tarfile.BLKTYPE:"block",tarfile.FIFOTYPE:"fifo"}
a={path(m.name):m for m in tarentries};b={path(m["name"]):m for m in tocs}
mismatches=collections.Counter();examples={}
for k in sorted(set(a)&set(b)):
 t,q=a[k],b[k]
 for name,old,new in [("type",types.get(t.type,str(t.type)),q.get("type")),("size",t.size,int(q.get("size",0))),("mode",t.mode,int(q.get("mode",0))),("uid",t.uid,int(q.get("uid",0))),("gid",t.gid,int(q.get("gid",0))),("link",t.linkname,q.get("linkName",""))]:
  if old!=new:mismatches[name]+=1;examples.setdefault(name,{"path":k,"tar":old,"toc":new})
out=dict(tar_entries=len(tarentries),toc_file_entries=len(tocs),tar_unique=len(a),toc_unique=len(b),tar_types=dict(collections.Counter(types.get(t.type,str(t.type)) for t in tarentries)),toc_types=dict(collections.Counter(t["type"] for t in tocs)),missing_in_toc=list(sorted(set(a)-set(b)))[:16],missing_in_tar=list(sorted(set(b)-set(a)))[:16],same_normalized_order=[path(t.name) for t in tarentries]==[path(t["name"]) for t in tocs],metadata_mismatches=dict(mismatches),examples=examples,tar_whiteouts=sum(posixpath.basename(x).startswith(".wh.") for x in a),hardlinks=sum(t.islnk() for t in tarentries),symlinks=sum(t.issym() for t in tarentries),pax_records=sum(bool(t.pax_headers) for t in tarentries))
print(json.dumps(out,indent=2))
