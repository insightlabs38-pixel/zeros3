"""Kernel advisory lease probe over an owned disposable cache copy."""
import fcntl,json,os,subprocess,sys,tempfile
from hashlib import sha256
from pathlib import Path

def loader(path):
    s=Path(path).read_text()
    tail="\nfor family in sorted(Path(sys.argv[1]).iterdir()):"
    assert s.count(tail)==1
    g={};exec(compile(s.split(tail)[0],path,"exec"),g);return g

def gate(k):
    print(k,flush=True)
    if sys.stdin.buffer.read(1)!=b"x":raise ValueError("no ready parent")

def read_under_lease(g,root,mode,stale):
    proof=json.loads((root/"truth").read_text())
    index=(root/"index").read_bytes()
    attempt=0
    while True:
        which=(root/"HEAD").read_text()
        if which not in ("old","new"):raise ValueError("owned HEAD")
        if stale and attempt==0:gate("stale-selected-"+which)
        lock="all.lock" if mode=="global" else which+".lock"
        with (root/lock).open("a+b") as lease:
            fcntl.flock(lease,fcntl.LOCK_SH)
            if which!=(root/"HEAD").read_text():
                attempt+=1
                continue
            gate("leased-"+which)
            bitmap=g["checked"]((root/which).read_bytes(),index)
            count=0
            for i,(wanted,digest) in enumerate(proof[which]):
                if not bitmap[i//8]&(1<<(i%8)):
                    if wanted:raise ValueError("live row missing")
                    continue
                if not wanted:raise ValueError("retired row returned")
                key,part,off,n=g["I"].unpack_from(index,i*g["I"].size)
                with (root/f"{part}.pack").open("rb") as f:
                    f.seek(off);val=f.read(n)
                if len(val)!=n or sha256(val).hexdigest()!=digest:raise ValueError("corrupt packed row")
                count+=1
            print(f"read-{which}-{count}-retry{attempt}",flush=True)
            return
if sys.argv[1]=="--reader":
    read_under_lease(loader(sys.argv[2]),Path(sys.argv[3]),sys.argv[4],sys.argv[5]=="stale")
    sys.exit()

def receive(p,label):
    msg=p.stdout.readline().decode().strip()
    if msg!=label:raise RuntimeError(f"expected {label}, got {msg}")
def step(p):
    p.stdin.write(b"x");p.stdin.flush()
def syncdir(root):
    fd=os.open(root,os.O_RDONLY|os.O_DIRECTORY)
    try:os.fsync(fd)
    finally:os.close(fd)
def publish(g,root):
    g["fswrite"](root/"next-HEAD",b"new")
    os.replace(root/"next-HEAD",root/"HEAD")
    syncdir(root)
def cleanup(root,mode,dead):
    filename="all.lock" if mode=="global" else "old.lock"
    with (root/filename).open("a+b") as lease:
        try:fcntl.flock(lease,fcntl.LOCK_EX|fcntl.LOCK_NB)
        except BlockingIOError:return False
        for j in dead:(root/f"{j}.pack").unlink()
        syncdir(root)
        return True
def matrix(probe,fam):
    g=loader(probe)
    allkeys={x.name for x in (fam/"before").iterdir()}
    want=set((fam/"retained.txt").read_text().splitlines())
    src,packs,ix,old,_=g["make"](fam/"before",131072,True,allkeys)
    _,_,ix2,new,need=g["make"](fam/"before",131072,True,want)
    assert ix==ix2
    proof={k:[(name in expected,sha256(b).hexdigest()) for _,b,name in src] for k,expected in [("old",allkeys),("new",want)]}
    dead=set(range(len(packs)))-need
    for mode in ("global","generation"):
        with tempfile.TemporaryDirectory() as p:
            root=Path(p)
            for name,b in {"old":old,"new":new,"index":ix,"HEAD":b"old","truth":json.dumps(proof).encode()}.items():
                g["fswrite"](root/name,b)
            for i,(_,data) in enumerate(packs):g["fswrite"](root/f"{i}.pack",data)
            syncdir(root)
            procs=[]
            def reader(spec):
                proc=subprocess.Popen([sys.executable,__file__,"--reader",probe,p,mode,spec],stdin=subprocess.PIPE,stdout=subprocess.PIPE)
                procs.append(proc);return proc
            try:
                r1=reader("normal");receive(r1,"leased-old")
                r3=reader("stale");receive(r3,"stale-selected-old")
                publish(g,root)
                r2=reader("normal");receive(r2,"leased-new")
                if cleanup(root,mode,dead):raise ValueError("cleanup ignored old lease")
                step(r1);receive(r1,f"read-old-{len(allkeys)}-retry0")
                if r1.wait()!=0:raise ValueError("old reader failed")
                did=cleanup(root,mode,dead)
                if did!=(mode=="generation"):raise ValueError("unexpected cleanup at new-reader lease")
                step(r2);receive(r2,f"read-new-{len(want)}-retry0")
                if r2.wait()!=0:raise ValueError("new reader failed")
                if not did and not cleanup(root,mode,dead):raise ValueError("unreleased cleanup")
                step(r3);receive(r3,"leased-new");step(r3);receive(r3,f"read-new-{len(want)}-retry1")
                if r3.wait()!=0:raise ValueError("stale contender did not retry")
                print(f"family={fam.name} mode={mode} old_exact={len(allkeys)} new_exact={len(want)} stale_contender_retried=true while_new_reader_live={did} removed_segments={len(dead)} exact=true",flush=True)
            finally:
                for child in procs:
                    if child.poll() is None:child.kill();child.wait()
                    child.stdin.close();child.stdout.close()
for fam in sorted(Path(sys.argv[2]).iterdir()):
    if fam.is_dir():matrix(sys.argv[1],fam)
