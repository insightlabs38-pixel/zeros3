"""Owned multi-process compare-and-publish for small cache visibility records."""
import fcntl,os,sys,subprocess,tempfile
from pathlib import Path

def syncdir(path):
    d=os.open(path,os.O_RDONLY|os.O_DIRECTORY)
    try:os.fsync(d)
    finally:os.close(d)

def app_publish(root,name):
    expected=(root/"HEAD").read_bytes()
    print(f"prepared {name} {expected.decode()}",flush=True)
    if sys.stdin.read(1)!="x":raise ValueError("prepare barrier")
    with (root/"writer.lock").open("a+b") as lock:
        fcntl.flock(lock,fcntl.LOCK_EX)
        seen=(root/"HEAD").read_bytes()
        if seen!=expected:
            print(f"stale {name} {seen.decode()}",flush=True)
            return
        temp=root/f"{name}.candidate"
        with temp.open("xb") as f:
            f.write(name.encode());f.flush();os.fsync(f.fileno())
        os.replace(temp,root/"HEAD");syncdir(root)
        print(f"published {name}",flush=True)
if sys.argv[1]=="--publisher":
    app_publish(Path(sys.argv[2]),sys.argv[3])
    sys.exit()

probe=Path(sys.argv[1]);l=probe.read_text()
tail="\nfor family in sorted(Path(sys.argv[1]).iterdir()):"
assert l.count(tail)==1
g={};exec(compile(l.split(tail)[0],str(probe),"exec"),g)
make=g["make"];checked=g["checked"];fswrite=g["fswrite"];I=g["I"]
def receive(p):
    s=p.stdout.readline().decode().strip()
    if not s:raise ValueError("publisher did not report")
    return s
def wake(p):
    p.stdin.write(b"x");p.stdin.flush()
def check(root,which,ix,expected,src):
    if (root/"HEAD").read_text()!=which:raise ValueError("published owner")
    mask=checked((root/which).read_bytes(),ix)
    seen=set()
    for i,(key,raw,fname) in enumerate(src):
        if not mask[i//8]&(1<<(i%8)):
            if fname in expected:raise ValueError("lost visible key")
            continue
        if fname not in expected:raise ValueError("revived old key")
        k,n,off,size=I.unpack_from(ix,i*I.size)
        if k!=key or size!=len(raw):raise ValueError("bad index entry")
        with (root/f"{n}.pack").open("rb") as f:
            f.seek(off)
            if f.read(size)!=raw:raise ValueError("exact retained bytes")
        seen.add(fname)
    if seen!=expected:raise ValueError("exact mask mismatch")
    return len(seen)

for f in sorted(Path(sys.argv[2]).iterdir()):
    first=set((f/"retained.txt").read_text().splitlines())
    all_={x.name for x in (f/"before").iterdir()}
    second={name for i,name in enumerate(sorted(first)) if i%2==0}
    src,groups,ix,old,_=make(f/"before",131072,True,all_)
    _,_,ax,one,_=make(f/"before",131072,True,first)
    _,_,bx,two,_=make(f/"before",131072,True,second)
    assert ix==ax==bx
    sets={"a":first,"b":second}
    for how in ["a-first","b-first","contend"]:
        with tempfile.TemporaryDirectory() as tmp:
            root=Path(tmp)
            for name,b in {"HEAD":b"old","old":old,"a":one,"b":two}.items():fswrite(root/name,b)
            for i,(_,data) in enumerate(groups):fswrite(root/f"{i}.pack",data)
            syncdir(root)
            p={}
            def child(name,expect):
                q=subprocess.Popen([sys.executable,__file__,"--publisher",tmp,name],stdout=subprocess.PIPE,stdin=subprocess.PIPE)
                p[name]=q
                if receive(q)!=f"prepared {name} {expect}":raise ValueError("unexpected captured epoch")
                return q
            try:
                a=child("a","old");b=child("b","old")
                if how=="contend":
                    wake(a);wake(b)
                    outcomes=[receive(a),receive(b)]
                else:
                    win=how[0];lose="b" if win=="a" else "a"
                    wake(p[win]);outcomes=[receive(p[win])]
                    wake(p[lose]);outcomes.append(receive(p[lose]))
                won=[line.split()[1] for line in outcomes if line.startswith("published ")]
                if len(won)!=1 or sum(line.startswith("stale ") for line in outcomes)!=1:raise ValueError("not exactly one winner")
                if a.wait()!=0 or b.wait()!=0:raise ValueError("writer failed")
                win=won[0]
                if how!="contend" and win!=how[0]:raise ValueError("wrong directed race winner")
                n=check(root,win,ix,sets[win],src)
                # Start a fresh publication against the winner. Each rebase
                # intentionally takes a subset, never revives retired keys.
                rebased={name for i,name in enumerate(sorted(sets[win])) if i%2==0}
                _,_,cx,three,_=make(f/"before",131072,True,rebased)
                if cx!=ix:raise ValueError("unexpected index generation")
                fswrite(root/"c",three)
                c=child("c",win);wake(c)
                if receive(c)!="published c" or c.wait()!=0:raise ValueError("rebased publication failed")
                after=check(root,"c",ix,rebased,src)
                print(f"family={f.name} order={how} winner={win} stale_aborted=true winner_exact={n} rebased_exact={after} exact=true",flush=True)
            finally:
                for q in p.values():
                    if q.poll() is None:q.kill();q.wait()
                    q.stdin.close();q.stdout.close()
