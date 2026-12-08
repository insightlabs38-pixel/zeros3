#!/usr/bin/env python3
"""Same-key batch publication and masking on owned exact optimizer fixtures."""
import fcntl,hashlib,os,signal,struct,subprocess,sys,tempfile
from pathlib import Path
from groups import crc
H=hashlib.sha256
TOP=struct.Struct("<4sII")
ROW=struct.Struct("<33sIII32s")
CAP=64<<20

def chk(k,b):
 if len(b)<45 or len(b)>CAP or b[4:37]!=k or int.from_bytes(b[37:41],"little")!=len(b)-45 or int.from_bytes(b[-4:],"little")!=crc(b[:-4]):raise ValueError("invalid native frame")
def key(n):return n[0].encode()+bytes.fromhex(n[1:])
def fs(root):
 fd=os.open(root,os.O_RDONLY|os.O_DIRECTORY)
 try:os.fsync(fd)
 finally:os.close(fd)
def write(root,n,value,phase,cut):
 def stop(p):
  if cut==p:os.kill(os.getpid(),signal.SIGKILL)
 p=root/f"{n}.pending"
 with p.open("xb") as f:
  f.write(value);f.flush();stop(phase+"-write")
  os.fsync(f.fileno());stop(phase+"-sync")
 os.replace(p,root/n);stop(phase+"-replace")
 fs(root);stop(phase+"-dirsync")
def record(g,r):
 b=TOP.pack(b"PB60",g,len(r))+b"".join(ROW.pack(k,*v) for k,v in sorted(r.items()))
 return H(b).digest()+b
def decode(b):
 if len(b)<TOP.size+32 or H(b[32:]).digest()!=b[:32]:raise ValueError("state checksum")
 magic,g,n=TOP.unpack_from(b,32)
 if magic!=b"PB60" or len(b)!=32+TOP.size+n*ROW.size:raise ValueError("state extent")
 rows={}
 for k,s,off,l,dig in ROW.iter_unpack(b[32+TOP.size:]):
  if k in rows or l>CAP or s>g or (l==0 and (off or s or dig!=bytes(32))):raise ValueError("state entry extent")
  rows[k]=(s,off,l,dig)
 return g,rows
def check(root,k,ix,rows):
 q=rows.get(k,ix.get(k))
 if not q or q[2]==0:return None
 s,off,l,dig=q
 try:
  with (root/f"pack.{s}").open("rb") as f:f.seek(off);b=f.read(l)
 except OSError:return None
 if len(b)!=l or H(b).digest()!=dig:return None
 return b
def entries(p):
 for x in sorted(p.iterdir()):
  k=key(x.name);b=x.read_bytes();chk(k,b);yield k,b
def pack(r,g):
 b=bytearray();ix={}
 for k,v in r:
  ix[k]=(g,len(b),len(v),H(v).digest());b+=v
 return ix,bytes(b)
def child(root,src,kind,expected,cut):
 with (root/"wlock").open("a+b") as f:
  fcntl.flock(f,fcntl.LOCK_EX)
  prior=(root/"CURRENT").read_bytes()
  if H(prior).hexdigest()!=expected:return 6
  g,prior=decode(prior);g+=1
  if kind=="put":
   add,b=pack(entries(src),g);prior.update(add)
   write(root,f"pack.{g}",b,"data",cut)
  else:
   keys=[k for k,_ in entries(src)]
   for k in keys[::2]:
    if k not in prior:raise ValueError("retire without replacement")
    prior[k]=0,0,0,bytes(32)
  write(root,"CURRENT",record(g,prior),"meta",cut)
 return 0
def start(root,src,kind,cut=""):
 h=H((root/"CURRENT").read_bytes()).hexdigest()
 return subprocess.run([sys.executable,__file__,"--child",str(root),str(src),kind,h,cut],timeout=20,check=False).returncode
def run(fam,old,changed):
 orig=dict(entries(old));new=dict(entries(changed))
 if not new or not new.keys()<=orig.keys():raise ValueError("unmatched captures")
 order=sorted(new);dead=set(order[::2])
 oldIx,b=pack(sorted(orig.items()),0)
 for op in ("put","retire"):
  cutpoints=[f"{p}-{k}" for p in (("data","meta") if op=="put" else ("meta",)) for k in ("write","sync","replace","dirsync")]+["done"]
  for cut in cutpoints:
   with tempfile.TemporaryDirectory() as dd:
    root=Path(dd);write(root,"pack.0",b,"seed","");write(root,"BASE",record(0,oldIx),"seed","");write(root,"CURRENT",record(0,{}),"seed","")
    x=(root/"CURRENT").read_bytes()
    if op=="retire" and start(root,changed,"put")!=0:raise ValueError("retirement requires successful put")
    rc=start(root,changed,op,cut if cut!="done" else "")
    visible=cut in ("meta-replace","meta-dirsync","done")
    want=orig.copy()
    if op=="retire" or visible:want.update(new)
    if op=="retire" and visible:
     for k in dead:del want[k]
    if rc!=(0 if cut=="done" else -signal.SIGKILL):raise ValueError("writer outcome")
    _,ix=decode((root/"BASE").read_bytes())
    _,changes=decode((root/"CURRENT").read_bytes())
    for k in orig:
     if check(root,k,ix,changes)!=want.get(k):raise ValueError(("mixed epoch or restored key",op,cut,k.hex()))
    if cut=="done" and op=="put":
     if child(root,changed,"retire",H(x).hexdigest(),"")!=6:raise ValueError("stale writer changed generation")
     packed=sum((root/p).stat().st_blocks*512 for p in ("CURRENT","pack.1"))
     c=root/"loose-control";c.mkdir()
     for n,k in enumerate(order):write(c,str(n),new[k],"body","")
     loose=sum(p.stat().st_blocks*512 for p in c.iterdir());emit=f"batch_blocks={packed} separate_data_blocks={loose} file_syncs=2 separate_file_syncs={len(order)}"
    else:emit="-"
    print(fam,op,cut,len(orig),len(new),len(want),rc,emit,flush=True)

if __name__=="__main__":
 if sys.argv[1]=="--child":
  root,src,op,exp,cut=sys.argv[2:];sys.exit(child(Path(root),Path(src),op,exp,cut))
 for p in sorted(Path(sys.argv[1]).iterdir()):
  q=p/"packed"
  run(p.name,q/"before",q/"superseded")
