"""Check the dual/thin frame-count condition exhaustively over residues."""
W=65536
same=extra=0
for r in range(W):
    x=2*W+r
    a=(x+W-1)//W+2
    b=(x+49152+W-1)//W+1
    assert a-b in (0,1) and (a==b)==(r==0 or r>16384)
    same+=a==b
    extra+=a>b
print(f"residue_count={W} same_count={same} adds_one={extra} no_data_frequency_inference=true")
