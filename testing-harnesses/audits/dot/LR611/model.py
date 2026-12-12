"""LR611: parity cost by immutable co-expiry cohort; no durability claim."""
from dataclasses import dataclass
from random import Random
from itertools import groupby

MIB=1<<20
PAGE=4096
def ceil(n,d): return (n+d-1)//d
def charge(n): return PAGE*ceil(n,PAGE)
def sidecar(size, block=MIB):
    n,tail=divmod(size,8*block)
    return 80 + n*(block+8*32)+32*ceil(tail,block)+min(tail,block)

@dataclass(frozen=True)
class Pack:
    size:int
    expiry:int
    id:int

def packs(sizes, stagger):
    expires=[i%16 for i in range(len(sizes))]
    Random(611).shuffle(expires)
    return [Pack(sz,expires[i] if stagger else i//16,i) for i,sz in enumerate(sizes)]

def aggregate(groups):
    # 80 bytes for header and seals (stock envelope), 32 B member digest,
    # 48 B/member index allowance for immutable ID, length, offset.
    return sum(charge(80+80*len(g)+max(p.size for p in g)) for g in groups)

def groups_by(packs, layout):
    if layout=='arrival':
        rows=sorted(packs,key=lambda p:p.id)
        return [rows[i:i+8] for i in range(0,len(rows),8)]
    key=lambda p:(p.expiry, (p.size-1).bit_length())
    result=[]
    for _,rows in groupby(sorted(packs,key=key),key=key):
        rows=list(rows)
        result.extend(rows[i:i+8] for i in range(0,len(rows),8))
    return result

def row(label, all_packs, layout):
    gs=groups_by(all_packs,layout)
    orig=sum(charge(sidecar(p.size)) for p in all_packs)
    # Meter whole-member reconstruction, not region/disk request counts.
    helper=[max(x.size for x in g)+sum(x.size for x in g if x!=p) for g in gs for p in g]
    full_sizes=sum(p.size for p in all_packs)
    penalty=[]
    total_ratios=[]
    for expiry in range(-1,15):
        # Expired bytes still needed as healthy helpers for a live peer.
        penalty.append(sum(p.size for g in gs if any(p.expiry>expiry for p in g)
                           for p in g if p.expiry<=expiry))
        live=[p for p in all_packs if p.expiry>expiry]
        stock_live=sum(charge(p.size)+charge(sidecar(p.size)) for p in live)
        active=[g for g in gs if any(p.expiry>expiry for p in g)]
        grouped_live=sum(charge(p.size) for g in active for p in g)+aggregate(active)
        total_ratios.append(grouped_live/stock_live)
    # Pair count only describes coupling geometry; no probability assumption.
    pairs=sum(len(g)*(len(g)-1)//2 for g in gs)
    print(label,layout, f"stock={orig} grouped={aggregate(gs)}",
          f"ratio={aggregate(gs)/orig:.3f}",
          f"helper_vs_pack={sum(helper)/full_sizes:.2f}",
          f"max_pinned={max(penalty)/full_sizes:.3f}", f"max_total_vs_stock={max(total_ratios):.3f}", f"coupled_pairs={pairs}")

if __name__=='__main__':
    scenarios=[('narrow-cohort',[65536+4096*(i%4) for i in range(256)],False),
               ('narrow-staggered',[65536+4096*(i%4) for i in range(256)],True),
               ('wide-staggered',[16384*(1+i%64) for i in range(256)],True),
               ('bimodal-staggered',[65536 if i%4 else 983040 for i in range(256)],True)]
    for name,sizes,stagger in scenarios:
        for layout in ['arrival','expiry-size']:
            row(name,packs(sizes,stagger),layout)
        base=sum(charge(sidecar(n)) for n in sizes)
        print(name, "isolated", *(f"{b//1024}KiB={sum(charge(sidecar(n,b)) for n in sizes)/base:.3f}" for b in (16<<10,32<<10,64<<10,128<<10)))


    for block in (16<<10,32<<10,64<<10,128<<10,MIB):
        # Only placements wholly inside one member, a sufficient condition.
        # Does not count placements crossing a boundary between two stripes.
        print("one-member-alignment", block,
              *(f"{size//1024}KiB={max(0,block-size+1)/block:.3f}"
                for size in (4<<10,16<<10,64<<10,256<<10)))
