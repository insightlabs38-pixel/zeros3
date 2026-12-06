#!/usr/bin/env python3
"""Static byte-exact decimal-template recipes; executable payloads are never stored."""
from collections import Counter, defaultdict
import re
import zlib

CAP=65536
MAX_SHAPES=64
DIGITS=re.compile(rb"[0-9]{1,}")
MAGIC=b"ZR9\x01"

def uv(v):
    if v<0: raise ValueError("negative varint")
    out=bytearray()
    while v>=128:
        out.append((v&127)|128); v>>=7
    out.append(v)
    return bytes(out)

def deflate(b,level=6):
    z=zlib.compressobj(level,zlib.DEFLATED,-15)
    return z.compress(b)+z.flush()

class Reader:
    def __init__(self,b):
        self.b=b;self.p=0
    def take(self,n):
        if n<0 or self.p+n>len(self.b): raise ValueError("length exceeds recipe")
        x=self.b[self.p:self.p+n];self.p+=n
        return x
    def uv(self):
        n=0
        for s in range(0,70,7):
            x=self.take(1)[0];n|=(x&127)<<s
            if x<128:return n
        raise ValueError("overlong recipe integer")
    def end(self):
        if self.p!=len(self.b):raise ValueError("trailing recipe bytes")

def tokenize(row):
    lit=[]; widths=[]; val=[]; old=0
    for m in DIGITS.finditer(row):
        w=m.end()-m.start()
        if w>18 or len(widths)>=24:return None,()
        lit.append(row[old:m.start()]);widths.append(w);val.append(m.group())
        old=m.end()
    if not val:return None,()
    lit.append(row[old:])
    return (tuple(lit),tuple(widths)),tuple(val)

def packBCD(d):
    out=bytearray((len(d)+1)//2)
    for i,b in enumerate(d):
        if i&1:out[i//2]|=b-48
        else:out[i//2]=(b-48)<<4
    return bytes(out)

def unpackBCD(p,n):
    if len(p)!=(n+1)//2:raise ValueError("BCD length")
    d=bytearray(n)
    for i in range(n):
        v=(p[i//2]&15) if i&1 else (p[i//2]>>4)
        if v>9:raise ValueError("invalid digit")
        d[i]=48+v
    return bytes(d)

def zigzag(v):
    return v*2 if v>=0 else -v*2-1

def column(xs,mode):
    raw=b"".join(xs)
    choices=[(0,raw)]
    if mode in ("bcd","adaptive"):
        choices.append((1,packBCD(raw)))
    if mode in ("delta","adaptive"):
        old=0; vals=[]
        for s in xs:
            v=int(s);vals.append(uv(zigzag(v-old)));old=v
        choices.append((2,b"".join(vals)))
    # Include coding tag and byte count. Outer frame compression is accounted for
    # again using the exact whole payload; this subchoice is a fixed heuristic.
    return min(choices,key=lambda x:(len(deflate(x[1],3))+len(uv(len(x[1]))),x[0]))

def encode(src,mode,minfreq=3):
    if len(src)>CAP or mode not in ("bcd","delta","adaptive"):raise ValueError("bad frame request")
    rows=src.splitlines(keepends=True)
    ts=[tokenize(s) for s in rows]
    freq=Counter(k for k,_ in ts if k is not None)
    chosen=[k for k,n in sorted(freq.items(),key=lambda q:(-q[1],q[0])) if n>=minfreq][:MAX_SHAPES]
    ids={k:i+1 for i,k in enumerate(chosen)}
    vals=defaultdict(list); order=bytearray(); escapes=bytearray()
    for row,(key,v) in zip(rows,ts):
        index=ids.get(key,0);order.append(index)
        if index:
            vals[index].append(v)
        else:
            escapes.extend(uv(len(row)));escapes.extend(row)
    out=bytearray(MAGIC+uv(len(src))+uv(len(chosen))+uv(len(rows)))
    out.extend(order);out.extend(uv(len(escapes)));out.extend(escapes)
    for i,(lit,widths) in enumerate(chosen,1):
        out.extend(uv(len(widths)))
        for s in lit:
            out.extend(uv(len(s)));out.extend(s)
        out.extend(bytes(widths))
        for k in range(len(widths)):
            typ,p=column([r[k] for r in vals[i]],mode)
            out.append(typ);out.extend(uv(len(p)));out.extend(p)
    return bytes(out)

def decode(payload):
    r=Reader(payload)
    if r.take(len(MAGIC))!=MAGIC:raise ValueError("recipe magic")
    size,n,nrows=r.uv(),r.uv(),r.uv()
    if size>CAP or n>MAX_SHAPES or nrows>size:raise ValueError("frame limits")
    rows=r.take(nrows)
    if any(x>n for x in rows):raise ValueError("shape id outside frame")
    escapes=Reader(r.take(r.uv()))
    freq=Counter(rows); templates=[None]; alloc=0
    for j in range(1,n+1):
        slots=r.uv()
        if not 1<=slots<=24 or freq[j]==0:raise ValueError("recipe shape limits")
        lit=[r.take(r.uv()) for _ in range(slots+1)]
        widths=r.take(slots)
        if any(not 1<=w<=18 for w in widths):raise ValueError("digit width")
        alloc+=(sum(map(len,lit))+sum(widths))*freq[j]
        if alloc>size:raise ValueError("declared output exceeded")
        cols=[]
        for w in widths:
            kind,p=r.take(1)[0],r.take(r.uv())
            count=freq[j]
            if kind==0:
                if len(p)!=count*w or not p.isdigit():raise ValueError("decimal stream")
                chars=p
            elif kind==1:
                chars=unpackBCD(p,count*w)
            elif kind==2:
                d=Reader(p);out=bytearray();v=0
                for _ in range(count):
                    u=d.uv();v+=(u//2 if not u&1 else -(u//2)-1)
                    if not 0<=v<10**w:raise ValueError("digits out of width")
                    out.extend(str(v).zfill(w).encode("ascii"))
                d.end();chars=bytes(out)
            else:raise ValueError("unknown recipe opcode")
            cols.append(chars)
        templates.append((lit,widths,cols))
    r.end()
    visits=Counter()
    out=bytearray()
    for j in rows:
        if not j:
            out.extend(escapes.take(escapes.uv()))
        else:
            lit,widths,cols=templates[j];i=visits[j];visits[j]+=1
            for p,w,c in zip(lit,widths,cols):
                out.extend(p);out.extend(c[i*w:(i+1)*w])
            out.extend(lit[-1])
        if len(out)>size:raise ValueError("frame overflow")
    escapes.end()
    if len(out)!=size:raise ValueError("frame length differs")
    return bytes(out)

if __name__=="__main__":
    import random
    r=random.Random(89)
    trials=[b"",b"abc",b"\n\r\n",b"".join(f"row {i:06}: value 00100\n".encode() for i in range(201))]
    for k in range(200):
        b=r.randbytes(r.randint(0,65536))
        if k%2:b=(b"hello row072 device=006 inspect again\r\n"*r.randint(0,500))+b[:1024]
        trials.append(b)
    for b in trials:
        for mode in ("bcd","delta","adaptive"):
            assert decode(encode(b,mode))==b
    print(f"{3*len(trials)} exact grammar checks passed")
