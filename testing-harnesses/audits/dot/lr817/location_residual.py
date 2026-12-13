import collections as c
import hashlib
import json
import random
import sys
from pathlib import Path

# MA2784 fixture geometry. The same archive byte slices identify 1,024
# pieces. Full ranges include every touched piece, even partial endpoints.
def signed(rounds=96):
    out=[]
    for i in range(rounds):
        start=0; end=8192
        if i%3:
            start=(i*331+19)%(8192-1450)
            end=start+991+(i%3)*97
        base=((i%8+1)*16001)%(131072-128)
        out.append(range(base+start//64,base+(end+63)//64))
    return out

def wide(groups,mode,seed):
    r=random.Random(seed)
    for n in range(1536):
        if mode=="uniform": group=r.randrange(groups)
        elif mode=="scan": group=n%groups
        else: group=int((r.random()**4)*groups)
        offset=(n*173)%57
        yield range(group*64+offset, group*64+offset+8)

def digests(path):
    if not path:return {}
    src=Path(path); data=bytearray()
    for i,rel in enumerate(("7","8","9")):
        raw=(src/f"libarchive-3.8.{rel}.tar.gz").read_bytes()
        at=(i+1)*4096; size=(131072//3+(i<131072%3))*64
        assert len(raw)>=at+size
        data.extend(raw[at:at+size])
    assert len(data)==131072*64
    keys={k for req in signed() for k in req}
    return {k:hashlib.sha256(data[k*64:k*64+64]).digest() for k in keys}

def measure(trace, hashes, body, budget, locbudget, gen_every):
    shard=[c.OrderedDict() for _ in range(16)]
    door=[{} for _ in range(16)]
    sizes=[0]*16; ndoor=64
    while ndoor<4*(budget//16//65536) and ndoor<4096:ndoor*=2
    stats=c.Counter(); loc={}
    # 64 B metadata slot is an assumed accounting envelope. Full digest
    # comparison models successful entries only; no false hit is counted.
    locslots=locbudget//64
    for i,req in enumerate(trace):
        if gen_every and i%gen_every==0: loc.clear()
        for k in req:
            h=hashes[k]
            stripe=h[0]&15
            key=h
            sh=shard[stripe]
            stats["demand"]+=1
            if key in sh:
                stats["data_hit"]+=1
                sh.move_to_end(key)
                continue
            stats["data_miss"]+=1
            if locslots:
                slot=int.from_bytes(h[16:24],"little")%locslots
                if loc.get(slot)==key:stats["location_hit"]+=1
                loc[slot]=key
            if budget and body+128<=budget//16:
                fp=int.from_bytes(h[8:16],"little")|1
                dslot=(fp>>5)%ndoor
                if door[stripe].get(dslot)==fp:
                    while sizes[stripe]+body+128>budget//16:
                        sh.popitem(last=False);sizes[stripe]-=body+128
                    sh[key]=None;sizes[stripe]+=body+128
                door[stripe][dslot]=fp
    assert stats["data_hit"]+stats["data_miss"]==stats["demand"]
    assert stats["location_hit"]<=stats["data_miss"]
    return dict(stats,data_charge=sum(sizes),location_slots_filled=len(loc))

def main():
    rows=[]; real=digests(sys.argv[1] if len(sys.argv)>1 else None)
    ranges={"signed-exact":signed()*6,"wide-zipf":list(wide(256,"zipf",2784)),
            "wide-uniform":list(wide(256,"uniform",2784)),
            "wide-scan":list(wide(1024,"scan",2784))}
    for n,trace in ranges.items():
        ks={k for req in trace for k in req}
        hashes=real if n=="signed-exact" and real else {k:hashlib.sha256(k.to_bytes(8,"little")).digest() for k in ks}
        for capacity in (0,2<<20,32<<20,128<<20):
            for locbudget in (64<<10,256<<10):
                for generation in (0,16,96):
                    row=measure(trace,hashes,64 if n=="signed-exact" else 65536,capacity,locbudget,generation)
                    rows.append(dict(trace=n,body_cache=capacity,location_budget=locbudget,generation_interval=generation,distinct_keys=len(ks),**row))
    print(json.dumps(dict(archive_digests=bool(real),cases=rows),indent=2))

if __name__=="__main__":main()
