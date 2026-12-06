#!/usr/bin/env python3
"""Opt-in at the destructive maintenance proof boundary only. No read alias escapes."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
form=sys.argv[3]
assert form in ("input","dual")
x="type packHandles struct {"
s=s.replace(x,'''type packProofScratch struct {
    stored []byte
    decoded []byte
}

const packProofScratchLimit = 256 << 10

func packProofBuffer(b *[]byte, size int) []byte {
    if size > packProofScratchLimit {
        return make([]byte, size)
    }
    if cap(*b) < size {
        capacity := 4096
        for capacity < size {capacity <<= 1}
        *b = make([]byte, capacity)
    }
    return (*b)[:size]
}

'''+x+"\n    proof *packProofScratch",1)
s=s.replace("st.readPackedRecord(sum, loc, h, tr, false)","st.readPackedRecord(sum, loc, h, tr, false, nil)")
s=s.replace("st.readPackedRecord(sum, loc, h, nil, true)","st.readPackedRecord(sum, loc, h, nil, true, nil)")
a=s.index("func (st *packState) readPackedRecord("); b=s.index("// decodePackPayload turns",a)
x=s[a:b].replace("deferRawHash bool)","deferRawHash bool, proof *packProofScratch)",1)
needle="buf := make([]byte, packRecordHeaderSize+int(loc.stored))"
assert x.count(needle)==1
x=x.replace(needle,'''size := packRecordHeaderSize+int(loc.stored)
    var buf []byte
    if proof==nil {buf=make([]byte,size)} else {buf=packProofBuffer(&proof.stored,size)}''')
dstart=x.index("data, err := decodePackPayloadD(")
if form=="dual":
    x=x[:dstart]+'''var work []byte
    if proof!=nil && (isBlockedCodec(loc.codec)||loc.codec==packCodecDeflate||loc.codec==packCodecPreset) &&
        loc.logical<=packProofScratchLimit && checkPackLengths(loc.codec,loc.stored,loc.logical)==nil {
        work=packProofBuffer(&proof.decoded,int(loc.logical))
    }
    '''+x[dstart:]
    x=x.replace("loc.logical, sum, nil, st.dictFor","loc.logical, sum, work, st.dictFor")
x=x.replace("return data, nil","if proof!=nil {return nil,nil}\n    return data, nil")
s=s[:a]+x+s[b:]
a=s.index("func (s *Store) copyAtTierH("); b=s.index("// looseProof142",a)
x=s[a:b]
needle="_, err := st.readPackedH(sum, loc, h)"
assert x.count(needle)==1
x=x.replace(needle,'''var work *packProofScratch
        if h!=nil {
            if h.proof==nil {h.proof=&packProofScratch{}}
            work=h.proof
        }
        _, err := st.readPackedRecord(sum,loc,h,nil,false,work)''')
s=s[:a]+x+s[b:]
Path(sys.argv[2]).write_text(s)
