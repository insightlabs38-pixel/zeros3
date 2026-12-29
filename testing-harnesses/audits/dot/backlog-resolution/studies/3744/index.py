"""Disk-resident exact configured-band membership, not exact similarity or storage equality."""
import pathlib,sys,hashlib,json,struct,heapq,mmap,tempfile,os,time
B=8
def sha(x):return hashlib.sha256(x).hexdigest()
def identity(d):return d['release']+'/'+d['path']
def internal(ds):
    removed=set()
    for b in range(B):
        winners={}
        for d in sorted(ds,key=identity):
            key=d['keys'][b];i=identity(d)
            if key in winners:removed.add(i)
            else:winners[key]=i
    return [d for d in ds if identity(d) not in removed]
def keys(ds):return [set(d['keys'][b] for d in ds) for b in range(B)]
def union(bytag,exclude=None):
    out=[set()for _ in range(B)]
    for t,ks in bytag.items():
        if t!=exclude:
            for b in range(B):out[b].update(ks[b])
    return out
def oracle_screen(ds,bytag,exclude=None):
    u=union(bytag,exclude)
    return {identity(d) for d in ds if any(k in u[b] for b,k in enumerate(d['keys']))}
def atomic(path,b):
    q=path.with_suffix(path.suffix+'.tmp')
    with q.open('wb')as f:
        f.write(b);f.flush();os.fsync(f.fileno())
    q.replace(path)
def read_values(p):
    with p.open('rb')as f:
        while True:
            x=f.read(8)
            if not x:return
            assert len(x)==8
            yield struct.unpack('<Q',x)[0]
def write_sorted(p,seq):
    q=p.with_suffix(p.suffix+'.tmp');prev=None;count=0
    with q.open('wb')as f:
        for v in seq:
            if prev!=v:
                assert prev is None or prev<v
                f.write(struct.pack('<Q',v));count+=1;prev=v
        f.flush();os.fsync(f.fileno())
    q.replace(p);return count*8
class Index:
    def __init__(self,root,T):
        self.root=root;self.T=T;self.segments=[];self.sidecars={};self.latest=None
        self.compact_bytes=0;self.withdraw_bytes=0;self.compares=0;self.screen_s=0.;self.write_s=0.
        self.commits=0;self.merges=0;self.save()
    def save(self):
        atomic(self.root/'manifest.json',json.dumps(dict(latest=self.latest,segments=self.segments,sidecars=self.sidecars),sort_keys=True,separators=(',',':')).encode())
        fd=os.open(self.root,os.O_RDONLY|os.O_DIRECTORY)
        try:os.fsync(fd)
        finally:os.close(fd)
    def screen(self,docs,exclude=None):
        start=time.perf_counter();views=[[] for _ in range(B)]
        handles=[]
        try:
            for s in self.segments:
                if exclude in s['tags']:
                    if len(s['tags'])!=1:raise ValueError("historical retry needs withdrawal/rebuild")
                    continue
                for b,path in enumerate(s['files']):
                    f=(self.root/path).open('rb')
                    if os.fstat(f.fileno()).st_size:
                        m=mmap.mmap(f.fileno(),0,access=mmap.ACCESS_READ);views[b].append(m);handles.append((f,m))
                    else:f.close()
            def has(m,k):
                lo,hi=0,len(m)//8
                while lo<hi:
                    i=(lo+hi)//2;self.compares+=1;x=struct.unpack_from('<Q',m,i*8)[0]
                    if x<k:lo=i+1
                    elif x>k:hi=i
                    else:return True
                return False
            result={identity(d) for d in docs if any(any(has(m,k) for m in views[b]) for b,k in enumerate(d['keys']))}
        finally:
            for f,m in handles:m.close();f.close()
        self.screen_s+=time.perf_counter()-start
        return result
    def commit(self,tag,ks,protected=False):
        start=time.perf_counter()
        if tag in self.sidecars:
            seg=[s for s in self.segments if tag in s['tags']]
            if len(seg)!=1 or seg[0]['tags']!=[tag]:raise ValueError("tag replace requires withdrawal/rebuild")
            for b,path in enumerate(self.sidecars[tag]):assert list(read_values(self.root/path))==sorted(ks[b])
            self.segments.remove(seg[0])
            files=self.sidecars[tag]
        else:
            files=[f"side-{tag}-{b}.bin" for b in range(B)]
            for b,path in enumerate(files):write_sorted(self.root/path,sorted(ks[b]))
            self.sidecars[tag]=files
        self.segments.append(dict(tags=[tag],level=0,protected=protected,files=files))
        self.latest=tag;self.commits+=1;self.save();self.compact();self.write_s+=time.perf_counter()-start
    def build(self,tags,level,prefix):
        taghash=sha('|'.join(tags).encode())[:16];files=[]
        for b in range(B):
            path=f"{prefix}-{level}-{taghash}-{b}.bin"
            n=write_sorted(self.root/path,heapq.merge(*(read_values(self.root/self.sidecars[t][b]) for t in tags)))
            files.append(path)
            if prefix=='merge':self.compact_bytes+=n
            else:self.withdraw_bytes+=n
        return dict(tags=tags,level=level,protected=False,files=files)
    def gc(self):
        live={p for paths in self.sidecars.values() for p in paths}|{p for s in self.segments for p in s['files']}
        for p in self.root.glob('*.bin'):
            if p.name not in live:p.unlink()
    def compact(self):
        while True:
            levels=sorted({s['level'] for s in self.segments});chosen=None
            for level in levels:
                elig=[s for s in self.segments if s['level']==level and not s['protected'] and self.latest not in s['tags']]
                if len(elig)>=self.T:chosen=elig[:self.T];break
            if chosen is None:return
            tags=sorted(t for s in chosen for t in s['tags']);assert len(tags)==len(set(tags))
            # Actual current-level segment merge, not re-reading sidecars.
            files=[];level=chosen[0]['level']+1;taghash=sha('|'.join(tags).encode())[:16]
            for b in range(B):
                path=f"merge-{level}-{taghash}-{b}.bin"
                self.compact_bytes+=write_sorted(self.root/path,heapq.merge(*(read_values(self.root/s['files'][b]) for s in chosen)))
                files.append(path)
            for s in chosen:self.segments.remove(s)
            self.segments.append(dict(tags=tags,level=level,protected=False,files=files));self.merges+=1;self.save();self.gc()
    def withdraw(self,tag):
        affected=[s for s in self.segments if tag in s['tags']];assert len(affected)==1
        old=affected[0];self.segments.remove(old);tags=[t for t in old['tags'] if t!=tag]
        before=self.withdraw_bytes
        if tags:self.segments.append(self.build(tags,old['level'],'withdraw'))
        del self.sidecars[tag]
        if self.latest==tag:self.latest=None
        self.save();self.gc()
        return len(old['tags']),self.withdraw_bytes-before
    def verify(self,bytag):
        live=[set()for _ in range(B)];tags=set()
        for s in self.segments:
            assert tags.isdisjoint(s['tags']);tags.update(s['tags'])
            expected=union({t:bytag[t] for t in s['tags']})
            for b,path in enumerate(s['files']):
                got=list(read_values(self.root/path));assert got==sorted(expected[b]);live[b].update(got)
        assert tags==set(bytag) and live==union(bytag)
    def storage(self):
        fs=list(self.root.glob('*.bin'))+[self.root/'manifest.json']
        return dict(logical=sum(p.stat().st_size for p in fs),allocated=sum(p.stat().st_blocks*512 for p in fs),files=len(fs),segments=len(self.segments))
