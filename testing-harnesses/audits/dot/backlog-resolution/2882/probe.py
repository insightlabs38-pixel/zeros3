import hashlib,io,json,pathlib,struct,tarfile,zlib,sys
base=pathlib.Path(sys.argv[1]);raw=(base/"layer.tar.gz").read_bytes();manifest=json.load(open(base/"manifest.json"));layer=manifest["layers"][0]
assert "sha256:"+hashlib.sha256(raw).hexdigest()==layer["digest"]
annotation=layer["annotations"]["containerd.io/snapshot/stargz/toc.digest"]
footer=raw[-51:];assert footer[:3]==b"\x1f\x8b\x08" and footer[3]&4 and struct.unpack_from("<H",footer,10)[0]==26
assert footer[12:14]==b"SG" and struct.unpack_from("<H",footer,14)[0]==22 and footer[32:38]==b"STARGZ"
toc_at=int(footer[16:32],16);assert 0<=toc_at<len(raw)-51
d=zlib.decompressobj(31);assert d.decompress(footer)==b"" and d.eof and not d.unused_data
# Fetch only the footer and bounded TOC span for metadata. Standard tar reader
# receives no filesystem extraction request.
d=zlib.decompressobj(31);toc_tar=d.decompress(raw[toc_at:-51],16<<20);assert d.eof and not d.unused_data and not d.unconsumed_tail
with tarfile.open(fileobj=io.BytesIO(toc_tar),mode="r:") as t:
 f=t.getmember("stargz.index.json");assert f.isfile();toc_bytes=t.extractfile(f).read()
assert "sha256:"+hashlib.sha256(toc_bytes).hexdigest()==annotation
toc=json.loads(toc_bytes);assert toc["version"]==1
# Independent whole producer oracle; selective reads below do not use its
# member boundary map or bytes to derive offsets.
import gzip
with gzip.GzipFile(fileobj=io.BytesIO(raw)) as z:whole=z.read(64<<20)
with tarfile.open(fileobj=io.BytesIO(whole),mode="r:") as t:
 oracle={m.name:t.extractfile(m).read() for m in t.getmembers() if m.isfile()}
entries=toc["entries"]
starts=sorted({int(e["offset"]) for e in entries if e.get("type") in ("reg","chunk") and "offset" in e}|{toc_at})
sizes={e["name"]:int(e.get("size",0)) for e in entries if e["type"]=="reg"}
import bisect
cache={};files={};read_span=0;read_unique=0;selected=0
for e in entries:
 if e["type"] not in ("reg","chunk"):continue
 name=e["name"];size=sizes[name]
 if size==0:continue
 start=int(e["offset"]);lo=int(e.get("chunkOffset",0));n=int(e.get("chunkSize",0)) or size-lo;inner=int(e.get("innerOffset",0))
 assert 0<=lo<size and 0<n<=size-lo and inner>=0
 i=bisect.bisect_right(starts,start);assert i<len(starts);end=starts[i];assert 0<=start<end<=toc_at
 read_span+=end-start
 if start not in cache:
  d=zlib.decompressobj(31);p=d.decompress(raw[start:end],64<<20)
  assert d.eof and not d.unconsumed_tail
  cache[start]=p;read_unique+=end-start
 selected+=1;chunk=cache[start][inner:inner+n];assert len(chunk)==n
 digest=e.get("chunkDigest") or (e.get("digest") if n==size and lo==0 else None)
 assert digest and "sha256:"+hashlib.sha256(chunk).hexdigest()==digest
 assert name in oracle and chunk==oracle[name][lo:lo+n]
 files.setdefault(name,[]).append((lo,n,start,end))
for name,spans in files.items():
 at=0
 for lo,n,_,_ in sorted(spans):assert lo==at;at+=n
 assert at==sizes[name]==len(oracle[name])
# A sample of actual regular files selected before accumulating unique ranges;
# charge full selected range and common metadata, not remote request overhead.
sample=sorted(files)[::max(1,len(files)//16)][:16]
chosen={(a,b) for name in sample for _,_,a,b in files[name]}
print(json.dumps(dict(layer=layer["digest"],toc_digest=annotation,footer_bytes=51,toc_offset=toc_at,toc_compressed_bytes=len(raw)-51-toc_at,toc_json_bytes=len(toc_bytes),entries=len(entries),verified_nonempty_files=len(files),verified_chunks=selected,full_compressed=len(raw),all_selected_range_bytes=read_span,all_unique_range_bytes=read_unique,sample_names=sample,sample_unique_range_bytes=sum(b-a for a,b in chosen),metadata_and_sample_bytes=len(raw)-toc_at+sum(b-a for a,b in chosen)),indent=2))
