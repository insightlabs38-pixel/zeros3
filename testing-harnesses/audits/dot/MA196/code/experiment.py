from pathlib import Path
p=Path("work/zeros3.go");s=p.read_text()
a=s.index('func finishLocIndexFrom(');b=s.index('\n// mergeLevels',a)
f=s[a:b]
f='var ma196Mode int // lab-only\n\n'+f
q=f.index('\n\tj := 0')
f=f[:q]+'''
	if filter && w>0 && len(inputs)==0 && ma196Mode!=0 {
		f:=newLocFilter(w)
		if ma196Mode==1 {
			j:=0
			for b:=range 1<<nb {
				ix.tbl[b]=uint32(j)
				for j<w&&int(binary.BigEndian.Uint32(ix.recs[j].sum[:4])>>ix.shift)==b {
					f.add(&ix.recs[j].sum)
					j++
				}
			}
		} else {
			j:=0
			for i:=range ix.recs {
				r:=&ix.recs[i]
				b:=int(binary.BigEndian.Uint32(r.sum[:4])>>ix.shift)
				for j<=b {ix.tbl[j]=uint32(i);j++}
				if ma196Mode==2 {f.add(&r.sum)}
			}
			for j<1<<nb {ix.tbl[j]=uint32(w);j++}
			if ma196Mode==3 {for i:=range ix.recs {f.add(&ix.recs[i].sum)}}
		}
		ix.tbl[1<<nb]=uint32(w)
		ix.filter=f
		return ix
	}
'''+f[q:]
s=s[:a]+f+s[b:]
p.write_text(s)
