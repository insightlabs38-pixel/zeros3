"""Owned-process cut tests for a disposable packed-cache epoch."""
from pathlib import Path
import os
import subprocess
import sys
import tempfile

markers=("before-temp","partial-temp","temp-synced","rename-no-dir",
         "published","first-delete","cleaned")
switch=markers.index("rename-no-dir")

def gate(name):
    print(name,flush=True)
    if sys.stdin.buffer.read(1)!=b"x":raise RuntimeError("missing parent")
def sync_dir(p):
    fd=os.open(p,os.O_RDONLY|os.O_DIRECTORY)
    try:os.fsync(fd)
    finally:os.close(fd)
def writer(root):
    payload=(root/"desired").read_bytes()
    gate("before-temp")
    with (root/"next").open("xb") as f:
        n=len(payload)//2
        f.write(payload[:n]);f.flush()
        gate("partial-temp")
        f.write(payload[n:]);f.flush();os.fsync(f.fileno())
    gate("temp-synced")
    os.replace(root/"next",root/"live")
    gate("rename-no-dir")
    sync_dir(root)
    gate("published")
    dead=[root/f"{int(x)}.pack" for x in (root/"dead").read_text().split()]
    if dead:dead[0].unlink()
    gate("first-delete")
    for f in dead[1:]:f.unlink()
    sync_dir(root)
    gate("cleaned")
if len(sys.argv)>1 and sys.argv[1]=="--writer":
    writer(Path(sys.argv[2]))
    sys.exit()

fn=sys.argv[1];old=Path(fn).read_text()
tail="\nfor family in sorted(Path(sys.argv[1]).iterdir()):"
assert old.count(tail)==1
h={};exec(compile(old.split(tail)[0],fn,"exec"),h)
make=h["make"];packkey=h["I"];checked=h["checked"];write=h["fswrite"]

def verify(root,index,vis,src,required):
    bits=checked(vis,index)
    observed=set()
    for i,(key,raw,name) in enumerate(src):
        if not bits[i//8]&(1<<(i%8)):continue
        k,part,off,n=packkey.unpack_from(index,i*packkey.size)
        if k!=key or n!=len(raw) or name not in required:raise ValueError("wrong visible frame")
        with (root/f"{part}.pack").open("rb") as f:
            f.seek(off)
            if f.read(n)!=raw:raise ValueError("bad surviving packed bytes")
        observed.add(name)
    if required!=observed:raise ValueError("actual visibility differs")
    return len(observed)

def setup(fam):
    want=set((fam/"retained.txt").read_text().splitlines())
    native=fam/"before"
    starting={p.name for p in native.iterdir()}
    src,old,ix,before,_=make(native,131072,True,starting)
    newsrc,new,afterix,after,needed=make(native,131072,True,want)
    assert src==newsrc and ix==afterix and old==new
    return src,old,ix,before,after,needed,starting,want

def materialize(root,groups,ix,before,after,needed):
    write(root/"index",ix);write(root/"live",before);write(root/"desired",after)
    write(root/"dead",(" ".join(str(i) for i in range(len(groups)) if i not in needed)).encode())
    for i,g in enumerate(groups):write(root/f"{i}.pack",g[1])
    sync_dir(root)

def matrix(fam):
    src,groups,ix,before,after,needed,starting,want=setup(fam)
    for cut in markers+("leased-old-view",):
        with tempfile.TemporaryDirectory() as p:
            root=Path(p);materialize(root,groups,ix,before,after,needed)
            child=subprocess.Popen([sys.executable,__file__,"--writer",p],stdin=subprocess.PIPE,stdout=subprocess.PIPE)
            oldread=0;restored=0
            try:
                for i,m in enumerate(markers):
                    got=child.stdout.readline().decode().strip()
                    if got!=m:raise ValueError(f"{cut} unexpected {got}")
                    if m==cut:
                        child.kill()
                        status=child.wait()
                        if status!=-9:raise ValueError("not a SIGKILL image")
                        observed=(root/"live").read_bytes()
                        expected=before if i<switch else after
                        if observed!=expected:raise ValueError("surprise process-visible image")
                        visible=verify(root,ix,observed,src,starting if i<switch else want)
                        # Not a real power cut: before fsync of the rename, an
                        # old durable directory entry must still be safe.
                        if m=="rename-no-dir":
                            restored=verify(root,ix,before,src,starting)
                        break
                    if cut=="leased-old-view" and m=="published":
                        if (root/"live").read_bytes()!=after:raise ValueError("publication did not finish")
                        # Cleanup is held while the old snapshot reader has its lease.
                        oldread=verify(root,ix,before,src,starting)
                    child.stdin.write(b"x");child.stdin.flush()
                if cut=="leased-old-view":
                    if child.wait()!=0:raise ValueError("writer failed")
                    visible=verify(root,ix,(root/"live").read_bytes(),src,want)
            finally:
                if child.poll() is None:
                    child.kill();child.wait()
                child.stdin.close();child.stdout.close()
            print(f"family={fam.name} cut={cut} keys_verified={visible} simulated_old_view={restored} leased_old_view={oldread} old_segments={len(groups)} retired_segments={len(groups)-len(needed)} exact=true",flush=True)

for fam in sorted(Path(sys.argv[2]).iterdir()):
    if fam.is_dir():matrix(fam)
