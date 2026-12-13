"""Process-exit and reader-lease proof for a private packed-page locator."""
import fcntl,hashlib,json,os,pathlib,select,subprocess,sys,tempfile

P=pathlib.Path
STEPS=["pack-temp-half","pack-renamed","index-temp","current-renamed",
       "current-synced","old-removed","fully-synced"]

def digest(data):return hashlib.sha256(data).hexdigest()
def syncdir(root):
    h=os.open(root,os.O_RDONLY|os.O_DIRECTORY)
    try:os.fsync(h)
    finally:os.close(h)

def durable_temp(path,data):
    with path.open("xb") as f:
        f.write(data);f.flush();os.fsync(f.fileno())

def index_body(generation,records,roots):
    return json.dumps({"generation":generation,"records":records,"roots":roots},
                      sort_keys=True,separators=(",",":")).encode()

def pages(scope):
    return [hashlib.shake_256(f"{scope}/{i}".encode()).digest(4096+31*i) for i in range(6)]

def pack(root,name,seq):
    data=b"".join(seq)
    records={}
    pos=0
    for p in seq:
        records[digest(p)]=[name,pos,len(p)]
        pos+=len(p)
    tmp=root/(name+".tmp")
    durable_temp(tmp,data)
    os.replace(tmp,root/name);syncdir(root)
    return records

def activate(root,generation,records,roots):
    data=index_body(generation,records,roots)
    temp=root/"CURRENT.tmp"
    durable_temp(temp,data);os.replace(temp,root/"CURRENT");syncdir(root)

def initial(root):
    (root/"LEASE").touch()
    old=pages("old")
    records=pack(root,"old.pack",old)
    activate(root,0,records,{"r0":list(records)})
    return digest((root/"CURRENT").read_bytes())

def validate(root,raw=None):
    if raw is None:raw=(root/"CURRENT").read_bytes()
    m=json.loads(raw);count=0;opens={}
    try:
        for root_id,names in m["roots"].items():
            for sha in names:
                name,off,n=m["records"][sha]
                assert name in {"old.pack","new.pack"} and 0<=off and 0<n<=65536
                if name not in opens:opens[name]=os.open(root/name,os.O_RDONLY)
                block=os.pread(opens[name],n,off)
                assert len(block)==n and digest(block)==sha,(root_id,sha)
                count+=1
    finally:
        for fd in opens.values():os.close(fd)
    return m["generation"],count

def publish(root,cut):
    with (root/"LEASE").open("r") as lease:
        print("locking",flush=True)
        fcntl.flock(lease,fcntl.LOCK_EX)
        print("locked",flush=True)
        def stop(t):
            if cut==t:os._exit(73)
        old=pages("old");extra=pages("new")
        tmp=root/"partial.pack.tmp"
        with tmp.open("wb") as f:
            f.write(old[0][:100]);f.flush()
            stop("pack-temp-half")
        tmp.unlink()
        records=pack(root,"new.pack",old+extra)
        stop("pack-renamed")
        refs={"r0":[digest(p) for p in old],"r1":[digest(p) for p in old[:3]+extra]}
        new=index_body(1,records,refs)
        pending=root/"CURRENT.tmp"
        durable_temp(pending,new)
        stop("index-temp")
        os.replace(pending,root/"CURRENT")
        stop("current-renamed")
        syncdir(root)
        stop("current-synced")
        assert validate(root)==(1,15)
        (root/"old.pack").unlink()
        stop("old-removed")
        syncdir(root)
        stop("fully-synced")

def reader(root):
    with (root/"LEASE").open("r") as lease:
        fcntl.flock(lease,fcntl.LOCK_SH)
        captured=(root/"CURRENT").read_bytes()
        assert (root/"old.pack").is_file()
        print("reader-open",flush=True)
        # Wait before opening pack data, so a stale lazy reader would be
        # observably broken if retirement crossed its lease.
        assert sys.stdin.readline().strip()=="release"
        assert validate(root,captured)==(0,6)
        print("old-bytes-ok",flush=True)

def cmd(mode,root,*flags):
    return [sys.executable,str(P(__file__).resolve()),mode,str(root),*flags]

if len(sys.argv)>1:
    mode=sys.argv[1];root=P(sys.argv[2])
    if mode=="write":publish(root,sys.argv[3])
    elif mode=="reader":reader(root)
    else:raise SystemExit("unknown private probe mode")
    raise SystemExit

for cut in STEPS:
    with tempfile.TemporaryDirectory(prefix="page-pack-proof-") as tmp:
        root=P(tmp)
        old=initial(root)
        p=subprocess.run(cmd("write",root,cut),capture_output=True,check=False,timeout=8)
        assert p.returncode==73,(cut,p.stderr.decode())
        gen,count=validate(root)
        seen=digest((root/"CURRENT").read_bytes())
        expected=0 if cut in STEPS[:3] else 1
        assert gen==expected and count==(6 if gen==0 else 15)
        assert (seen==old)==(gen==0),cut
        assert (root/"old.pack").exists()==(cut not in STEPS[-2:]),cut
        print(json.dumps({"exit_after":cut,"generation":gen,"verified_page_references":count,
                          "old_pack_still_present":(root/"old.pack").exists()}))

with tempfile.TemporaryDirectory(prefix="page-pack-lease-") as tmp:
    root=P(tmp);initial(root)
    rp=subprocess.Popen(cmd("reader",root),stdin=subprocess.PIPE,stdout=subprocess.PIPE,
                        stderr=subprocess.PIPE,bufsize=0)
    wp=None
    try:
        assert rp.stdout.readline().strip()==b"reader-open"
        wp=subprocess.Popen(cmd("write",root,"none"),stdout=subprocess.PIPE,stderr=subprocess.PIPE,bufsize=0)
        assert wp.stdout.readline().strip()==b"locking"
        assert not select.select([wp.stdout],[],[],.15)[0] and (root/"old.pack").exists()
        with tempfile.TemporaryDirectory(prefix="page-pack-independent-") as other:
            unrelated=P(other);initial(unrelated)
            outcome=subprocess.run(cmd("write",unrelated,"none"),capture_output=True,check=True,timeout=8)
            assert b"locked" in outcome.stdout and validate(unrelated)==(1,15)
        rp.stdin.write(b"release\n");rp.stdin.flush()
        assert rp.stdout.readline().strip()==b"old-bytes-ok"
        assert rp.wait(timeout=7)==0
        assert wp.stdout.readline().strip()==b"locked"
        assert wp.wait(timeout=7)==0
        assert not (root/"old.pack").exists() and validate(root)==(1,15)
        print(json.dumps({"reader_lease_blocks_retirement":True,"unrelated_root_published":True,"old_and_new_pages_exact":True}))
    finally:
        for p in [rp,wp]:
            if p is not None and p.poll() is None:p.kill();p.wait()
