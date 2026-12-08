#!/usr/bin/env python3
"""Same-key publish-only generation test on bounded owned scratch."""
import fcntl,hashlib,json,os,signal,struct,subprocess,sys,tempfile
from pathlib import Path
H=hashlib.sha256
from groups import crc
PUT_STEPS=("body-write","body-sync","body-replace","body-dirsync","meta-write","meta-sync","meta-replace","meta-dirsync")
DROP_STEPS=PUT_STEPS[4:]
def digest(x):return H(x).hexdigest()
def syncdir(root):
 fd=os.open(root,os.O_RDONLY|os.O_DIRECTORY)
 try:os.fsync(fd)
 finally:os.close(fd)
def record(gen,key,which,value):
 x={"generation":gen,"key":key,"location":which,"digest":digest(value) if which else ""}
 p=json.dumps(x,sort_keys=True,separators=(",",":")).encode()
 return H(p).digest()+p
def current(root,key):
 try:
  b=(root/"CURRENT").read_bytes()
  if len(b)<32 or H(b[32:]).digest()!=b[:32]:return None
  x=json.loads(b[32:])
  l=x["location"]
  if set(x)!={"generation","key","location","digest"} or x["key"]!=key or not isinstance(x["generation"],int) or (l not in ("old.pack" if x["generation"]==0 else f"value-{x['generation']}",None)):return None
  return b,x
 except (ValueError,OSError,KeyError,TypeError):return None
def lookup(root,key):
 d=current(root,key)
 if d is None:return None
 _,x=d
 path=x["location"]
 if path is None:return None
 try:d=(root/path).read_bytes()
 except OSError:return None
 return d if digest(d)==x["digest"] else None
def save(root,name,content,stage,cut=""):
 def step(name):
  if name==cut:os.kill(os.getpid(),signal.SIGKILL)
 part=root/f"{name}.pending"
 with part.open("xb") as f:
  f.write(content);f.flush();step(stage+"-write")
  os.fsync(f.fileno());step(stage+"-sync")
 os.replace(part,root/name);step(stage+"-replace")
 syncdir(root);step(stage+"-dirsync")
def publisher(root,k,expected,newfile,cut):
 with (root/"publish.lock").open("a+b") as f:
  fcntl.flock(f,fcntl.LOCK_EX)
  d=current(root,k)
  if d is None or digest(d[0])!=expected:return 6
  _,st=d
  op="put" if newfile is not None else "drop"
  value=newfile.read_bytes() if op=="put" else b""
  epoch=st["generation"]+1
  incarnation=f"value-{epoch}" if op=="put" else None
  if incarnation is not None:save(root,incarnation,value,"body",cut)
  nxt=record(epoch,k,incarnation,value)
  save(root,"CURRENT",nxt,"meta",cut)
  return 0
def launch(root,key,newfile,cut=""):
 start=current(root,key)
 if start is None:raise ValueError("cannot prepare ownership")
 return subprocess.run([sys.executable,__file__,"--child",str(root),key,digest(start[0]),str(newfile or "-"),cut],timeout=15,check=False).returncode
def verify_pair(root,key,old,next_):
 for b in (old,next_):
  if len(b)<45 or len(b)>64<<20 or bytes.fromhex(key[1:])!=b[5:37] or b[4]!=ord(key[0]) or int.from_bytes(b[37:41],"little")!=len(b)-45 or crc(b[:-4])!=int.from_bytes(b[-4:],"little"):raise ValueError("wrong complete native key frame")
 if old==next_:raise ValueError("writer did not change payload")
def initial(root,key,old):
 save(root,"old.pack",old,"seed")
 save(root,"CURRENT",record(0,key,"old.pack",old),"seed")
def run(family,newfile):
 k=newfile.name;old=(newfile.parent.parent/"before"/k).read_bytes();new=newfile.read_bytes()
 verify_pair(family,k,old,new)
 for op,steps in (("put",PUT_STEPS),("drop",DROP_STEPS)):
  for cut in (*steps,"none"):
   with tempfile.TemporaryDirectory() as d:
    r=Path(d);initial(r,k,old)
    if op=="drop" and (launch(r,k,newfile)!=0 or lookup(r,k)!=new):raise ValueError("setup replacement")
    e=launch(r,k,newfile if op=="put" else None,cut if cut!="none" else "")
    state="new" if op=="put" else "miss"
    if cut not in ("meta-replace","meta-dirsync","none"):state="old" if op=="put" else "new"
    want={"new":new,"old":old,"miss":None}[state]
    if e!=(0 if cut=="none" else -signal.SIGKILL) or lookup(r,k)!=want:raise ValueError(("cut outcome differs",op,cut,e,state))
    if (r/"old.pack").read_bytes()!=old:raise ValueError("setup lost prior file unexpectedly")
    print(family.name,k[0],op,cut,e,state,(r/"CURRENT").stat().st_size,(r/"CURRENT").stat().st_blocks*512,flush=True)
 with tempfile.TemporaryDirectory() as d:
  r=Path(d);initial(r,k,old)
  expected=digest((r/"CURRENT").read_bytes())
  if launch(r,k,newfile)!=0:raise ValueError("missing replacement")
  if publisher(r,k,expected,None,"")!=6 or lookup(r,k)!=new:raise ValueError("stale publisher changed result")
  if launch(r,k,newfile,"body-replace")!=-signal.SIGKILL or lookup(r,k)!=new or current(r,k)[1]["location"]!="value-1":raise ValueError("second staged body altered prior generation")
  if launch(r,k,newfile)!=0 or lookup(r,k)!=new or current(r,k)[1]["location"]!="value-2":raise ValueError("second incarnation did not advance")
  p=r/"value-2";p.unlink();syncdir(r)
  if lookup(r,k) is not None:raise ValueError("missing replacement revived old")
  save(r,"value-2",b"wrong","restage")
  if lookup(r,k) is not None:raise ValueError("bad replacement revived old")
  (r/"CURRENT").write_bytes(b"malformed")
  if lookup(r,k) is not None:raise ValueError("malformed commit revived old")
  print(family.name,k[0],"rejection",0,"all_exact",flush=True)

if __name__=="__main__":
 if sys.argv[1]=="--child":
  root,k,expect,next_,cut=sys.argv[2:]
  sys.exit(publisher(Path(root),k,expect,None if next_=="-" else Path(next_),cut))
 for f in sorted(Path(sys.argv[1]).iterdir()):
  q=f/"packed"/"superseded"
  if not q.is_dir():continue
  for kind in ("E","R"):
   n=sorted(x for x in q.iterdir() if x.name.startswith(kind))
   if n:run(f,n[0])
