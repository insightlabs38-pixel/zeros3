from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
lo=s.index('func (rep *carRep) cidOf(')
hi=s.index('// encodeCAR analyses',lo)
p=s[lo:hi]
def once(x,y):
    global p
    assert p.count(x)==1,x
    p=p.replace(x,y)
once('func (rep *carRep) cidLen(', '''func (rep *carRep) maAppendCID(b []byte,r *carRef) []byte {
    if r.derived {return append(append(b,rep.prefixes[r.prefix]...),r.sum[:]...)}
    return append(b,r.cid...)
}

func (rep *carRep) cidLen(''')
once('''		recs := make([]carIndexRec, 0, len(rep.refs))
		for i := range rep.refs {
			r := &rep.refs[i]
			c, _, _ := parseCARCID(rep.cidOf(r))''','''        recs := make([]carIndexRec, 0, len(rep.refs))
        var standard [64]bool
        canBorrow:=ma3868Mode&2!=0 && len(rep.prefixes)<=len(standard)
        if canBorrow {
            var cid [4*carMaxVarint+32]byte
            for i,p:=range rep.prefixes {
                if len(p)>len(cid)-32 {continue}
                copy(cid[:],p)
                c,n,e:=parseCARCID(cid[:len(p)+32])
                standard[i]=e==nil && c.Prefix==len(p) && len(c.Digest)==32 && n==len(p)+32 && c.HashCode==carMhSHA2_256
            }
        }
        for i:=range rep.refs {
            r:=&rep.refs[i]
            var c carCID
            if canBorrow && r.derived && standard[r.prefix] {
                c=carCID{HashCode:carMhSHA2_256,Digest:r.sum[:]}
            } else {
                c,_,_=parseCARCID(rep.cidOf(r))
            }''')
once('''	cid := rep.cidOf(r)
	buf = binary.AppendUvarint(buf[:0], uint64(len(cid))+uint64(len(d)))
	buf = append(buf, cid...)
	buf = append(buf, d...)''','''    if ma3868Mode&1!=0 {
        buf=binary.AppendUvarint(buf[:0],uint64(rep.cidLen(r))+uint64(len(d)))
        buf=append(rep.maAppendCID(buf,r),d...)
    } else {
        cid:=rep.cidOf(r)
        buf=binary.AppendUvarint(buf[:0],uint64(len(cid))+uint64(len(d)))
        buf=append(append(buf,cid...),d...)
    }''')
once('''		cid := rep.cidOf(r)
		buf = binary.AppendUvarint(buf[:0], uint64(len(cid))+uint64(len(d)))
		buf = append(append(buf, cid...), d...)''','''    if ma3868Mode&1!=0 {
        buf=binary.AppendUvarint(buf[:0],uint64(rep.cidLen(r))+uint64(len(d)))
        buf=append(rep.maAppendCID(buf,r),d...)
    } else {
        cid:=rep.cidOf(r)
        buf=binary.AppendUvarint(buf[:0],uint64(len(cid))+uint64(len(d)))
        buf=append(append(buf,cid...),d...)
    }''')
b.write_text(s[:lo]+p+s[hi:])
