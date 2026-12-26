"""Local byte/block model for future live-session atomic transaction.
No native modification or external operations.
"""
import random
BS=4096
SIZE=BS*64
def apply(buf,op):
    off,data=op;buf[off:off+len(data)]=data
def block_layer(old,ops):
    view=bytearray(old)
    blocks=set()
    for off,data in ops:
        apply(view,(off,data))
        blocks.update(range(off//BS,(off+len(data)-1)//BS+1))
    return {i:bytes(view[i*BS:(i+1)*BS]) for i in blocks}
def install(base,layer):
    out=bytearray(base)
    for i,b in layer.items():out[i*BS:(i+1)*BS]=b
    return out
def run(old,txn,after):
    new=bytearray(old)
    for op in txn:apply(new,op)
    expected=bytearray(new)
    for op in after:apply(expected,op)
    naive=install(new,block_layer(old,after))
    rebased=bytearray(new)
    for op in after:apply(rebased,op)
    assert rebased==expected
    # Whole blocks on the transaction footprint are fenced until commit.
    txblocks=set(block_layer(old,txn))
    afterblocks=set(block_layer(old,after))
    fence=bool(txblocks&afterblocks)
    if not fence:assert naive==expected
    different=sum(sum(a!=b for a,b in zip(naive[i*BS:(i+1)*BS],expected[i*BS:(i+1)*BS])) for i in txblocks&afterblocks)
    return naive==expected,fence,different
def main():
    base=bytes((i*17+7)%251 for i in range(SIZE))
    cases=[
        ("disjoint bytes same block",[(0,b"X"*512)],[(1024,b"Y"*512)]),
        ("overlapping partial",[(0,b"X"*1024)],[(512,b"Y"*1024)]),
        ("separate blocks",[(0,b"X"*512)],[(BS,b"Y"*512)]),
        ("later full block",[(0,b"X"*512)],[(0,b"Y"*BS)]),
        ("partial zero/discard model",[(0,b"X"*512)],[(1024,bytes(512))]),
    ]
    for n,x,y in cases:print(n,run(base,x,y))
    rng=random.Random(1767)
    for aligned in [True,False]:
        n=1000;incorrect=fenced=unneeded=0;different=0
        for _ in range(n):
            def op():
                size=BS if aligned else rng.choice([64,512,1024,4096])
                off=rng.randrange(64)*BS if aligned else rng.randrange(SIZE-size+1)
                return off,rng.randbytes(size)
            x=[op() for _ in range(4)];y=[op() for _ in range(8)]
            eq,f,d=run(base,x,y)
            incorrect+=not eq;fenced+=f;unneeded+=f and eq;different+=d
        print(f"aligned={aligned} arms={n} naive_mismatch={incorrect} block_fence={fenced} correct_but_fenced={unneeded} different_bytes={different}")
if __name__=="__main__": main()
