#!/usr/bin/env python3
"""Simulate the DF94 namespace page cache using public archive path lengths."""
from collections import OrderedDict
from pathlib import Path
import hashlib
import json
import random
import tarfile

def varint(n):
    return max(1,(n.bit_length()+6)//7)

def layout(file):
    with tarfile.open(file,"r:*") as a:
        ks=sorted({b"bkt\0"+m.name.encode("utf-8","surrogateescape") for m in a if m.isfile()})
    sizes=[]
    body=rows=0
    last=b""
    for k in ks:
        shared=0
        if rows%16:
            for x,y in zip(k,last):
                if x!=y:
                    break
                shared+=1
        suffix=len(k)-shared
        body+=varint(shared)+varint(suffix)+varint(88)+suffix+88
        rows+=1
        if body>=16*1024:
            sizes.append(body+(rows+15)//16*4+12)
            body=rows=0
        last=k
    if rows:
        sizes.append(body+(rows+15)//16*4+12)
    return sizes,len(ks)

def shard(gen,page):
    return (((gen*0x9e3779b97f4a7c15+page*0xff51afd7ed558ccd)&((1<<64)-1))>>32)%16

def generate(n,cap_pages,shape):
    r=random.Random(847)
    hot=max(24,cap_pages//8)
    for wave in range(9):
        for _ in range(420):
            yield (0,r.randrange(hot),False,0,0)
        if shape=="isolated":
            start=(wave*(cap_pages+1)) % (n-cap_pages)
            count=min(cap_pages+cap_pages//5,n-start)
        elif shape=="repeat-fit":
            start=hot+16
            count=cap_pages*2//3
        elif shape=="repeat-over":
            start=hot+16
            count=min(cap_pages+cap_pages//5,n-start)
        else:
            start=hot+16
            count=min(cap_pages//2,n-start)
        for i in range(count):
            yield (0,start+i,True,i,count)
            if i%17==0 and shape!="repeat-fit":
                yield (0,r.randrange(hot),False,0,0)
        for _ in range(320):
            if shape=="short-mixed":
                p=r.randrange(n-4)
                for j in range(4):
                    yield (0,p+j,False,j,0)
            else:
                yield (0,r.randrange(hot),False,0,0)
        # Recent and previous generations can coexist. Replay a controlled
        # view identity change without aliasing pages or modifying old keys.
        if wave==4:
            for k in range(hot//2):
                yield (1,k,False,0,0)

def replay(pages,mib,shape,policy):
    cap=mib*1024*1024
    ghost_slots=128 if policy=="second-touch" else 0
    local=(cap-16*ghost_slots*32)//16  # budget metadata charged against this model
    slots=[OrderedDict() for _ in range(16)]
    ghosts=[OrderedDict() for _ in range(16)]
    cur=[0]*16
    hit=[0,0];miss=[0,0];read=[0,0]
    checksum=hashlib.sha256()
    for g,p,scan,i,span in generate(len(pages),cap//(16*1024),shape):
        j=shard(g,p);k=(g,p);size=pages[p];lane=int(scan)
        checksum.update(f"{g}:{p}:{size};".encode())
        cache=slots[j]
        if k in cache:
            hit[lane]+=1
            cache.move_to_end(k)
            continue
        miss[lane]+=1;read[lane]+=size
        allow=True
        if scan and i>=8 and policy!="stock":
            if policy=="head-only":
                allow=False
            elif policy=="declared-over":
                allow=span<=cap//(16*1024)
            else:
                q=ghosts[j]
                allow=k in q
                q[k]=None
                q.move_to_end(k)
                if len(q)>ghost_slots:
                    q.popitem(last=False)
        if allow and size<=local:
            cache[k]=size;cur[j]+=size
            while cur[j]>local:
                _,cost=cache.popitem(last=False)
                cur[j]-=cost
    return {"mode":policy,"foreground_hits":hit[0],"foreground_misses":miss[0],
            "sweep_hits":hit[1],"sweep_misses":miss[1],"foreground_bytes":read[0],
            "sweep_bytes":read[1],"total_read_bytes":sum(read),"trace_digest":checksum.hexdigest(),
            "resident_final_bytes":sum(cur),"ghost_bytes_reserved":16*ghost_slots*32}

if __name__=="__main__":
    packs=list(sorted(Path("lr735/fixture").glob("*.tar.gz")))
    assert len(packs)==4
    layouts=[]
    for file in packs:
        sizes,n=layout(file)
        layouts.append({"archive":file.name,"sha256":hashlib.sha256(file.read_bytes()).hexdigest(),"rows":n,"page_bytes":sum(sizes),"pages":sizes})
    results=[]
    for ls in (layouts[:2],layouts[2:]):
        template=[p for l in ls for p in l["pages"]]
        pages=(template*((4608+len(template)-1)//len(template)))[:4608]
        for mib in (8,32):
            for shape in ("isolated","repeat-fit","repeat-over","short-mixed"):
                rows=[replay(pages,mib,shape,policy) for policy in ("stock","head-only","second-touch","declared-over")]
                assert len({r["trace_digest"] for r in rows})==1
                results.append({"family":[l["archive"] for l in ls],"cap_mib":mib,"trace":shape,"arms":rows})
    print(json.dumps({"archives":[{**l,"pages":len(l["pages"])} for l in layouts],
                      "model_payload_bytes":88,"layout_pages":4608,"lanes":results},indent=2))
