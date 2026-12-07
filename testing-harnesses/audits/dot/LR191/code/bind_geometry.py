"""Audit exact fixed-width index dependencies; use generated native index rows only."""
import argparse, collections, pathlib,re,struct
from index_model import native,ROW,RH,enc
TOK=re.compile(r"\b(?:packIndexEntrySize|packRecordBytes|packFormatVersion)\b")
FUNC=re.compile(r"^func\s+(?:\([^)]*\)\s+)?([A-Za-z0-9_]*)")

def inventory(engine):
    context="before-first-function"
    print("line\tfunction\tsymbols\tstatement")
    for i,line in enumerate(engine.read_text().splitlines(),1):
        m=FUNC.match(line)
        if m:context=m[1]
        syms=TOK.findall(line)
        if syms:
            print(i,context,",".join(syms),line.strip(),sep="\t")

def measure(name,path):
    rows,plen=native(path)
    n=len(rows)//ROW.size
    entries=[(off,stored,codec) for _,off,stored,_,codec in ROW.iter_unpack(rows)]
    physical_end=plen-64-len(rows)
    payload=sum(s for _,s,_ in entries)
    assert plen==80+44*n+payload+len(rows)
    assert all(off+s<=physical_end for off,s,_ in entries)
    for width in (64,256,1024):
        chunks=[rows[k:k+width*ROW.size] for k in range(0,len(rows),width*ROW.size)]
        for mode in ("elide","sidez"):
            pages=[enc(a,mode) for a in chunks]
            rank=0
            if mode=="elide":
                # LR190 exact stride-16 metadata cost.
                rank=sum(2+10*((len(a)//ROW.size+15)//16) for a in chunks)
            index=len(pages)*8+8+sum(map(len,pages))+rank
            projected=physical_end+index+64
            old_guessed_end=projected-64-len(rows)
            savings=len(rows)-index
            # The old v1 row boundary and direct ordinal position are wrong
            # on an honestly smaller encoded index, even though payloads did not move.
            tail=sum(off+s>old_guessed_end for off,s,_ in entries)
            guessed_all_live_dead=projected-80-96*n-payload
            assert guessed_all_live_dead==-savings
            raw_live_estimate=(80+96*n+payload)/projected
            print(name,n,width,mode,len(rows),index,plen,projected,physical_end,old_guessed_end,tail,guessed_all_live_dead,round(raw_live_estimate,6),round(100*(20*n)/plen,5),round(100*savings/plen,5),sep="\t")
def main():
    p=argparse.ArgumentParser()
    p.add_argument("--engine",type=pathlib.Path)
    p.add_argument("--packs",type=pathlib.Path,nargs="*")
    a=p.parse_args()
    if a.engine:inventory(a.engine)
    if a.packs:
        print("fixture\trows\twidth\tmode\told_index\tnew_index\told_file\tnew_file\ttrue_payload_end\tv1_inferred_payload_end\twrongly_refused_rows\tv1_all_live_dead_bytes\tv1_all_live_utilization\tcodec_class_upper_pct\tactual_projection_pct")
        for i,f in enumerate(a.packs):measure(i,f)
if __name__=="__main__":main()
