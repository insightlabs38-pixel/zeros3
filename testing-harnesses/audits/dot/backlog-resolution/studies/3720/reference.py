"""Actual local fsync boundary costs; no GPU, distributed or crash claims."""
import os,json,hashlib,pathlib,tempfile,time,sys,statistics
root=pathlib.Path(sys.argv[1]); expected=json.loads(pathlib.Path(sys.argv[2]).read_text())
pins={f"{v['seed']}-{v['cut']}":v['sha256'] for v in expected}
paths=sorted(root.glob('*/state.safetensors'))
wires=[p.read_bytes() for p in paths]
assert len(wires)==6 and all(hashlib.sha256(b).hexdigest()==pins[p.parent.name] for p,b in zip(paths,wires))
# A single concatenated body with a known external manifest, not a new archive format.
body=b''.join(wires)
rows=[]
for rep in range(5):
 for part in (4096,16384,65536,262144):
  for group in (1,4,16,0):
   with tempfile.TemporaryDirectory(prefix='zs-checkpoint-flush-',dir=sys.argv[3]) as tmp:
    p=pathlib.Path(tmp)/'checkpoint.tmp'; published=pathlib.Path(tmp)/'checkpoint'
    fd=os.open(p,os.O_WRONLY|os.O_CREAT|os.O_EXCL,0o600)
    count=syncs=pending=0; write_ns=sync_ns=0; start=time.perf_counter_ns()
    try:
     for off in range(0,len(body),part):
      piece=body[off:off+part]; t=time.perf_counter_ns()
      view=memoryview(piece)
      while view:
       n=os.write(fd,view); assert n>0; view=view[n:]
      write_ns+=time.perf_counter_ns()-t; count+=1;pending+=1
      if group and pending==group:
       t=time.perf_counter_ns();os.fsync(fd);sync_ns+=time.perf_counter_ns()-t;syncs+=1;pending=0
     if pending:
      t=time.perf_counter_ns();os.fsync(fd);sync_ns+=time.perf_counter_ns()-t;syncs+=1
    finally: os.close(fd)
    os.replace(p,published)
    dfd=os.open(tmp,os.O_RDONLY|os.O_DIRECTORY)
    try: os.fsync(dfd)
    finally:os.close(dfd)
    end=time.perf_counter_ns()
    actual=published.read_bytes();assert actual==body
    pos=0
    for w in wires:
     assert hashlib.sha256(actual[pos:pos+len(w)]).digest()==hashlib.sha256(w).digest();pos+=len(w)
    assert pos==len(actual)
    rows.append(dict(rep=rep,part=part,group=group,bytes=len(body),writes=count,file_syncs=syncs,write_ns=write_ns,sync_ns=sync_ns,elapsed_ns=end-start,sha256=hashlib.sha256(actual).hexdigest()))
print(json.dumps(rows,indent=2,sort_keys=True))
