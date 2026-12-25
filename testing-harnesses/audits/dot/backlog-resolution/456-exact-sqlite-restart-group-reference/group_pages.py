"""Bounded page-group restart archive reference, exact byte/digest verification.
No native format changes; all input consists of complete committed DB copies."""
from pathlib import Path
import hashlib, json, lzma, random, sqlite3, struct, sys, tempfile, time, zlib

H=hashlib.sha256
HEADER=struct.Struct('<8sIIII')
PAGE=struct.Struct('<II32s')
GROUP=struct.Struct('<QIB')
ROOT=struct.Struct('<Q32sI')
U32=struct.Struct('<I')
def encode(raw,codec):
    v=zlib.compress(raw,6) if codec==1 else lzma.compress(raw,preset=3)
    return (codec,v) if len(v)<len(raw) else (0,raw)
def build(ps,images,order,group_n,codec):
    by_hash={};pages=[];roots=[];slots=[]
    for img in images:
        refs=[]
        for slot,off in enumerate(range(0,len(img),ps)):
            b=img[off:off+ps];assert len(b)==ps;dig=H(b).digest()
            if dig in by_hash:
                idx=by_hash[dig];assert pages[idx]==b
            else:
                idx=len(pages);by_hash[dig]=idx;pages.append(b);slots.append(slot)
            refs.append(idx)
        roots.append((len(img),H(img).digest(),refs))
    ids=list(range(len(pages)))
    if order=='slot':ids.sort(key=lambda i:(slots[i],i))
    page_index=[None]*len(pages);directory=[];blobs=[];offset=0
    for start in range(0,len(ids),group_n):
        group=ids[start:start+group_n];number=len(blobs)
        for p,i in enumerate(group):page_index[i]=(number,p,H(pages[i]).digest())
        typ,blob=encode(b''.join(pages[i] for i in group),codec);directory.append((offset,len(blob),typ));blobs.append(blob);offset+=len(blob)
    return (HEADER.pack(b'ZSG456\0\0',ps,len(pages),len(blobs),len(roots))+
      b''.join(PAGE.pack(*r) for r in page_index)+b''.join(GROUP.pack(*r) for r in directory)+b''.join(blobs)+
      b''.join(ROOT.pack(n,h,len(refs))+b''.join(U32.pack(r) for r in refs) for n,h,refs in roots))
class Reader:
    def __init__(self,wire):
        self.w=wire;magic,self.ps,np,ng,nr=HEADER.unpack_from(wire);assert magic==b'ZSG456\0\0'
        at=HEADER.size;self.pages=[PAGE.unpack_from(wire,at+i*PAGE.size) for i in range(np)];at+=np*PAGE.size
        self.groups=[GROUP.unpack_from(wire,at+i*GROUP.size) for i in range(ng)];at+=ng*GROUP.size;self.start=at
        at+=sum(g[1] for g in self.groups);self.roots=[]
        for _ in range(nr):
            size,dig,n=ROOT.unpack_from(wire,at);at+=ROOT.size
            ids=struct.unpack_from('<'+'I'*n,wire,at);at+=4*n
            self.roots.append((size,dig,ids))
        assert at==len(wire)
    def get(self,id,decoded,counts):
        group,slot,dig=self.pages[id]
        if group not in decoded:
            off,n,typ=self.groups[group];v=self.w[self.start+off:self.start+off+n]
            raw=v if typ==0 else zlib.decompress(v) if typ==1 else lzma.decompress(v)
            assert len(raw)%self.ps==0
            decoded[group]=raw; counts[0]+=n+GROUP.size;counts[1]+=1;counts[2]+=len(raw)
        raw=decoded[group];p=raw[slot*self.ps:(slot+1)*self.ps]
        assert len(p)==self.ps and H(p).digest()==dig;return p
    def range(self,gen,off,n):
        _,_,ids=self.roots[gen];cache={};count=[0,0,0]
        first=off//self.ps;last=(off+n-1)//self.ps
        p=b''.join(self.get(ids[i],cache,count) for i in range(first,last+1))
        return p[off-first*self.ps:off-first*self.ps+n],count
    def whole(self,gen):
        size,dig,ids=self.roots[gen];cache={};count=[0,0,0]
        raw=b''.join(self.get(i,cache,count) for i in ids)
        assert len(raw)==size and H(raw).digest()==dig
        return raw
def main(root):
    for ps in (4096,16384):
        raw=[(root/f'p{ps}-{i}.sqlite').read_bytes() for i in range(4)]
        print(json.dumps(dict(ps=ps,sources=[H(b).hexdigest() for b in raw],original=sum(map(len,raw)),solid_xz=len(lzma.compress(b''.join(raw),preset=3)))),flush=True)
        rng=random.Random(456+ps);queries={}
        for n in (4096,65536):
            queries[n]=[(i:=j%4,rng.randrange(0,len(raw[i])-n+1),n) for j in range(128)]
        for codec in (1,2):
            for n in (4,16,64):
                for order in ('first','slot'):
                    t=time.process_time();wire=build(ps,raw,order,n,codec);enc=time.process_time()-t
                    r=Reader(wire)
                    for i,b in enumerate(raw):
                        got=r.whole(i);assert got==b
                        if i==len(raw)-1:
                            with tempfile.TemporaryDirectory() as d:
                                p=Path(d)/'restored.sqlite';p.write_bytes(got)
                                db=sqlite3.connect(p);assert db.execute('PRAGMA integrity_check').fetchone()==('ok',);db.close()
                    metrics={}
                    for q,qs in queries.items():
                        t=time.process_time();values=[]
                        for i,off,size in qs:
                            got,c=r.range(i,off,size);assert got==raw[i][off:off+size];values.append(c)
                        metrics[q]=dict(cpu=time.process_time()-t,compressed_read=sum(v[0] for v in values),groups=sum(v[1] for v in values),decoded_read=sum(v[2] for v in values),max_groups=max(v[1] for v in values))
                    print(json.dumps(dict(ps=ps,codec=codec,group=n,order=order,wire=len(wire),groups=len(r.groups),unique_pages=len(r.pages),encode_cpu=enc,reads=metrics)),flush=True)
if __name__=='__main__':main(Path(sys.argv[1]))
