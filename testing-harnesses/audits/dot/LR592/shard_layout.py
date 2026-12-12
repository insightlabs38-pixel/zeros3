"""Physical directory experiment. Creates and removes only its private scratch fixtures."""
import hashlib, os, random, stat, sys, tempfile, time

def digest(i):
    return hashlib.sha256(i.to_bytes(8, 'little')).hexdigest()

def payload(h):
    return bytes.fromhex(h)

def rel(h, variant):
    return h if variant == 0 else h[:2]+'/'+h if variant==8 else h[:2]+'/'+h[2:4]+'/'+h

def inventory(root):
    num = size = files = 0
    queue = [root]
    while queue:
        p = queue.pop()
        st = os.stat(p, follow_symlinks=False)
        assert stat.S_ISDIR(st.st_mode)
        num += 1
        size += st.st_blocks * 512
        with os.scandir(p) as it:
            for ent in it:
                if ent.is_dir(follow_symlinks=False):
                    queue.append(ent.path)
                else:
                    assert ent.is_file(follow_symlinks=False)
                    files += 1
    return num,size,files

def publish(root, rows, variant):
    for h in rows:
        p = os.path.join(root,rel(h,variant))
        os.makedirs(os.path.dirname(p),exist_ok=True)
        with open(p,'xb') as f:
            f.write(payload(h))

def timed(fn, times=5):
    out=[]
    ref=None
    for _ in range(times):
        start=time.perf_counter_ns()
        x=fn()
        out.append(time.perf_counter_ns()-start)
        if ref is not None: assert x==ref
        ref=x
    return ref,out

def checkall(root, rows, variant):
    for h in rows:
        with open(os.path.join(root,rel(h,variant)),'rb') as f:
            assert f.read()==payload(h)

def readout(root, path, variant, cycle, phase, checks, n):
    (dirs,blocks,nfiles),scan=timed(lambda:inventory(root))
    assert nfiles==n
    paths=[os.path.join(root,rel(h,variant)) for h in checks]
    expected=b''.join(payload(h) for h in checks)
    def get():
        content=bytearray()
        for p in paths:
            with open(p,'rb') as f:
                content.extend(f.read())
        return bytes(content)
    ans,lookup=timed(get)
    assert ans==expected
    print(f'LR592 n={path} variant={variant} rep={cycle} phase={phase} dirs={dirs} blocks={blocks} files={nfiles} scan_ns={",".join(map(str,scan))} lookup1024_ns={",".join(map(str,lookup))}',flush=True)

def trial(scratch, n, variant, cycle):
    rows=[digest(i) for i in range(n)]
    rng=random.Random(59200+n)
    rng.shuffle(rows)
    live=rows[:n//8]
    add=[digest(i) for i in range(1000000,1000000+n//8)]
    def chosen(pop):
        return random.Random(111).sample(pop,min(len(pop),1024))
    with tempfile.TemporaryDirectory(prefix='layout-',dir=scratch) as root:
        start=time.perf_counter_ns()
        publish(root,rows,variant)
        print(f'LR592_create n={n} variant={variant} rep={cycle} elapsed_ns={time.perf_counter_ns()-start}',flush=True)
        checkall(root,rows,variant)
        readout(root,n,variant,cycle,'initial',chosen(rows),n)
        for h in rows[n//8:]: os.unlink(os.path.join(root,rel(h,variant)))
        checkall(root,live,variant)
        readout(root,n,variant,cycle,'expired',chosen(live),len(live))
        publish(root,add,variant)
        checkall(root,live+add,variant)
        readout(root,n,variant,cycle,'fresh',chosen(live+add),len(live+add))

if __name__=='__main__':
    for n in (4096,16384):
        for cycle,order in enumerate(((16,8,0),(8,0,16),(0,16,8))):
            for variant in order:
                trial(sys.argv[1],n,variant,cycle)
