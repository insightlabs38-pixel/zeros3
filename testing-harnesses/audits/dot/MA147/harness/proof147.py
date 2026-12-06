#!/usr/bin/env python3
"""Use streaming digest only for guarded discard-only upper-tail DEFLATE proofs."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
lab=Path(sys.argv[2]).read_text()
a=lab.index("func blockedProof147(");b=lab.index("func fixtures147(",a)
r=lab[a:b].replace("func blockedProof147(","func proveBlockedPayload147(",1).replace(", rawAlias bool","",1)
r=r.replace("if rawAlias && b.lens[i]&packBlockRaw != 0","if b.lens[i]&packBlockRaw != 0",1)
a=s.index("// decodeBlockedPayload decodes")
s=s[:a]+r+s[a:]
a=s.index("// decodePackPayload turns")
s=s[:a]+'''// proveLargeBlocked147 is a discard-only fast path. A record that cannot
// be proven here returns to the ordinary resolver for diagnostic and retry
// precedence. In particular this never alters data-returning reads.
func (st *packState) proveLargeBlocked147(sum [32]byte,loc packLoc,h *packHandles) bool {
    if h==nil || loc.codec!=packCodecBlocked || loc.logical<=packProofScratchLimit {
        return false // preserve the existing decode and LZRC helper lanes
    }
    if loc.pack<0 || int(loc.pack)>=len(st.packs){return false}
    f,e:=h.open(st,loc.pack)
    if e!=nil{return false}
    if h.proof==nil{h.proof=&packProofScratch{}}
    p:=packProofBuffer(&h.proof.stored,packRecordHeaderSize+int(loc.stored),packRecordHeaderSize)
    if _,e:=f.ReadAt(p,int64(loc.off)-packRecordHeaderSize);e!=nil{h.close();return false}
    var hdr [packRecordHeaderSize]byte
    putPackRecordHeader(hdr[:],packEntry{sha:sum,stored:loc.stored,logical:loc.logical,codec:loc.codec})
    if [packRecordHeaderSize]byte(p[:packRecordHeaderSize])!=hdr{return false}
    return proveBlockedPayload147(p[packRecordHeaderSize:],loc.logical,sum,&h.proof.decoded,st.dictFor(loc.pack))==nil
}

'''+s[a:]
a=s.index("func (s *Store) casReadInternal(");b=s.index("// casReadSpan",a)
x=s[a:b];needle="data, err := st.readPackedRecord(sum, loc, h, s.packTrace, false, proof)"
assert x.count(needle)==1
x=x.replace(needle,'''if discard && loc.codec==packCodecBlocked && loc.logical>packProofScratchLimit &&
             (s.packTrace==nil||s.packTrace.OnRecord==nil) && st.proveLargeBlocked147(sum,loc,h) {
                return nil,nil
            }
            '''+needle)
s=s[:a]+x+s[b:]
a=s.index("func (s *Store) copyAtTierH(");b=s.index("// looseProof142",a)
x=s[a:b];needle="var work *packProofScratch"
assert x.count(needle)==1
x=x.replace(needle,'''if loc.codec==packCodecBlocked && loc.logical>packProofScratchLimit && st.proveLargeBlocked147(sum,loc,h){return nil}
        '''+needle)
s=s[:a]+x+s[b:]
Path(sys.argv[3]).write_text(s)
