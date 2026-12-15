from pathlib import Path
import subprocess,sys
a,b,c=map(Path,sys.argv[1:])
subprocess.run([sys.executable,"ma3858/generate.py",str(a),str(b)],check=True)
s=b.read_text().replace("ma3858Mode","ma3882Mode")
lo=s.index('func carReadRange(');hi=s.index('// encodeCAR analyses',lo)
p=s[lo:hi]
x='''		cid := rep.cidOf(r)
		buf = binary.AppendUvarint(buf[:0], uint64(len(cid))+uint64(len(d)))
		buf = append(append(buf, cid...), d...)'''
assert p.count(x)==1
p=p.replace(x,'''        from,to:=max(0,off-pos),min(secLen,end-pos)
        if ma3882Mode==5 && to>from && to-from<=4096 && to-from<secLen {
            buf=rep.ma3882AppendClip(buf[:0],r,d,from,to)
            if len(buf)!=int(to-from) {return repCorrupt("CAR clip length")}
            if _,err:=w.Write(buf);err!=nil{return err}
            pos+=secLen
            if pos>=end{break}
            continue
        }
'''+x)
s=s[:lo]+c.read_text()+p+s[hi:]
l=s.index('func (b *authRepBody) readSeek(');h=s.index('func (b *authRepBody) ReadAt(',l)
s=s[:l]+s[l:h].replace('ma3882Mode==4','ma3882Mode>=4')+s[h:]
b.write_text(s)
