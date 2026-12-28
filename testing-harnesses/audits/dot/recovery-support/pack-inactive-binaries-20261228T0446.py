import gzip,hashlib,json,os,pathlib,time
root=pathlib.Path("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216")
names=["ma3650/tmp/candidate","ma3650/tmp/stock","ma3382/tmp/producer-updater","lr912/tmp/test-direct","lr915/tmp/test-direct","lr915/tmp/test-stock","lr912/tmp/test-stock","ma3335/tmp/producer-updater","lr908/tmp/test-stock"]
def digest(f):
 h=hashlib.sha256();n=0
 for b in iter(lambda:f.read(1<<20),b''):h.update(b);n+=len(b)
 return h.hexdigest(),n
out=[]
for n in names:
 p=root/n
 if not p.is_file() or p.is_symlink() or time.time()-p.stat().st_mtime<86400:continue
 st=p.stat()
 with p.open("rb") as f:
  if f.read(4)!=b'\x7fELF':continue
  f.seek(0);sha,size=digest(f)
 dest=p.with_name(p.name+".gz")
 if dest.exists():continue
 tmp=dest.with_name(dest.name+".partial")
 with p.open("rb") as f,gzip.open(tmp,"wb",compresslevel=1) as g:
  for b in iter(lambda:f.read(1<<20),b''):g.write(b)
 with gzip.open(tmp,"rb") as g:
  assert digest(g)==(sha,size)
 assert p.stat().st_size==size and p.stat().st_mtime_ns==st.st_mtime_ns
 os.replace(tmp,dest)
 record={"path":str(p.relative_to(root)),"compressed":str(dest.relative_to(root)),"sha256":sha,"bytes":size,"compressed_bytes":dest.stat().st_size,"mode":oct(st.st_mode&0o777),"mtime":st.st_mtime}
 out.append(record)
 pathlib.Path("recovery-support/packed-inactive-binaries-20261228T0446.json").write_text(json.dumps({"operation":"lossless packing of inactive local generated ELF executables; no evidence removed","records":out},indent=2)+"\n")
 p.unlink()
print(json.dumps({"packed":len(out),"saved":sum(r["bytes"]-r["compressed_bytes"] for r in out)}))
