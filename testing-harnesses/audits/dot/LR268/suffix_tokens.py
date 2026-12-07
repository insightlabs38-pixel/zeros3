#!/usr/bin/env python3
"""Bound a shared 1-byte static token table after existing key front coding."""
from collections import Counter
from pathlib import Path
import hashlib
import sys
import tarfile
import zlib

def uvb(n):
    return max(1, (n.bit_length()+6)//7)

def file_keys(path):
    with tarfile.open(path, "r:*") as f:
        return sorted({b"objects\0"+r.name.encode("utf-8","surrogateescape") for r in f if r.isreg()})

def lcp(a,b):
    n=0
    for u,v in zip(a,b):
        if u!=v: break
        n+=1
    return n

def pages(keys,payload):
    rows=[]; count=0
    for k in keys:
        restart=len(rows)%16==0
        prefix=0 if restart else lcp(rows[-1][0],k)
        tail=k[prefix:]
        count+=uvb(prefix)+uvb(len(tail))+uvb(payload)+len(tail)+payload
        rows.append((k,prefix,tail,restart))
        if count>=16384:
            yield rows,count+12+(len(rows)+15)//16*4+16+len(rows[0][0])
            rows=[];count=0
    if rows: yield rows,count+12+(len(rows)+15)//16*4+16+len(rows[0][0])

def fit(files):
    hits=Counter()
    for keys in files:
        for rows,_ in pages(keys,144):
            for _,_,tail,restart in rows:
                if restart: continue
                for i in range(len(tail)):
                    for w in range(2,min(8,len(tail)-i)+1):
                        hits[tail[i:i+w]]+=1
    ranked=sorted(hits,key=lambda x:(-((len(x)-1)*hits[x]-len(x)-1),-len(x),x))
    return ranked[:127]

def code_tail(s,table,optimal):
    def choices(i):
        if s[i]<128:
            yield 1,s[i]
        else:
            yield 1,255
        for w in range(2,min(8,len(s)-i)+1):
            t=table.get(s[i:i+w])
            if t is not None: yield w,t
    best=[]
    if optimal:
        cost=[0]*(len(s)+1);best=[None]*len(s)
        for i in range(len(s)-1,-1,-1):
            w,t=min(choices(i),key=lambda q:((2 if q[1]==255 else 1)+cost[i+q[0]],-q[0],q[1]))
            cost[i]=(2 if t==255 else 1)+cost[i+w]
            best[i]=w,t
    out=bytearray();i=0
    while i<len(s):
        w,t=best[i] if optimal else max(choices(i),key=lambda q:q[0])
        out.append(t)
        if t==255: out.append(s[i])
        i+=w
    return bytes(out)

def decode(s,symbols):
    i=0; out=bytearray()
    while i<len(s):
        t=s[i]; i+=1
        if t<128: out.append(t)
        elif t<255: out.extend(symbols[t-128])
        else: out.append(s[i]);i+=1
    return out

def compare(keys,payload,symbols):
    table={s:i+128 for i,s in enumerate(symbols)}
    # Model one format/digest overhead and one per-page mode byte. Native
    # page filenames, first keys, restarts, payloads and CRC width stay priced.
    overhead=40+sum(1+len(s) for s in symbols)
    exact=0; raw=0; gp=0; dp=0; bz=0; g_pages=0; d_pages=0; n_pages=0
    for rows,base in pages(keys,payload):
        free=go=do=0; suffix=bytearray(); prev=b""
        for key,shared,tail,restart in rows:
            if restart:
                prev=key
                continue
            g=code_tail(tail,table,False); d=code_tail(tail,table,True)
            assert len(d)<=len(g)
            assert prev[:shared]+decode(g,symbols)==key==prev[:shared]+decode(d,symbols)
            exact+=2
            prev=key
            suffix.extend(tail)
            free+=len(tail)+uvb(len(tail))
            go+=len(g)+uvb(len(g)); do+=len(d)+uvb(len(d))
        raw+=base
        n_pages+=1
        gp+=1+min(0,go-free)
        dp+=1+min(0,do-free)
        g_pages+=go<free
        d_pages+=do<free
        # Accounting comparator: deflate the suffix lane as a block but
        # keep every original row length. Not a point-seek equivalent.
        bz+=1+min(0,len(zlib.compress(suffix,6))+4-len(suffix))
    return n_pages,exact,overhead,raw,raw+gp+overhead,raw+dp+overhead,raw+bz,g_pages,d_pages

args=sys.argv[1:]; split=args.index("--")
train=list(map(Path,args[:split]));test=list(map(Path,args[split+1:]))
assert len(train)>=2 and len(test)>=2 and not set(train)&set(test)
for p in (*train,*test):
    print(("train" if p in train else "heldout"),p.name,hashlib.sha256(p.read_bytes()).hexdigest(),sep="\t",file=sys.stderr)
dev=[file_keys(p) for p in train]
symbols=fit(dev); assert len(set(symbols))==127
print("table_sha256",hashlib.sha256(b"".join(bytes([len(s)])+s for s in symbols)).hexdigest(),file=sys.stderr)
print("cohort\tkeys\tpayload\tpages\texact\ttable_B\tcurrent_B\tgreedy_total_B\tdp_total_B\tblock_zlib_control_B\tgreedy_on\tdp_on")
held={p.name:file_keys(p) for p in test}
held["combined-heldout"]=sorted(set().union(*held.values()))
for name,keys in held.items():
    for payload in (8,64,144,320):
        print(name,len(keys),payload,*compare(keys,payload,symbols),sep="\t")
