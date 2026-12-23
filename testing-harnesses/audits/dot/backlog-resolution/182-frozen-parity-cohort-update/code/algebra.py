"""Verify frozen-group parity updates on local authentic corpus bytes only."""
import collections, functools, pathlib, re, sys
from frozen_cohort import group,collen,changed_slices,M
def mul(a,b):
    x=0
    while b:
        if b&1:x^=a
        a=(a<<1)^ (0x11d if a&128 else 0)
        b>>=1
    return x
@functools.lru_cache(None)
def table(a):return bytes(mul(a,b) for b in range(256))
def coefficient(k,p,j):
    c=1
    for _ in range(p*(k-1-j)):c=mul(c,2)
    return c
def xor(a,b):
    assert len(a)==len(b)
    return (int.from_bytes(a,"little")^int.from_bytes(b,"little")).to_bytes(len(a),"little")
def weighted(data,c):return data.translate(table(c)) if c!=1 else data
def columns(data,k):
    col=collen(len(data),k)
    return [bytes(data[j*col:(j+1)*col]).ljust(col,b"\0") for j in range(k)]
def encode(data,k):
    cols=columns(data,k);size=len(cols[0]);parity=[bytes(size) for _ in range(M)]
    for j,c in enumerate(cols):
        for p in range(M):parity[p]=xor(parity[p],weighted(c,coefficient(k,p,j)))
    return parity
def update(data,parity,k,members,removed):
    col=collen(len(data),k)
    off=0
    for name,n in members:
        if name in removed:
            pos=off;end=off+n
            while pos<end:
                j,local=divmod(pos,col);take=min(end-pos,col-local)
                old=bytes(data[pos:pos+take])
                for p in range(M):
                    parity[p][local:local+take]=xor(parity[p][local:local+take],weighted(old,coefficient(k,p,j)))
                data[pos:pos+take]=bytes(take);pos+=take
        off+=n
def recover(data,k,parity):
    cols=columns(data,k)
    missing=[0] if k==1 else [0,k-1]
    sum0=bytes(parity[0]);sum1=bytes(parity[1])
    for j,c in enumerate(cols):
        if j in missing:continue
        sum0=xor(sum0,c);sum1=xor(sum1,weighted(c,coefficient(k,1,j)))
    if len(missing)==1:
        assert sum0==cols[0];return
    a,b=missing;ca,cb=coefficient(k,1,a),coefficient(k,1,b)
    inv=next(x for x in range(1,256) if mul(ca^cb,x)==1)
    gota=weighted(xor(sum1,weighted(sum0,cb)),inv)
    gotb=xor(sum0,gota)
    assert gota==cols[a] and gotb==cols[b]
def main(tracepath,root):
    traces=collections.defaultdict(dict)
    rex=re.compile(r"corpus=(\S+) pattern=(\S+) epoch=(\d+) pack_count=\d+ pack_bytes=\d+ members=\[(.*?)\]")
    for line in pathlib.Path(tracepath).read_text().splitlines():
        m=rex.search(line)
        if m:traces[(m[1],m[2])][int(m[3])]={item.split(":")[2]:int(item.split(":")[1]) for item in m[4].split()}
    for (corp,pat),epochs in traces.items():
        path=pathlib.Path(root)/("ingest84/corpus/real-cldr-crd-concat" if corp!="zeros3" else "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3")
        raw=path.read_bytes()
        prev={};groups=[];off=0;proofs=0;updates=0
        for epoch,active in sorted(epochs.items()):
            new=[(name,n) for name,n in active.items() if name not in prev]
            for members,k,total in group(new) if new else []:
                if off+total>len(raw):off=0
                data=bytearray(raw[off:off+total]);off+=total
                parity=[bytearray(x) for x in encode(data,k)]
                groups.append((members,k,data,parity,set(n for n,_ in members)))
                recover(data,k,parity);proofs+=1
            keep=[]
            for members,k,data,parity,live in groups:
                remain=live&active.keys()
                if not remain:continue
                deleted=live-remain
                if deleted:
                    update(data,parity,k,members,deleted)
                    assert [bytes(x) for x in parity]==encode(data,k)
                    recover(data,k,parity);proofs+=1;updates+=1
                keep.append((members,k,data,parity,remain))
            groups=keep;prev=active
        print(corp,pat,"verified full vs incremental parity and local recovery",proofs,"updates",updates)
if __name__=="__main__":main(sys.argv[1],sys.argv[2])
