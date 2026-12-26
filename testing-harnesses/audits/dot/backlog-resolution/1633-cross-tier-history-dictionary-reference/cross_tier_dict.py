"""Cross-generation dictionary reference on exact DF owners, not native LZRC.
Treat latest source as existing hot body; remote durability requires a verified
remote representation of all selected dictionary windows. Compare costs with
and without an independently retained near/remote base, never assume it is free.
"""
import argparse, collections, hashlib, random, struct, time, zlib
from pathlib import Path
B=32768
def sha(b): return hashlib.sha256(b).digest()
def anchor_index(base):
    idx=collections.defaultdict(list);at=0
    for line in base.splitlines(keepends=True):
        if len(line)>=24:
            x=line[:24]
            if len(idx[x])<16:idx[x].append(at)
        at+=len(line)
    return idx
def offsets(b,idx,base):
    votes=collections.Counter();at=0
    for line in b.splitlines(keepends=True):
        if len(line)>=24:
            for pos in idx.get(line[:24],()):
                votes[max(0,min(len(base)-B,pos-at))]+=1
        at+=len(line)
    return [x for x,n in votes.most_common(4)]
def enc(x,d):
    o=zlib.compressobj(6,zlib.DEFLATED,zlib.MAX_WBITS,zdict=d)
    return o.compress(x)+o.flush()
def dec(p,d):
    o=zlib.decompressobj(zdict=d);out=o.decompress(p)+o.flush()
    assert o.eof and not o.unused_data
    return out
def study(name,body,base,idx):
    rows=[];out=[];cost=ind=base_refs=0;unique={};start=time.perf_counter_ns()
    for start_at in range(0,len(body),B):
        b=body[start_at:start_at+B];ordinary=zlib.compress(b,6)
        ind+=len(ordinary);best=ordinary;ref=None
        # Digest + offset + length + representation tag; record length common to both.
        for at in offsets(b,idx,base):
            d=base[at:at+B];p=enc(b,d)
            if len(p)+45<len(best)+(45 if ref else 0):best=p;ref=(at,sha(d),len(d))
        if ref:
            at,dig,n=ref;d=base[at:at+n];assert sha(d)==dig
            got=dec(best,d);unique[dig]=d;base_refs+=n;cost+=len(best)+45
        else:got=zlib.decompress(best);cost+=len(best)+1
        assert got==b;out.append(got);rows.append((len(b),len(ordinary),len(best),ref))
    assert b"".join(out)==body and sha(b"".join(out))==sha(body)
    # Charge independently decodable selected base windows, dedup exact digests.
    # Whole compressed base is alternative for an already retained content object;
    # random base reads would require a seek index, not this whole-body zlib stream.
    separate=sum(len(zlib.compress(x,6))+36 for x in unique.values())
    print("dict1633",name,"sha",sha(body).hex(),"logical",len(body),"blocks",len(rows),"selected",sum(r[3] is not None for r in rows),"independent",ind+len(rows),"base_delta",cost,"dictionary_logical",base_refs,"unique_windows",len(unique),"separate_compressed_windows",separate,"wall_ns",time.perf_counter_ns()-start)
    rng=random.Random(203)
    picks=[rng.randrange(len(rows))for _ in range(128)]
    already=set();cold=warm=payload=0
    for i in picks:
        n,old,p,ref=rows[i];payload+=p
        if ref:
            at,dig,w=ref;cold+=w
            if dig not in already:warm+=w;already.add(dig)
    print("dict1633",name,"range128_payload",payload,"cold_dictionary_logical",cold,"cache_dictionary_logical",warm,"unique",len(already))
    return ind+len(rows),cost,unique,rows
def main():
    p=argparse.ArgumentParser();p.add_argument("base");p.add_argument("hist",nargs="+");a=p.parse_args()
    base=Path(a.base).read_bytes();idx=anchor_index(base);all_windows={};before=after=0;arms=[]
    for h in a.hist:
        v,w,u,rows=study(h,Path(h).read_bytes(),base,idx);before+=v;after+=w;all_windows.update(u);arms.append((h,rows))
    base_full=len(zlib.compress(base,6))
    base_selected=sum(len(zlib.compress(x,6))+36 for x in all_windows.values())
    print("dict1633 aggregate","base_sha",sha(base).hex(),"independent_old",before,"dependent_old",after,"retained_base_copy_full",base_full,"selected_window_copy",base_selected,"ratio_existing_durable_base",after/before,"ratio_new_full_base",(after+base_full)/before,"ratio_new_selected_windows",(after+base_selected)/before)
    # Independent restartable base cells: exact selected ranges, no full-base
    # decode needed. Charge compressed cells + explicit digest/index geometry.
    for cell in (16384,32768,65536):
        grid=[zlib.compress(base[i:i+cell],6) for i in range(0,len(base),cell)]
        used=set()
        for name,rows in arms:
            for _,_,_,ref in rows:
                if ref is None:continue
                at,dig,n=ref;lo,hi=at//cell,(at+n-1)//cell
                got=b"".join(zlib.decompress(grid[i])for i in range(lo,hi+1))[at-lo*cell:at-lo*cell+n]
                assert len(got)==n and sha(got)==dig
                used.update(range(lo,hi+1))
            rng=random.Random(203);cold=warm=0;cached=set()
            for _ in range(128):
                ref=rows[rng.randrange(len(rows))][3]
                if not ref:continue
                at,dig,n=ref
                for i in range(at//cell,(at+n-1)//cell+1):
                    cold+=len(grid[i])+44
                    if i not in cached:warm+=len(grid[i])+44;cached.add(i)
            print("dict1633 restart",cell,name,"128_base_cold_bytes",cold,"128_base_cached_bytes",warm,"distinct_cells",len(cached))
        grid_price=sum(len(grid[i])+44 for i in used)
        print("dict1633 grid",cell,"used",len(used),"total",len(grid),"durable_grid_bytes",grid_price,"ratio_new_grid",(after+grid_price)/before)
if __name__=="__main__":main()
