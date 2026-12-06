from pathlib import Path
p=Path('work/zeros3.go');s=p.read_text()
a=s.index('func (m *segMgr) runBatch(');b=s.index('// failActive',a)
f=s[a:b]
f="var ma194Mode int // lab only\n\n"+f
f=f.replace('if seg.size+est > segHardMax()', 'if ma194Mode != 3 && seg.size+est > segHardMax()',1)
f=f.replace('buf := m.getBuf(int(est))\n\tdefer func() { m.putBuf(buf) }()', '''var buf []byte
	if ma194Mode==0 {buf=m.getBuf(int(est))}
	defer func(){if buf!=nil {m.putBuf(buf)}}()''',1)
mark='\toff := uint64(seg.size)'
x=f.index(mark)
y=f.index('\n\ti := -1',x)
f=f[:x]+'''	var acceptedInline [64]*segRecord
	accepted:=acceptedInline[:0]
	actualBytes:=int64(0)
	off := uint64(seg.size)
	emit:=func(rec *segRecord){
		e := packEntry{sha: rec.sum, off: off + packRecordHeaderSize, stored: uint32(len(rec.data)), logical: uint32(len(rec.data)), codec: packCodecRaw}
		var hdr [packRecordHeaderSize]byte
		putPackRecordHeader(hdr[:], e)
		buf = append(append(buf, hdr[:]...), rec.data...)
		off = e.off+uint64(e.stored)
		placed = append(placed,e)
	}
'''+f[y:]
x=f.index('\n\ti := -1')
y=f.index('\n\tm.nBatches.Add',x)
g=f[x:y]
g=g.replace('for _, rec := range r.recs {','for j := range r.recs {\n\t\t\trec:=&r.recs[j]',1)
c=g.index('\t\t\te := packEntry')
d=g.index('\t\t\tif pend != nil {',c)
g=g[:c]+'''			if ma194Mode>=2 {
				accepted=append(accepted,rec)
				actualBytes+=packRecordHeaderSize+int64(len(rec.data))
			} else {
				if buf==nil {buf=m.getBuf(int(est))}
				emit(rec)
			}
'''+g[d:]
g+='''
	if ma194Mode>=2&&len(accepted)>0 {
		if ma194Mode==3 && seg.size+actualBytes>segHardMax() && len(seg.entries)>0 {
			if err:=m.roll(seg);err!=nil{return err}
			if seg,err=m.ensureActive();err!=nil{return err}
			off=uint64(seg.size)
		}
		buf=m.getBuf(int(actualBytes))
		placed=make([]packEntry,0,len(accepted))
		for _,rec:=range accepted {emit(rec)}
	}
'''
f=f[:x]+g+f[y:]
s=s[:a]+f+s[b:];p.write_text(s)
