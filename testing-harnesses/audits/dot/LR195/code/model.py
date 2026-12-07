"""Native stub physical geometry and deterministic cache-aware prefetch counterfactual."""
import json, random, sys
from hashlib import sha256
from pathlib import Path
from struct import unpack_from

PAGE = 16384

def crc32c(buf):
    crc=0xffffffff
    for c in buf:
        crc ^= c
        for _ in range(8):
            crc=(crc>>1) ^ (0x82f63b78 if crc&1 else 0)
    return crc ^ 0xffffffff

def native(path):
    meta=json.loads(path.read_bytes())
    with path.with_suffix(".pack").open("rb") as f:
        assert f.read(4)==b"ZSRB"
        f.seek(16); ri=f.read(meta["read_index_bytes"])
        assert ri[:4]==b"ZSRI" and sha256(ri).hexdigest()==meta["read_index_sha256"]
        f.seek(-64,2); footer=f.read(64)
        assert footer[:4]==b"ZSPF" and unpack_from("<I",footer,60)[0]==crc32c(footer[:60])
        n,ix=unpack_from("<QQ",footer,8)
        assert ix==meta["index_offset"] and ix+52*n+64==meta["size"]
        f.seek(ix); rows=f.read(n*52)
        assert unpack_from("<I",footer,56)[0]==crc32c(rows)
    entries={}
    next_off=16+44
    for i in range(n):
        off,stored,logical,codec=unpack_from("<QIIB",rows,52*i+32)
        assert off==next_off and off+stored<=ix
        next_off=off+stored+44
        entries[off]=(stored,logical,codec)
    assert next_off-44==ix
    count,=unpack_from("<I",ri,8)
    a=16+16*count
    spans,allrows=[],[]
    for off,(stored,*_) in entries.items():
        allrows.append((off-44,off+stored))
    for i in range(count):
        off,kind,nbytes=unpack_from("<QB3xI",ri,16+16*i)
        if kind == 1:
            bs,_,count=unpack_from("<BBH",ri,a)
            stored,logical,codec=entries[off]
            assert codec in (2,6) and count == (logical+(1<<bs)-1)>>bs
            off_body=off+nbytes
            records=[]
            for j in range(count):
                end=off_body+(unpack_from("<I",ri,a+36+j*36)[0]&0x7fffffff)
                assert end>off_body
                records.append((off_body,end))
                off_body=end
            assert off_body==off+stored
            spans.append(records)
        a+=nbytes
    assert a==len(ri)
    return allrows,spans,(meta["size"]+PAGE-1)//PAGE

def merge(spans,gap):
    m=[]
    for lo,hi in sorted(spans):
        if m and lo<=m[-1][1]+gap:
            m[-1]=(m[-1][0],max(hi,m[-1][1]))
        else: m.append((lo,hi))
    return m

def pp(lo,hi):
    return set(range(lo//PAGE,(hi-1)//PAGE+1))

def calls(pages,piece):
    total=0; prev=-2; run=0
    for p in sorted(pages):
        if p!=prev+1 or run==piece: total+=1; run=0
        prev=p;run+=1
    return total

def screen(requests,mem,disk,budget,gap,piece,method):
    inputs=merge(requests,0)
    original=merge(inputs,gap)
    if method in ("fixed","fallback","prefix","prefix-piece","dense-piece"):
        groups=original
    if method in ("page-mem","page-oracle"):
        hot=mem | disk if method=="page-oracle" else mem
        groups=[]
        for lo,hi in inputs:
            if groups and lo<=groups[-1][1]+gap:
                a,b=groups[-1]
                left=pp(a,b)-hot
                right=pp(lo,hi)-hot-left
                jo=pp(a,max(hi,b))-hot
                if calls(jo,piece)<calls(left,piece)+calls(right,piece):
                    groups[-1]=(a,max(hi,b))
                    continue
            groups.append((lo,hi))
    mem=set(mem)
    get=prefetched=total=0
    def launch(lo,hi):
        nonlocal get,prefetched,total,budget
        owned=pp(lo,hi)-mem
        if len(owned)>budget: return False
        if not owned: return True
        budget-=len(owned); mem.update(owned)
        network=owned-disk
        get+=calls(network,piece); total+=len(network)
        prefetched+=len(network)
        return True
    for lo,hi in groups:
        if launch(lo,hi):
            continue
        if method=="fallback":
            for a,b in sorted(requests):
                if lo<=a and b<=hi: launch(a,b)
        if method in ("prefix","prefix-piece","dense-piece"):
            # Use at most the original budget, never prefetch past the first
            # unreserved page. Piece mode leaves slack rather than force an
            # extra partial GET. This model does not reorder original data.
            missing=sorted(pp(lo,hi)-mem)
            if method=="dense-piece":
                needed=set().union(*(pp(a,b) for a,b in inputs if lo<=a and b<=hi))
                if needed!=pp(lo,hi) or (mem|disk)&needed:
                    continue
            use=budget if method=="prefix" else budget//piece*piece
            if use:
                end=(missing[use-1]+1)*PAGE
                launch(lo,min(hi,end))
    required=set().union(*(pp(*v) for v in inputs))
    missed=required-mem
    missbytes=len(missed-disk)
    # Demand can merge all uncovered runs here; conservative capacity model, not latency.
    return get+calls(missed-disk,piece),total+missbytes,missbytes,prefetched

def main():
    full,spans,pages=native(Path(sys.argv[1]))
    print("native records",len(full),"restartable",len(spans),"pages",pages)
    print("workload warmth pref_budget gap_pages piece method requests bytes demand_bytes produced_queries")
    for mode in ["whole-nearby","mixed-cluster","sparse-block"]:
        rng=random.Random(19435)
        ops=[]
        for _ in range(200):
            if mode=="whole-nearby":
                a=rng.randrange(len(full)-20); ops.append(full[a:a+20])
            elif mode=="mixed-cluster":
                a=rng.randrange(len(spans)-20); ops.append([v[rng.randrange(len(v))] for v in spans[a:a+20:3]])
            else:
                ops.append([v[rng.randrange(len(v))] for v in rng.sample(spans,12)])
        for w in ["cold","striped","uniform-warm"]:
            mem=set(range(0,pages,7)) if w=="striped" else set(rng.sample(range(pages),pages//3)) if w=="uniform-warm" else set()
            disk=set(range(3,pages,9))-mem if w=="striped" else set()
            for budget,gap,piece in [(64,16,16),(128,4,16),(512,16,128),(128,48,32)]:
                for method in ["fixed","fallback","prefix","prefix-piece","dense-piece","page-mem"]:
                    out=list(zip(*(screen(q,mem,disk,budget,gap*PAGE,piece,method) for q in ops)))
                    sums=[sum(x) for x in out[:3]]
                    print(mode,w,budget,gap,piece,method,sums[0],sums[1]*PAGE,sums[2]*PAGE,len(ops))

if __name__=="__main__":
    main()
