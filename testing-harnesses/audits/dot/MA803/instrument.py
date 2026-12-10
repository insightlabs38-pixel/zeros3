from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
a=s.index('func (z *zsSeek) enter('); b=s.index('// windowStart',a); z=s[a:b]
old='''	if rf.model != nil && sg.plain > fplain {
		wb, err := pw.at(z.windowStart(f, fh, sg, at, last, fplain), sg.plain)
		if err != nil {
			return nil, err
		}
		rf.hist.buf = append([]byte(nil), wb...)
	}'''
new='''	if rf.model != nil {
		lo:=sg.plain
        var wb []byte
		if sg.plain>fplain{
			lo=z.windowStart(f,fh,sg,at,last,fplain)
			var err error
			wb,err=pw.at(lo,sg.plain)
			if err!=nil{return nil,err}
		}
		var scope int64
		if ma803Mode!=0 && z.reach!=nil{
			hi:=sg.plain
			for i:=at;i<min(last,len(z.segs)) && z.segs[i].frame==sg.frame;i++{
				g:=z.segs[i]
				if g.block>=0{hi=g.plain+int64(f.Blocks[g.block].DecLen)}
			}
			scope=hi-lo
		}
		if scope>int64(len(wb)) && scope<=1<<20{
			rf.hist.buf=make([]byte,len(wb),int(scope))
			copy(rf.hist.buf,wb)
		}else{
			rf.hist.buf=append([]byte(nil),wb...)
		}
	}'''
assert z.count(old)==1;z=z.replace(old,new)
p.unlink();p.write_text(s[:a]+'var ma803Mode int\n\n'+z+s[b:])
