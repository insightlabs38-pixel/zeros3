from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func agSealPayload(');b=s.index('// agReadSeal returns',a)
q=s[a:b]
old='func agSealPayload(ents []agEnt) []byte {\n\tb := binary.AppendUvarint(nil, uint64(len(ents)))'
assert q.count(old)==1
q=q.replace(old,'''func agSealPayload(ents []agEnt) []byte {
    return agAppendSealPayload(nil,ents)
}
func agAppendSealPayload(b []byte, ents []agEnt) []byte {
    b = binary.AppendUvarint(b, uint64(len(ents)))''')
q+='''// agSealFrameBytes builds the exact existing frame and leaves capacity
// for the trailer, whose offset is chosen by the caller.
func agSealFrameBytes(ents []agEnt) []byte {
    width := func(v uint64) int { return max(1,(bits.Len64(v)+6)/7) }
    n := width(uint64(len(ents))) + 33*len(ents)
    for _, e := range ents {
        n += width(uint64(e.loc.off)) + width(uint64(e.loc.n))
    }
    b := make([]byte,9,agFrameOver+n+agTrailerLen)
    copy(b,agFrameMagic)
    b[4]=agSealFrame
    binary.LittleEndian.PutUint32(b[5:9],uint32(n))
    b=agAppendSealPayload(b,ents)
    return binary.LittleEndian.AppendUint32(b,crc32.Checksum(b[4:],castagnoliTable))
}

'''
s=s[:a]+q+s[b:]
old='fr := agFrame(agSealFrame, agSealPayload(g.ents))'
assert s.count(old)==1
p.write_text(s.replace(old,'fr := agSealFrameBytes(g.ents)'))
