#!/usr/bin/env python3
"""Test front coding a detached roster; all offsets/times priced, no timing."""
import bisect,hashlib,json,random,struct,sys,tarfile,uuid
from pathlib import Path

def load(root):
    for line in (root/"lr874/archive-inputs.sha256").read_text().splitlines():
        digest,f=line.split()
        if not any(x in f for x in ("8.24.0","3.8.9")):continue
        p=root/f
        assert hashlib.sha256(p.read_bytes()).hexdigest()==digest
        with tarfile.open(p) as a:
            yield p.name,sorted(m.name.split("/",1)[1].encode() for m in a if m.isfile() and "/" in m.name)

def names(xs,multiple,randomize=False):
    result=[]
    for z in range(multiple):
        for i,key in enumerate(xs):
            if multiple>1:key=f"tenant-{z:04d}/".encode()+key
            if randomize:key=hashlib.sha256(key).hexdigest().encode()
            for j in range(1+(i%19==0)):
                raw=bytearray(hashlib.sha256(key+bytes([j])).digest()[:16])
                raw[6]=(raw[6]&15)|112
                raw[8]=(raw[8]&63)|128
                id=str(uuid.UUID(bytes=bytes(raw))).encode()
                result.append((key,id))
    return sorted(result)

def compare(rows,block):
    frames=bytearray();starts=[];prefixes=[]
    prev=b""
    for i,(k,u) in enumerate(rows):
        if i%block==0:
            prev=b""
            starts.append(len(frames))
            prefixes.append((k,u))
        n=0
        while n<min(len(k),len(prev)) and k[n]==prev[n]:n+=1
        suffix=k[n:]
        frames.extend(struct.pack("<HH",n,len(suffix)))
        frames.extend(suffix)
        # IDs/time would live separately in fixed columns; UUIDs are unchanged.
        prev=k
    ids=b"".join(u for _,u in rows)
    def parsed(j):
        off=starts[j]
        prev=b""
        a=j*block
        for i in range(a,min(len(rows),a+block)):
            pref,n=struct.unpack_from("<HH",frames,off);off+=4
            k=prev[:pref]+bytes(frames[off:off+n]);off+=n
            yield k,ids[36*i:36*(i+1)]
            prev=k
    assert [x for j in range(len(starts)) for x in parsed(j)]==rows
    # 40-byte arena row = offsets + time.Time including layout padding.
    # The compact price includes dedicated untouched time and UUID columns,
    # restart offset, and a separate full anchor key + anchor UUID + 8B index
    # entry. No credit assumed for binary ID conversion or alloc rounding.
    arena=sum(len(k)+36+40 for k,_ in rows)
    packed=len(frames)+len(ids)+24*len(rows)+sum(len(k)+36+8+4 for k,_ in prefixes)
    rng=random.Random(7091)
    extra=[]
    for j in range(1200):
        key,id=rows[rng.randrange(len(rows))]
        if j%4==0: id=b"~"  # key-marker without upload-id-marker
        if j%13==0:key+=b"/"
        marker=(key,id);n=[1,8,32][j%3]
        i=bisect.bisect_right(rows,marker)
        start=max(0,bisect.bisect_right(prefixes,marker)-1)
        yes=[];decoded=0
        for r in range(start,len(starts)):
            for row in parsed(r):
                decoded+=1
                if row>marker:yes.append(row)
                if len(yes)==n:break
            if len(yes)==n:break
        assert yes==rows[i:i+n],(j,marker)
        extra.append(decoded-len(yes))
    extra.sort()
    return dict(rows=len(rows),restart=block,arena_bytes=arena,compressed_bytes=packed,
                fits4mib=packed<=4<<20,p95_extra_rows=extra[1139],max_extra_rows=max(extra),exact_queries=len(extra))

for label,xs in load(Path(sys.argv[1]) if len(sys.argv)>1 else Path(".")):
    for shape,z in (("original",names(xs,1)),("tenant11",names(xs,11)),("tenant16",names(xs,16)),("hash",names(xs,4,True))):
        for width in (8,16,32):
            print(json.dumps(dict(family=label,shape=shape,**compare(z,width)),sort_keys=True))
