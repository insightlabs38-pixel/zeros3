import os,tempfile,subprocess,hashlib,json,pathlib
source=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes()[:1024*1024]
assert len(source)==1024*1024
def sha(p): return hashlib.sha256(p.read_bytes()).hexdigest()
def alloc(p): return p.stat().st_blocks*512
out=[]
for base in ["/tmp","/workspace/scratch/59970b1bf780"]:
 with tempfile.TemporaryDirectory(prefix="zs-private-sparse-probe-",dir=base) as d:
  d=pathlib.Path(d);src=d/'source'; clone=d/'clone'; copy=d/'copy'
  src.write_bytes(source); old=sha(src)
  r=subprocess.run(["cp","--reflink=always",str(src),str(clone)],capture_output=True,text=True)
  result={"base_kind":"tmpfs" if base=="/tmp" else "workspace","source_sha256":old,"source_allocated":alloc(src),"clone_exit":r.returncode,"clone_stderr":r.stderr.replace(str(d),"<fixture>")}
  dst=clone if r.returncode==0 else copy
  if r.returncode!=0: dst.write_bytes(source)
  before=alloc(dst);r2=subprocess.run(["fallocate","--punch-hole","--keep-size","--offset","262144","--length","524288",str(dst)],capture_output=True,text=True)
  want=source[:262144]+b'\0'*524288+source[786432:]
  result.update({"discard_exit":r2.returncode,"discard_stderr":r2.stderr.replace(str(d),"<fixture>"),"destination_before":before,"destination_after":alloc(dst),"source_after":alloc(src),"source_unchanged":sha(src)==old,"exact_after":dst.read_bytes()==(want if r2.returncode==0 else source),"logical_length":dst.stat().st_size,"destination_sha256":sha(dst)})
  assert result["source_unchanged"] and result["exact_after"] and result["logical_length"]==len(source)
  out.append(result)
print(json.dumps(out,indent=2,sort_keys=True))
