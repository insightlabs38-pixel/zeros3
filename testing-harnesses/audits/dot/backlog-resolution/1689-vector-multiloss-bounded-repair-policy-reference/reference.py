"""Bounded multi-loss vector repair planning on independently proved m4 GF16 geometries.
Charge actual coalesced file calls and per-slice proof bytes; raw byte cap and
optional modeled seek penalty. Separate exact rank planning and repair time.
"""
import argparse,hashlib,importlib.util,itertools,json,os,random,tempfile,time
from pathlib import Path
import numpy as np
def load(path):
 s=importlib.util.spec_from_file_location("basis",path);x=importlib.util.module_from_spec(s);s.loader.exec_module(x);return x
def runs(ids,a):
 groups=[]
 for k in ids:
  col,j=divmod(k,a)
  if groups and groups[-1][0]==col and groups[-1][2]==j:groups[-1]=(col,groups[-1][1],j+1)
  else:groups.append((col,j,j+1))
 return groups
def full_rows(x,h,n,a,lost):
 missing=lost+[i for i in range(n)if i not in lost][:x.M-len(lost)]
 unknown=x.colids(missing,a);excluded=set(unknown)
 known=[i for i in range(n*a)if i not in excluded]
 return list(range(x.M*a)),unknown,known
def plan(x,h,n,a,t,lost):
 begin=time.perf_counter_ns()
 full=full_rows(x,h,n,a,lost)
 full_ns=time.perf_counter_ns()-begin
 begin=time.perf_counter_ns()
 greedy=x.vector_rows(h,n,a,t,lost) if len(lost)<x.M else full
 greedy_ns=time.perf_counter_ns()-begin
 # Full-column fallback is guaranteed for these exact exhaustively ranked
 # coefficients. Never choose more transferred bytes at zero seek cost.
 def cost(p,seek):return len(p[2])*(x.SLICE+32)+2*len(runs(p[2],a))*seek
 selected=[]
 for mode,seek in [("greedy",None),("byte-cap",0),("seek-priced",x.SLICE),("full",None)]:
  if mode=="full":p=full
  elif mode=="greedy":p=greedy
  else:p=greedy if cost(greedy,seek)<cost(full,seek) and len(greedy[2])<=len(full[2]) else full
  selected.append((mode,p,"full" if p is full else "greedy",full_ns,greedy_ns))
 return selected
def panel(x,arr,h,n,a,t,path,cases):
 fs=[];proof=[]
 for i in range(n):
  b=arr[i*a:(i+1)*a].astype("<u2").tobytes()
  ds=[hashlib.sha256(b[j*x.SLICE:(j+1)*x.SLICE]).digest()for j in range(a)]
  f=path/f"{i:03}.bin";f.write_bytes(b+b"".join(ds));fs.append(os.open(f,os.O_RDONLY));proof.append(ds)
 out={}
 try:
  for d,lostsets in cases.items():
   for lost in lostsets:
    ps=plan(x,h,n,a,t,lost)
    for mode,p,how,full_ns,greedy_ns in ps:
     rows,unknown,known=p;begin=time.perf_counter_ns()
     fetched=[];bytes_read=0;calls=0
     for col,lo,hi in runs(known,a):
      b=os.pread(fs[col],(hi-lo)*x.SLICE,lo*x.SLICE)
      dig=os.pread(fs[col],(hi-lo)*32,a*x.SLICE+lo*32)
      bytes_read+=len(b)+len(dig);calls+=2
      for j in range(hi-lo):
       raw=b[j*x.SLICE:(j+1)*x.SLICE]
       assert hashlib.sha256(raw).digest()==dig[j*32:(j+1)*32]==proof[col][lo+j]
       fetched.append(np.frombuffer(raw,dtype="<u2").astype(np.uint16))
     io_ns=time.perf_counter_ns()-begin
     begin=time.perf_counter_ns()
     z=x.inverse(h[np.ix_(rows,unknown)]);assert z is not None
     got=x.apply(z,x.apply(h[np.ix_(rows,known)],np.array(fetched,dtype=np.uint16)))
     assert np.array_equal(got[:d*a],arr[x.colids(lost,a)])
     solve_ns=time.perf_counter_ns()-begin
     k=(d,mode)
     row=out.setdefault(k,dict(losses=d,mode=mode,cases=0,helper=0,calls=0,io_ns=0,solve_ns=0,plan_full_ns=0,plan_greedy_ns=0,full_selected=0))
     row["cases"]+=1;row["helper"]+=bytes_read;row["calls"]+=calls;row["io_ns"]+=io_ns;row["solve_ns"]+=solve_ns;row["plan_full_ns"]+=full_ns;row["plan_greedy_ns"]+=greedy_ns;row["full_selected"]+=how=="full"
  return list(out.values())
 finally:
  for f in fs:os.close(f)
def main():
 p=argparse.ArgumentParser();p.add_argument("basis");p.add_argument("coefficients");p.add_argument("source");p.add_argument("elf");args=p.parse_args();x=load(args.basis)
 rows=[json.loads(l)for l in Path(args.coefficients).read_text().splitlines() if l]
 for coef in [r for r in rows if "coeff"in r and r["width"]==20]:
  n,a,t=coef["width"],coef["alpha"],coef["template"];h=x.matrix(n,a,t,coef["coeff"],True)
  cases={}
  for d in [2,3,4]:
   combos=list(itertools.combinations(range(n),d));cases[d]=[list(z)for z in random.Random(168900+n*29+a+d).sample(combos,16)]
  for fam,source in [("go-source",args.source),("go-elf",args.elf)]:
   data=Path(source).read_bytes()[:(n-x.M)*a*x.SLICE];arr=x.encode(h,n,a,data)
   with tempfile.TemporaryDirectory(prefix="wise-repair-policy-") as d:result=panel(x,arr,h,n,a,t,Path(d),cases)
   print(json.dumps(dict(width=n,alpha=a,family=fam,data_sha=hashlib.sha256(data).hexdigest(),result=result)),flush=True)
if __name__=="__main__":main()
