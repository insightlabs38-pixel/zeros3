#!/usr/bin/env python3
"""Keep diagnostic and I/O retry precedence in the shared packed reader."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
lab=Path(sys.argv[2]).read_text()
a=lab.index("func blockedProof147(");b=lab.index("func fixtures147(",a)
r=lab[a:b].replace("func blockedProof147(","func proveBlockedPayload147(",1).replace(", rawAlias bool","",1)
r=r.replace("if rawAlias && b.lens[i]&packBlockRaw != 0","if b.lens[i]&packBlockRaw != 0",1)
a=s.index("// decodeBlockedPayload decodes")
s=s[:a]+r+s[a:]
a=s.index("func (st *packState) readPackedRecord(");b=s.index("// provePackedWindow uses",a)
x=s[a:b]
needle="var work []byte"
assert x.count(needle)==1
x=x.replace(needle,'''if proof!=nil && loc.codec==packCodecBlocked && loc.logical>packProofScratchLimit {
        err:=proveBlockedPayload147(buf[packRecordHeaderSize:],loc.logical,sum,&proof.decoded,st.dictFor(loc.pack))
        if err!=nil && f.refetch(buf,int64(loc.off)-packRecordHeaderSize,func()bool{
            err=proveBlockedPayload147(buf[packRecordHeaderSize:],loc.logical,sum,&proof.decoded,st.dictFor(loc.pack))
            return err==nil
        }) {err=nil}
        if err!=nil{return nil,fmt.Errorf("pack: %w",err)}
        return nil,nil
    }
    '''+needle,1)
s=s[:a]+x+s[b:]
a=s.index("func (s *Store) casReadInternal(");b=s.index("// casReadSpan",a)
x=s[a:b]
assert x.count("loc.logical <= packProofScratchLimit")==1
x=x.replace("loc.logical <= packProofScratchLimit","(loc.logical <= packProofScratchLimit || loc.codec==packCodecBlocked)")
x=x.replace("if proof != nil && proof.window != nil && h.f != nil","if proof != nil && loc.logical<=packProofScratchLimit && proof.window != nil && h.f != nil")
s=s[:a]+x+s[b:]
a=s.index("func (s *Store) copyAtTierH(");b=s.index("// looseProof142",a)
x=s[a:b]
assert x.count("loc.logical <= packProofScratchLimit")==1
x=x.replace("loc.logical <= packProofScratchLimit","(loc.logical <= packProofScratchLimit || loc.codec==packCodecBlocked)")
s=s[:a]+x+s[b:]
Path(sys.argv[3]).write_text(s)
