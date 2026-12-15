from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
lo=s.index('func (rep *carRep) cidLen(')
s=s[:lo]+'''// appendCID writes the same canonical CID to the caller's section scratch.
func (rep *carRep) appendCID(b []byte, r *carRef) []byte {
    if r.derived {return append(append(b,rep.prefixes[r.prefix]...),r.sum[:]...)}
    return append(b,r.cid...)
}

'''+s[lo:]
t={
'''	cid := rep.cidOf(r)
	buf = binary.AppendUvarint(buf[:0], uint64(len(cid))+uint64(len(d)))
	buf = append(buf, cid...)
	buf = append(buf, d...)''':
'''    buf = binary.AppendUvarint(buf[:0],uint64(rep.cidLen(r))+uint64(len(d)))
    buf = append(rep.appendCID(buf,r),d...)''',
'''		cid := rep.cidOf(r)
		buf = binary.AppendUvarint(buf[:0], uint64(len(cid))+uint64(len(d)))
		buf = append(append(buf, cid...), d...)''':
'''    buf = binary.AppendUvarint(buf[:0],uint64(rep.cidLen(r))+uint64(len(d)))
    buf = append(rep.appendCID(buf,r),d...)'''
}
for l,r in t.items():
    assert s.count(l)==1
    s=s.replace(l,r)
b.write_text(s)
