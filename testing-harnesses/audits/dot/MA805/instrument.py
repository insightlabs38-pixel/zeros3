from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
a=s.index('func repZSnewMatchModel('); b=s.index('// Port source',a); z=s[a:b]
z=z.replace('func repZSnewMatchModel(window int64) *repZSmatchModel {','''func repZSnewMatchModel(window int64) *repZSmatchModel {
 return repZSnewMatchModelSpan(window,0)
}
func repZSnewMatchModelSpan(window,span int64) *repZSmatchModel {''')
needle='for int64(size) < window+2*repZSmaxBlock {'
assert z.count(needle)==1
z=z.replace(needle,'''ring:=window+2*repZSmaxBlock
 if span>0 {ring=min(ring,span)}
 for int64(size) < ring {''')
s=s[:a]+z+s[b:]
a=s.index('func (z *zsSeek) enter('); b=s.index('// windowStart',a); z=s[a:b]
old='''	for j := sg.block; j < len(f.Blocks); j++ {
		if f.Blocks[j].Model {
			rf.model = repZSnewMatchModel(fh.window)
			break
		}
	}
	rf.hist.total = sg.plain - fplain
	if rf.model != nil && sg.plain > fplain {
		wb, err := pw.at(z.windowStart(f, fh, sg, at, last, fplain), sg.plain)
		if err != nil {
			return nil, err
		}
		rf.hist.buf = append([]byte(nil), wb...)
	}
	return rf, nil'''
new='''	lo,scope:=sg.plain,int64(0)
	for j := sg.block; j < len(f.Blocks); j++ {
		if f.Blocks[j].Model {
			
			if sg.plain>fplain{lo=z.windowStart(f,fh,sg,at,last,fplain)}
			if ma805Mode!=0 && z.reach!=nil {
				// Include every touched block in this frame, including the
				// entire final block even when the output clips its bytes.
				hi:=sg.plain
				for i:=at;i<min(last,len(z.segs)) && z.segs[i].frame==sg.frame;i++{
					g:=z.segs[i]
					if g.block>=0 {hi=g.plain+int64(f.Blocks[g.block].DecLen)}
				}
				scope=hi-lo
			}
			ringSpan:=int64(0)
			if ma805Mode&1!=0{ringSpan=scope}
			rf.model = repZSnewMatchModelSpan(fh.window,ringSpan)
			break
		}
	}
	rf.hist.total = sg.plain - fplain
	if rf.model != nil {
		var wb []byte
		if sg.plain>fplain{
			var err error
			wb,err=pw.at(lo,sg.plain)
			if err!=nil{return nil,err}
		}
		if ma805Mode&2!=0 && scope>int64(len(wb)) && scope<=1<<20 {
			rf.hist.buf=make([]byte,len(wb),int(scope))
			copy(rf.hist.buf,wb)
		}else{
			rf.hist.buf=append([]byte(nil),wb...)
		}
	}
	return rf,nil'''
assert z.count(old)==1;z=z.replace(old,new)
p.unlink();p.write_text(s[:a]+'var ma805Mode int\n\n'+z+s[b:])
