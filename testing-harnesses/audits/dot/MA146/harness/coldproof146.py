#!/usr/bin/env python3
"""Keep the shared ordinary packed-reader body byte-for-byte unchanged."""
from pathlib import Path
import sys
incumbent,guard=map(lambda s:Path(s).read_text(),sys.argv[1:3])
def limits(x):
    return x.index("func (st *packState) readPackedRecord("),x.index("// decodePackPayload turns")
a,b=limits(guard);ia,ib=limits(incumbent)
x=incumbent[ia:ib]+'''// provePackedWindow uses a hint only after regular CAS matched the current
// sealed record. It has no data-returning form. Anything questionable is
// always retried by the unmodified single-record read.
func (st *packState) provePackedWindow(sum [32]byte, loc packLoc, proof *packProofScratch) bool {
    w:=proof.window
    if w.st!=st || w.pack!=loc.pack {return false}
    size:=packRecordHeaderSize+int(loc.stored)
    at:=int64(loc.off)-packRecordHeaderSize-w.start
    if at<0||at+int64(size)>int64(len(w.data)){return false}
    v:=w.data[int(at):int(at)+size:int(at)+size]
    var header [packRecordHeaderSize]byte
    putPackRecordHeader(header[:],packEntry{sha:sum,stored:loc.stored,logical:loc.logical,codec:loc.codec})
    if [packRecordHeaderSize]byte(v[:packRecordHeaderSize])!=header{return false}
    var work []byte
    if (isBlockedCodec(loc.codec)||loc.codec==packCodecDeflate||loc.codec==packCodecPreset) &&
        loc.logical<=packProofScratchLimit && checkPackLengths(loc.codec,loc.stored,loc.logical)==nil {
        work=packProofBuffer(&proof.decoded,int(loc.logical),0)
    }
    _,err:=decodePackPayloadD(loc.codec,v[packRecordHeaderSize:],loc.logical,sum,work,st.dictFor(loc.pack),true)
    return err==nil
}

'''
guard=guard[:a]+x+guard[b:]
assert "retryPackedProofWindow" not in guard
needle="data, err := st.readPackedRecord(sum, loc, h, s.packTrace, false, proof)"
assert guard.count(needle)==1
guard=guard.replace(needle,'''if proof!=nil && proof.window!=nil && h.f!=nil && h.f==proof.window.file &&
                (s.packTrace==nil||s.packTrace.OnRecord==nil) &&
                st.provePackedWindow(sum,loc,proof) {
                return nil,nil
            }
            '''+needle,1)
p0=guard.index("type packProofWindow struct {")
p1=guard.index("type packProofScratch struct {",p0)
window=guard[p0:p1].replace("struct {","struct {\n    file *packFile",1)
guard=guard[:p0]+window+guard[p1:]
assert guard.count("w.st, w.pack, w.start = st, pack, lo")==1
guard=guard.replace("w.st, w.pack, w.start = st, pack, lo","w.st, w.pack, w.start, w.file = st, pack, lo, f")
Path(sys.argv[3]).write_text(guard)
