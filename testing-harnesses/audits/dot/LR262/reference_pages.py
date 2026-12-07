#!/usr/bin/env python3
"""Exact reference-vector economics, not a persisted ZeroS3 format."""
import hashlib
import json
import pathlib
import random
import statistics
import sys
import zlib
from collections import defaultdict

def put(n):
    assert n >= 0
    b = bytearray()
    while n >= 128:
        b.append(128 | n & 127)
        n >>= 7
    b.append(n)
    return bytes(b)

def get(b, p):
    v = 0
    for k in range(0, 70, 7):
        cur = b[p]
        p += 1
        v |= (cur & 127) << k
        if cur < 128:
            return v, p
    raise ValueError("bad model varint")

def packed(b):
    x = zlib.compress(b, level=6)
    return b"\1" + x if len(x)<len(b) else b"\0" + b

def plain(b):
    return zlib.decompress(b[1:]) if b[0] else b[1:]

def emit(refs, names):
    return b"".join((h if names is None else put(names[h]))+put(n) for h,n in refs)

def read(b,names):
    b=plain(b)
    p=0
    ans=[]
    while p < len(b):
        if names is None:
            h=b[p:p+32]
            p+=32
        else:
            i,p=get(b,p)
            h=names[i]
        n,p=get(b,p)
        ans.append((h,n))
    assert p==len(b)
    return ans

def ords(b):
    p=0
    b=plain(b)
    ans=[]
    while p<len(b):
        i,p=get(b,p)
        n,p=get(b,p)
        ans.append((i,n))
    return ans

def blocks(refs,names,k):
    return [packed(emit(refs[i:i+k],names)) for i in range(0,len(refs),k)]

def price(ps):
    # Same modeled full SHA-256 + 8-byte position/length entry for every
    # independently addressable block/dictionary page.
    return sum(len(x)+40 for x in ps)

def p95(x):
    return sorted(x)[(len(x)*95+99)//100-1]

def study(case,releases,blocksize,page_size,layout):
    sets=[r[0] for r in releases]
    distinct=list(dict.fromkeys(h for rr in sets for h,_ in rr))
    if layout=="digest": distinct.sort()
    index={h:j for j,h in enumerate(distinct)}
    dictionary=[b"".join(distinct[i:i+page_size]) for i in range(0,len(distinct),page_size)]
    assert b"".join(dictionary)==b"".join(distinct)
    checked=[hashlib.sha256(b).digest() for b in dictionary]
    base=[blocks(rr,None,blocksize) for rr in sets]
    prop=[blocks(rr,index,blocksize) for rr in sets]
    bd=sum(price(x) for x in base)
    dp=price(dictionary)
    od=sum(price(x) for x in prop)
    bodies={}
    for _,stores in releases:
        for h,n in stores.items():
            assert h not in bodies or bodies[h]==n
            bodies[h]=n
    bodyfloor=sum(bodies.values())
    for rr,bb,pp in zip(sets,base,prop):
        assert [x for b in bb for x in read(b,None)]==rr
        assert [x for b in pp for x in read(b,distinct)]==rr
    rn=random.Random(262)
    ratios={1:[],4:[],16:[]}
    through=0
    for i,rr in enumerate(sets):
        for n in ratios:
            if len(rr)<n: continue
            for q in range(96):
                start=rn.randrange(len(rr)-n+1)
                stop=start+n
                a,z=start//blocksize,(stop-1)//blocksize+1
                blist=base[i][a:z]
                plist=prop[i][a:z]
                # The ordinal block must be decoded before the page file
                # positions are known. Only requested refs require dictionary pages.
                pos=start-a*blocksize
                orig=[r for b in blist for r in read(b,None)][pos:pos+n]
                subset=[r for b in plist for r in ords(b)][pos:pos+n]
                cand=[]
                fetched={}
                for ident,sz in subset:
                    j,slot=divmod(ident,page_size)
                    if j not in fetched:
                        fetched[j]=dictionary[j]
                        assert hashlib.sha256(fetched[j]).digest()==checked[j]
                    key=fetched[j][slot*32:(slot+1)*32]
                    assert len(key)==32
                    cand.append((key,sz))
                assert orig==cand==rr[start:stop]
                through+=1
                ratios[n].append((price(plist),price(plist)+price(fetched.values()),price(blist),len(fetched)))
    newest=sets[-1]
    newids=sorted({h for h,_ in newest})
    nd={h:i for i,h in enumerate(newids)}
    fresh=[b"".join(newids[i:i+page_size]) for i in range(0,len(newids),page_size)]
    newest_repacked=price(fresh)+price(blocks(newest,nd,blocksize))
    print(case,layout,len(sets),blocksize,page_size,sum(map(len,sets)),len(distinct),bd,dp,od,bodyfloor,
          f"{100*(bd-od-dp)/bd:.6f}",f"{100*(bd-od-dp)/(bd+bodyfloor):.6f}",
          price(base[-1]),dp+price(prop[-1]),newest_repacked,through,
          *(f"{p95([c/b for _,c,b,_ in ratios[n]]):.6f}" if ratios[n] else "-" for n in ratios),
          *(f"{statistics.median([w/b for w,_,b,_ in ratios[n]]):.6f}" if ratios[n] else "-" for n in ratios),sep="\t")

print("family\tlayout\treleases\trefsPerBlock\tdigestsPerPage\trefs\tdigests\tbase_B\tdict_B\tord_B\tnative_record_floor_B\treference_save_pct\tpriced_share_save_pct\tlatest_base_B\tlatest_pinned_B\tlatest_rebuilt_B\texactQueries\tcold_p95_1\tcold_p95_4\tcold_p95_16\twarm_median_1\twarm_median_4\twarm_median_16")
for f in sys.argv[1:]:
    p=pathlib.Path(f)
    fam=defaultdict(list)
    for row in (json.loads(x) for x in p.read_text().splitlines()):
        s=[(bytes.fromhex(x["id"]),x["plain"]) for x in row["records"]]
        data={bytes.fromhex(x["id"]):x["stored"]+row["perrecord"] for x in row["records"]}
        assert s and all(len(k)==32 and n>0 for k,n in s)
        fam[row["family"]].append((s,data))
    for family,entries in sorted(fam.items()):
        for k in (32,128):
            for page in (16,64,128):
                for layout in ("digest","first"):
                    study(f"{p.parent.parent.name}-{family}",entries,k,page,layout)
