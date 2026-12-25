"""Offline exact context-routed byte lanes with independent restart blocks.
All framing is serialized. No engine, production format, or external writes."""
from pathlib import Path
import bz2, hashlib, json, lzma, random, struct, sys, time, zlib

H=hashlib.sha256
HDR=struct.Struct('<8sIQI32s') # magic, block span, size, count, object SHA
DIR=struct.Struct('<QI')
BLOCK=struct.Struct('<BI32s')
LANE=struct.Struct('<BI')
CLS=bytes(0 if b in (9,10,13,32) else 1 if 97<=b<=122 else 2 if 65<=b<=90 else 3 if 48<=b<=57 else 4 if b in b'"\'\\/{}[]()<>;:,.=+-_*&|!?#@$%^~`' else 5 if b>=128 else 6 if b<32 else 7 for b in range(256))
N={3:8,4:16,5:64}
def context(mode,a,b):
    if mode==3:return CLS[b]
    if mode==4:return b>>4
    return CLS[a]*8+CLS[b]
def zraw(x):
    z=zlib.compress(x,6)
    return (1,z) if len(z)<len(x) else (0,x)
def encode_block(raw,mode):
    if mode==0:return BLOCK.pack(0,len(raw),H(raw).digest())+raw
    if mode in (1,2,6):
        data=zlib.compress(raw,6) if mode==1 else lzma.compress(raw,preset=3) if mode==2 else bz2.compress(raw,compresslevel=5)
        return BLOCK.pack(mode,len(raw),H(raw).digest())+data if len(data)<len(raw) else encode_block(raw,0)
    lanes=[bytearray() for _ in range(N[mode])];a=b=0
    for c in raw:lanes[context(mode,a,b)].append(c);a,b=b,c
    payload=[]
    for lane in lanes:
        kind,data=zraw(bytes(lane));payload.append(LANE.pack(kind,len(data))+data)
    body=b''.join(payload)
    return BLOCK.pack(mode,len(raw),H(raw).digest())+body if len(body)<len(raw) else encode_block(raw,0)
def decode_block(w):
    mode,n,dig=BLOCK.unpack_from(w);p=w[BLOCK.size:]
    if mode==0:raw=p
    elif mode==1:raw=zlib.decompress(p)
    elif mode==2:raw=lzma.decompress(p)
    elif mode==6:raw=bz2.decompress(p)
    else:
        lanes=[];at=0
        for _ in range(N[mode]):
            kind,k=LANE.unpack_from(p,at);at+=LANE.size
            data=p[at:at+k];at+=k;assert len(data)==k
            lanes.append(zlib.decompress(data) if kind==1 else data)
        assert at==len(p)
        at=[0]*len(lanes);r=bytearray(n);a=b=0
        for i in range(n):
            k=context(mode,a,b);c=lanes[k][at[k]];at[k]+=1;r[i]=c;a,b=b,c
        assert at==list(map(len,lanes));raw=bytes(r)
    assert len(raw)==n and H(raw).digest()==dig
    return raw
def archive(raw,span,mode):
    blocks=[];dire=[];at=0;modes={}
    for off in range(0,len(raw),span):
        b=raw[off:off+span]
        if mode==7:frame=min((encode_block(b,k) for k in (1,3,4,5)),key=len)
        else:frame=encode_block(b,mode)
        modes[frame[0]]=modes.get(frame[0],0)+1
        dire.append(DIR.pack(at,len(frame)));blocks.append(frame);at+=len(frame)
    return HDR.pack(b'ZCL467\0\0',span,len(raw),len(blocks),H(raw).digest())+b''.join(dire)+b''.join(blocks),modes
class Reader:
    def __init__(self,w):
        self.w=w;magic,self.span,self.n,count,self.sha=HDR.unpack_from(w);assert magic==b'ZCL467\0\0'
        self.dir=[DIR.unpack_from(w,HDR.size+i*DIR.size) for i in range(count)];self.start=HDR.size+DIR.size*count
        assert self.start+sum(n for _,n in self.dir)==len(w)
    def block(self,i):
        off,n=self.dir[i];p=self.w[self.start+off:self.start+off+n]
        return decode_block(p),n
    def whole(self):
        raw=b''.join(self.block(i)[0] for i in range(len(self.dir)));assert len(raw)==self.n and H(raw).digest()==self.sha;return raw
    def read(self,off,n):
        first=off//self.span;last=(off+n-1)//self.span
        v=[self.block(i) for i in range(first,last+1)]
        return b''.join(x[0] for x in v)[off-first*self.span:off-first*self.span+n],sum(x[1] for x in v),sum(len(x[0]) for x in v)
def main(root):
    js=b"".join(p.read_bytes()+b"\n" for p in sorted((root/"ref64-structured/formatjs-locale/01/locale-data").glob("*.js")))
    wheels=sorted((root/"reference51/holdout").glob("*/*.whl"))
    corpora=[
        ("Go",(root/"wholetrace47/corpus/8ac0aa78d7a14b41367e2120a29530ae62e2fdc3.go.txt").read_bytes()),
        ("CLDR",(root/"ingest84/corpus/real-cldr-crd-concat").read_bytes()),
        ("actual-JS-concatenation",js),
        ("ELF-control",(root/"elf116-corpus/rg-15.1.0.elf").read_bytes()),
        ("wheel-control",wheels[0].read_bytes()),
    ]
    for name,raw in corpora:
        if len(raw)<65536:continue
        # Bound compute but use 3 separated parts of the authentic input.
        full_sha=H(raw).hexdigest();n=min(len(raw),2<<20)
        if len(raw)>n:
            part=n//3;offsets=[0,(len(raw)-part)//2,len(raw)-part];raw=b''.join(raw[i:i+part] for i in offsets)
        else:offsets=[0]
        rng=random.Random(467);qs=[(rng.randrange(len(raw)-4096+1),4096) for _ in range(64)]
        print(json.dumps(dict(family=name,source_sha=full_sha,fixture_sha=H(raw).hexdigest(),sample_offsets=offsets,bytes=len(raw))),flush=True)
        for span in (64<<10,256<<10):
            for mode in (1,2,6,3,4,5,7):
                at=time.process_time();wire,counts=archive(raw,span,mode);elapsed=time.process_time()-at
                r=Reader(wire);at=time.process_time();assert r.whole()==raw;whole=time.process_time()-at
                at=time.process_time();compressed=decoded=0
                for off,n in qs:
                    got,c,d=r.read(off,n);assert got==raw[off:off+n];compressed+=c;decoded+=d
                print(json.dumps(dict(family=name,span=span,mode=mode,wire=len(wire),block_modes=counts,encode_cpu=elapsed,whole_cpu=whole,range_cpu=time.process_time()-at,range_queries=len(qs),range_encoded=compressed,range_decoded=decoded)),flush=True)
if __name__=='__main__':main(Path(sys.argv[1]))
