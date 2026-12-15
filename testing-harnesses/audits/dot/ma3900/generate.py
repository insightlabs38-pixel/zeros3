from pathlib import Path
import sys
a,b,c=map(Path,sys.argv[1:])
s=a.read_text()
lo=s.index('func carReadRange(');hi=s.index('// encodeCAR analyses',lo)
p=s[lo:hi]
x='''		cid := rep.cidOf(r)
		buf = binary.AppendUvarint(buf[:0], uint64(len(cid))+uint64(len(d)))
		buf = append(append(buf, cid...), d...)'''
assert p.count(x)==1
p=p.replace(x,'''        from,to:=max(0,off-pos),min(secLen,end-pos)
        if to>from && to-from<=4096 && to-from<secLen {
            buf=rep.appendSectionClip(buf[:0],r,d,from,to)
            if len(buf)!=int(to-from) {return repCorrupt("CAR clip length")}
            if _,err:=w.Write(buf);err!=nil{return err}
            pos+=secLen
            if pos>=end{break}
            continue
        }
'''+x)
b.write_text(s[:lo]+c.read_text().replace('ma3882AppendClip','appendSectionClip')+p+s[hi:])
