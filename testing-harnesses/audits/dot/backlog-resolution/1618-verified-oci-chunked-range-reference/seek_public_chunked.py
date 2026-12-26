"""Historical chunked OCI geometry; independent full verified blob first."""
import hashlib, io, json, pathlib, statistics, struct, sys, tarfile, time
import zstandard as z
p=pathlib.Path(sys.argv[1]); out=pathlib.Path(sys.argv[2])
stem="0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff"
cfg="49dd92c9fa44bdb94958f96f88ac51e95dc7b64ae5b934775619eb98624d6009"
man="e7a15ac417a13d1df055ab76d1bde8781254de89c770c5990f205b11b83990b6"
diff="9efc800a28724ad1ee1f3ee2516af1b103633e855a1aec99a8680015d02113b4"
def sha(b):return hashlib.sha256(b).hexdigest()
def need(x,m):
    if not x:raise ValueError(m)
raw=(p/(stem+".zst")).read_bytes();conf=(p/(cfg+".json")).read_bytes();manifest=(p/(man+".json")).read_bytes()
need(sha(raw)==stem and sha(conf)==cfg and sha(manifest)==man,"pinned OCI")
m=json.loads(manifest);c=json.loads(conf);ld=m["layers"][0]
need(ld["size"]==len(raw) and ld["digest"]=="sha256:"+stem and m["config"]["digest"]=="sha256:"+cfg and c["rootfs"]["diff_ids"]==["sha256:"+diff],"descriptor and config")
t0=time.perf_counter_ns()
with z.ZstdDecompressor().stream_reader(io.BytesIO(raw),read_across_frames=True) as reader:plain=reader.read()
full_ns=time.perf_counter_ns()-t0
need(sha(plain)==diff and plain==(p/(stem+".tar")).read_bytes(),"independent full DiffID")
with tarfile.open(fileobj=io.BytesIO(plain),mode="r:") as t:
    oracle={}
    for e in t.getmembers():
        name=e.name.rstrip("/")
        need(name not in oracle,"duplicate tar name")
        typ="reg" if e.isreg() else "dir" if e.isdir() else "symlink" if e.issym() else "other"
        oracle[name]=(typ,e.mode&0o7777,e.size,e.linkname,t.extractfile(e).read() if e.isreg() else None)
def metadata(annotations):
    with (p/(stem+".zst")).open("rb") as f:
        f.seek(-48,2);footer=f.read(48)
        magic,n,off,cl,ul,kind,sig=struct.unpack("<IIQQQQ8s",footer)
        need(magic==0x184d2a50 and n==40 and sig==b"GnUlInUx" and kind==1,"old footer format")
        need(0<off-8 and 0<cl<=16<<20 and 0<ul<=64<<20 and off+cl==len(raw)-48,"metadata bounds")
        need(annotations["io.containers.zstd-chunked.manifest-position"]==str(off),"old offset")
        tocsha=annotations["containerd.io/snapshot/stargz/toc.digest"]
        need(tocsha==annotations["io.containers.zstd-chunked.manifest-checksum"],"TOC annotation identity")
        f.seek(off-8);b=f.read(cl+8);need(b[:8]==struct.pack("<II",0x184d2a50,cl),"skippable frame")
    data=z.ZstdDecompressor().decompress(b[8:],max_output_size=ul)
    need(len(data)==ul and "sha256:"+sha(data)==tocsha,"old decoded TOC identity")
    toc=json.loads(data);need(toc["version"]==1 and len(toc["entries"])<=100000,"bounded TOC")
    return toc,off-8,cl,ul,48+cl+8
t0=time.perf_counter_ns();toc,limit,cl,ul,meta=metadata(ld["annotations"]);toc_ns=time.perf_counter_ns()-t0
by={};records=[]
for e in toc["entries"]:
    name=e["name"].rstrip("/")
    need(name not in by and name in oracle,"TOC path")
    typ,mode,size,target,data=oracle[name]
    need(typ==e["type"] and mode==e.get("mode",0)&0o7777 and size==e.get("size",0),"metadata equivalence")
    if typ=="symlink":need(target==e["linkName"],"symlink target")
    if typ=="reg":
        need(e["digest"]=="sha256:"+sha(data),"file identity")
        if size==0:records.append(dict(name=name,logical=0,range_bytes=0,decoded_frame=0,trailing=0,sha=sha(data),ns=0))
    by[name]=e
need(by.keys()==oracle.keys(),"exact paths")
regs=sorted((e for e in by.values() if e["type"]=="reg" and e.get("size",0)>0),key=lambda e:e["offset"])
def selected(e,stop):
    off=e["offset"];n=e["size"];need(0<off<stop<=limit and 0<n<=16<<20,"file geometry")
    with (p/(stem+".zst")).open("rb") as f:f.seek(off);b=f.read(stop-off)
    need(len(b)==stop-off,"selected range")
    d=z.ZstdDecompressor().decompressobj();data=d.decompress(b)
    need(d.eof and n<=len(data)<=16<<20 and "sha256:"+sha(data[:n])==e["digest"],"selected exact digest")
    return data[:n],len(b),len(data),len(d.unused_data)
for i,e in enumerate(regs):
    stop=regs[i+1]["offset"] if i+1<len(regs) else limit;t0=time.perf_counter_ns()
    data,n,d,extra=selected(e,stop);ns=time.perf_counter_ns()-t0
    need(data==oracle[e["name"]][4],"independent selected bytes")
    records.append(dict(name=e["name"],logical=len(data),range_bytes=n,decoded_frame=d,trailing=extra,sha=sha(data),ns=ns))
for key,val in [("containerd.io/snapshot/stargz/toc.digest","sha256:"+"0"*64),("io.containers.zstd-chunked.manifest-position","0")]:
    a=dict(ld["annotations"]);a[key]=val
    try:metadata(a)
    except ValueError:pass
    else:raise ValueError("mismatching annotation accepted")
e=dict(regs[0]);e["digest"]="sha256:"+"0"*64
try:selected(e,regs[1]["offset"])
except ValueError:pass
else:raise ValueError("wrong file identity accepted")
r=dict(raw_bytes=len(raw),plain_bytes=len(plain),full_decode_ns=full_ns,toc_compressed=cl,toc_decoded=ul,cold_metadata_bytes=meta,toc_ns=toc_ns,entries=len(by),regular_files=len(records),regular_bytes=sum(x["logical"] for x in records),compressed_range_sum=sum(x["range_bytes"] for x in records),interstitial_bytes=sum(x["trailing"] for x in records),median_selected=statistics.median(x["range_bytes"] for x in records),negative_checks=3,files=records)
out.write_text(json.dumps(r,indent=2)+"\n")
print(json.dumps({k:v for k,v in r.items() if k!="files"},indent=2))
for name in ("bin/busybox","lib/ld-musl-x86_64.so.1","etc/alpine-release","etc/apk/repositories","etc/passwd"):
    e=next(x for x in records if x["name"]==name)
    print(name,e["logical"],"cold/warm nominal",meta+e["range_bytes"],e["range_bytes"])
