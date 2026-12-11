"""Closed archive layout model: data bytes and decode amplification only."""
import argparse
from array import array
from collections import defaultdict, deque
import hashlib
from pathlib import Path
import random
import statistics
import tarfile
import zlib

FRAGMENT = 16384

def load_tar(path):
    bodies, names, slices, offsets = [], [], [], []
    with tarfile.open(path, "r:*") as t:
        for item in t:
            if not item.isfile() or not item.size:
                continue
            with t.extractfile(item) as f:
                data = f.read()
            names.append(item.name)
            chunks = tuple(range(len(bodies), len(bodies)+(len(data)+FRAGMENT-1)//FRAGMENT))
            slices.append(chunks)
            offsets.extend([len(names)-1]*len(chunks))
            bodies.extend(data[x:x+FRAGMENT] for x in range(0,len(data),FRAGMENT))
    return bodies, names, slices, offsets

def flags(records):
    marks=[]
    for buf in records:
        ss=set()
        for at in range(0,len(buf),2048):
            p=buf[at:at+2048]
            ss.add(max(zlib.crc32(p[x:x+128]) for x in range(0,len(p),64)))
        marks.append(ss)
    return marks

def groups_plain(order, group_size, bodies):
    page=[]; used=0
    for i in order:
        if used+len(bodies[i])>group_size:
            yield page
            page=[];used=0
        page.append(i);used+=len(bodies[i])
    if page: yield page

def groups_features(bodies, marks, page_size):
    entries=defaultdict(list)
    for i,ss in enumerate(marks):
        for h in ss:
            if len(entries[h]) <= 64:
                entries[h].append(i)
    used=array("b",[0])*len(bodies)
    rest=deque(range(len(bodies)))
    while rest:
        seed=rest.popleft()
        if used[seed]: continue
        got=[seed]; used[seed]=1; spare=page_size-len(bodies[seed])
        opts=defaultdict(int)
        for h in marks[seed]:
            ls=entries[h]
            if len(ls)<=64:
                for j in ls:
                    if not used[j]:
                        opts[j]+=1
        for j, _ in sorted(opts.items(),key=lambda kv:(-kv[1],kv[0])):
            if len(bodies[j])<=spare:
                used[j]=1;got.append(j);spare-=len(bodies[j])
            if spare<128: break
        while rest and spare>=128:
            j=rest[0]
            if used[j]:
                rest.popleft();continue
            if len(bodies[j])>spare:break
            rest.popleft()
            used[j]=1;got.append(j);spare-=len(bodies[j])
        yield got

def measure(pages, bodies, ranges, full, mapping):
    charge=0;stored=[];readwidth=[]
    location=[-1]*len(bodies)
    for page in pages:
        raw=b"".join(bodies[j] for j in page)
        c=zlib.compress(raw,3)
        packed=c if len(c)<len(raw) else raw
        decoded=zlib.decompress(c) if packed is c else packed
        at=0
        for j in page:
            end=at+len(bodies[j])
            assert decoded[at:end]==bodies[j] and location[j]==-1
            at=end
            location[j]=len(stored)
        assert at==len(decoded)
        stored.append(len(packed))
        readwidth.append(len(decoded))
        charge+=len(packed)+8
    assert all(x>=0 for x in location)
    range_remote=[];range_decode=[];whole_remote=[]
    for a,b in ranges:
        ids={location[a],location[b]}
        range_remote.append(sum(stored[x] for x in ids))
        range_decode.append(sum(readwidth[x] for x in ids))
    for parts in full:
        ids={location[j] for j in parts}
        whole_remote.append(sum(stored[x] for x in ids))
    def q(vals, p):
        return sorted(vals)[(len(vals)-1)*p//100]
    return (len(stored),charge+mapping, q(range_remote,50),q(range_remote,95),
            q(range_decode,50),q(range_decode,95),sum(whole_remote))

def run(path):
    bodies,names,slices,offsets=load_tar(path)
    marks=flags(bodies)
    rng=random.Random(514)
    eligible=[a for a in slices if sum(len(bodies[j]) for j in a)>=4096]
    req=[]; full=[]
    for _ in range(2048):
        parts=rng.choice(eligible)
        size=(len(parts)-1)*FRAGMENT+len(bodies[parts[-1]])
        i=rng.randrange(size-4096+1)
        req.append((parts[i//FRAGMENT],parts[(i+4095)//FRAGMENT]))
        full.append(parts)
    suffix=lambda j: Path(names[offsets[j]]).suffix
    extent=lambda j: (suffix(j),names[offsets[j]],j)
    seq=range(len(bodies)); ext=sorted(seq,key=extent)
    logical=sum(map(len,bodies))
    print("fixture",path.name,"sha256",hashlib.file_digest(path.open("rb"),"sha256").hexdigest(),
          "members",len(names),"fragments",len(bodies),"logical",logical,flush=True)
    print("size policy pages charged_bytes 4k_fetch_p50 4k_fetch_p95 4k_decode_p50 4k_decode_p95 whole_fetch_bytes",flush=True)
    for width in (65536,262144):
        within=(page for parts in slices for page in groups_plain(parts,width,bodies))
        for policy,pages in (("per-file",within),("archive-order",groups_plain(seq,width,bodies)),
                             ("extension",groups_plain(ext,width,bodies)),
                             ("fingerprint",groups_features(bodies,marks,width))):
            # Grouped layouts need a fragment-to-group position map beyond
            # the implicit file order. Charge 8 bytes/fragment (model).
            print(width,policy,*measure(pages,bodies,req,full,0 if policy=="per-file" else 8*len(bodies)),flush=True)

if __name__=="__main__":
    p=argparse.ArgumentParser()
    p.add_argument("archives",type=Path,nargs="+")
    for path in p.parse_args().archives:
        run(path)
