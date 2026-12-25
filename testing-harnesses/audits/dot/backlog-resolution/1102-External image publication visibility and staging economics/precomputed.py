from pathlib import Path
import gzip,hashlib,os,subprocess,sys,tempfile,time
# Import helper definitions only; original script's main is intentionally not run.
code=Path(__file__).with_name('study.py').read_text().split('if len(sys.argv)>2:')[0];exec(code)
with tempfile.TemporaryDirectory(prefix='imageatomic1102-precomputed-',dir=ROOT) as tmp:
 tmp=Path(tmp);old=tmp/'old.raw';st=tmp/'stage.raw';full=tmp/'full.raw'
 for base,target in [('imageA','a1'),('a1','a2'),('a2','a3'),('a3','imageB')]:
  t=time.perf_counter();edits=[]
  with gzip.open(SRC/(base+'.ext4.gz'),'rb') as a,gzip.open(SRC/(target+'.ext4.gz'),'rb') as b:
   for off in range(0,SIZE,1<<20):
    x,y=a.read(1<<20),b.read(1<<20);assert len(x)==len(y)==1<<20
    if x!=y:
     for j in range(0,len(x),BLOCK):
      if x[j:j+BLOCK]!=y[j:j+BLOCK]:edits.append((off+j,y[j:j+BLOCK]))
   assert a.read(1)==b.read(1)==b''
  prepare=time.perf_counter()-t
  materialize(base,old);verified(old,base);syncdir(tmp)
  t=time.perf_counter();subprocess.run(['cp','--reflink=never','--sparse=always','--',str(old),str(st)],check=True);copy=time.perf_counter()-t
  t=time.perf_counter()
  with open(st,'r+b',buffering=0) as o:
   for off,data in edits:assert os.pwrite(o.fileno(),data,off)==BLOCK
   os.fsync(o.fileno())
  edit=time.perf_counter()-t
  t=time.perf_counter();verified(st,target);proof=time.perf_counter()-t
  t=time.perf_counter();os.replace(st,old);syncdir(tmp);pub=time.perf_counter()-t
  verified(old,target);old.unlink()
  n,fulltime=materialize(target,full);t=time.perf_counter();verified(full,target);fullproof=time.perf_counter()-t;full.unlink()
  print(base,target,'delta_bytes',len(edits)*BLOCK,'prep_ms',round(prepare*1000,3),'sparse_copy_ms',round(copy*1000,3),'edit_sync_ms',round(edit*1000,3),'hash_ms',round(proof*1000,3),'publish_ms',round(pub*1000,3),'full_materialize_ms',round(fulltime*1000,3),'full_proof_ms',round(fullproof*1000,3),'full_bytes',n,flush=True)
print('PASS exact all four targets; precomputation is independent gzip source oracle, not measured native source retrieval')
