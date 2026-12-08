"""Owned generation copy-forward proof with immutable payload filenames."""
import fcntl,json,os,sys,tempfile,subprocess
from pathlib import Path
from hashlib import sha256

def write(path,d):
 with path.open("xb") as f:
    f.write(d);f.flush();os.fsync(f.fileno())
def syncdir(p):
 fd=os.open(p,os.O_RDONLY|os.O_DIRECTORY)
 try:os.fsync(fd)
 finally:os.close(fd)
def check(root,mode):
 rows=json.loads((root/(mode+".index")).read_text())
 want=json.loads((root/(mode+".truth")).read_text())
 if {x[0]:x[4] for x in rows}!=want or len(rows)!=len(want):
    raise ValueError("index live set differs")
 for key,f,off,n,digest in rows:
    p=root/f
    if "/" in f or off<0 or off+n>p.stat().st_size:
        raise ValueError("packed offset outside owned segment")
    with p.open("rb") as fd:
        fd.seek(off);got=fd.read(n)
    if len(got)!=n or sha256(got).hexdigest()!=digest:raise ValueError("readback differs")
 return len(rows)
def reader(root,case):
 attempts=0
 while True:
    gen=(root/"HEAD").read_text()
    if case=="stale" and not attempts:
        print("selected-"+gen,flush=True)
        if sys.stdin.read(1)!="x":raise ValueError("no listener")
    with (root/(gen+".lock")).open("a+b") as hold:
        fcntl.flock(hold,fcntl.LOCK_SH)
        if (root/"HEAD").read_text()!=gen:
            attempts+=1;continue
        print("leased-"+gen,flush=True)
        if sys.stdin.read(1)!="x":raise ValueError("no listener")
        print(f"checked-{gen}-{check(root,gen)}-{attempts}",flush=True)
        return
if sys.argv[1]=="--reader":
 reader(Path(sys.argv[2]),sys.argv[3]);sys.exit()

src=Path(sys.argv[1]).read_text()
tail="\nfor family in sorted(Path(sys.argv[1]).iterdir()):"
assert src.count(tail)==1
m={};exec(compile(src.split(tail)[0],sys.argv[1],"exec"),m)

def send(p):p.stdin.write("x");p.stdin.flush()
def recv(p,expect):
 msg=p.stdout.readline().strip()
 if msg!=expect:raise ValueError(f"expected {expect!r} got {msg!r}")
def reclaim(root,obsolete):
 with (root/"old.lock").open("a+b") as lease:
  try:fcntl.flock(lease,fcntl.LOCK_EX|fcntl.LOCK_NB)
  except BlockingIOError:return False
  for n in obsolete:(root/n).unlink()
  syncdir(root);return True

def exercise(family,cap):
 needed=set((family/"retained.txt").read_text().splitlines())
 orig={p.name for p in (family/"before").iterdir()}
 src,packs,ix,_,_=m["make"](family/"before",cap,True,orig)
 before=[];group={}
 for i,(_,b,k) in enumerate(src):
    _,j,off,n=m["I"].unpack_from(ix,i*m["I"].size)
    row=(k,f"p{j}.old",off,n,sha256(b).hexdigest())
    before.append(row);group.setdefault(j,[]).append((row,b))
 with tempfile.TemporaryDirectory() as td:
    root=Path(td)
    for j,(_,p) in enumerate(packs):write(root/f"p{j}.old",p)
    for tag,b in [
      ("HEAD",b"old"),("old.index",json.dumps(before).encode()),
      ("old.truth",json.dumps({x[0]:x[4] for x in before}).encode())
    ]:write(root/tag,b)
    syncdir(root)
    cmds=[]
    def start(x):
        q=subprocess.Popen([sys.executable,__file__,"--reader",td,x],text=True,stdin=subprocess.PIPE,stdout=subprocess.PIPE)
        cmds.append(q);return q
    try:
        old=start("normal");recv(old,"leased-old")
        stale=start("stale");recv(stale,"selected-old")
        after=[];wrote=0;repacked=0
        obsolete={"old.index","old.truth"}
        for j,p in enumerate(packs):
            live=[(row,b) for row,b in group[j] if row[0] in needed]
            payload=sum(len(b) for row,b in live)
            if not live:
                obsolete.add(f"p{j}.old");continue
            if 4*payload<=len(p[1]):
                path=f"p{j}.new"
                buf=bytearray()
                for (key,_,_,n,d),b in live:
                    after.append((key,path,len(buf),n,d));buf+=b
                write(root/path,buf);wrote+=len(buf);repacked+=1
                obsolete.add(f"p{j}.old")
            else:
                after.extend(row for row,_ in live)
        for tag,b in [("new.index",json.dumps(after).encode()),("new.truth",json.dumps({x[0]:x[4] for x in after}).encode())]:
            write(root/tag,b)
        syncdir(root)
        write(root/"HEAD.next",b"new");os.replace(root/"HEAD.next",root/"HEAD");syncdir(root)
        r2=start("normal");recv(r2,"leased-new")
        if reclaim(root,obsolete):raise ValueError("removed a leased old offset")
        send(old);recv(old,f"checked-old-{len(orig)}-0")
        if old.wait()!=0:raise ValueError("old read failed")
        if not reclaim(root,obsolete):raise ValueError("old reader remained pinned")
        send(r2);recv(r2,f"checked-new-{len(needed)}-0")
        if r2.wait()!=0:raise ValueError("new reader failed")
        send(stale);recv(stale,"leased-new")
        send(stale);recv(stale,f"checked-new-{len(needed)}-1")
        if stale.wait()!=0:raise ValueError("stale reader skipped retry")
        reported_data=sum((root/n).stat().st_blocks*512 for n in {r[1] for r in after})
        print(f"family={family.name} cap={cap} old=({len(orig)}) new=({len(needed)}) rewritten_payload={wrote} repacked_segments={repacked} obsolete_names={len(obsolete)} retained_data_blocks={reported_data} stale_retry=true exact=true",flush=True)
    finally:
        for c in cmds:
            if c.poll() is None:c.kill();c.wait()
            c.stdin.close();c.stdout.close()

for fam in sorted(Path(sys.argv[2]).iterdir()):
    for cap in (32768,131072):exercise(fam,cap)
