from pathlib import Path
from struct import Struct
import sys
rec=Struct('<QBBI')
def uv(x): return max(1,(x.bit_length()+6)//7)
print('fixture\trecords\tblock\tbaseline\ttagged\tblock_only\tblock_or_tag\ttag_blocks')
for f in sorted(Path(sys.argv[1]).glob('*.tape')):
    raw=f.read_bytes(); d=bytearray(); st=bytearray(); cl=bytearray(); ln=bytearray(); tag=bytearray()
    prev=i=body=0
    while i<len(raw):
        pos,s,c,n=rec.unpack_from(raw,i)
        i+=14+n;step=pos-prev;assert step>=0
        d.append(step.bit_length());st.append(s.bit_length());cl.append(c.bit_length());ln.append(n.bit_length())
        tag.append(uv(step)+(1 if s<8 and c==0 and n<16 else 3+uv(n)))
        body+=n;prev=pos
    assert i==len(raw)
    for block in (16,32,64,128,256):
        n=len(d);full=hybrid=tag_blocks=0
        for a in range(0,n,block):
            z=min(n,a+block);span=z-a
            # Mode byte, count, original absolute previous position, four bit widths.
            packed=15+sum((span*max(col[a:z])+7)//8 for col in (d,st,cl,ln))
            # Explicit mode byte and count. This layout keeps preceding delta state.
            regular=3+sum(tag[a:z])
            full+=packed;hybrid+=min(packed,regular);tag_blocks+=regular<packed
        print(f.name[:-5],len(d),block,len(raw),sum(tag)+body,full+body,hybrid+body,tag_blocks,sep='\t')
