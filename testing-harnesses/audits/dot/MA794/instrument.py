from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
a=s.index('type journalLog struct {')
s=s[:a]+'var ma794Pool bool\nvar ma794Hits atomic.Int64\n\n'+s[a:].replace('type journalLog struct {','type journalLog struct {\n\tma794Readers chan io.ReadCloser',1)
a=s.index('func newJournalLog(');b=s.index('func (l *journalLog) Close()',a)
seg=s[a:b];mark='		l.st.Store(st)'
assert seg.count(mark)==1
s=s[:a]+seg.replace(mark,mark+'\n\t\tif ma794Pool {l.ma794Readers=make(chan io.ReadCloser,2)}')+s[b:]
a=s.index('func (l *journalLog) block(');b=s.index('func (l *journalLog) lookupLocked(',a)
seg=s[a:b];assert seg.count('decodeSealBlock(')==2
s=s[:a]+seg.replace('decodeSealBlock(','l.ma794Decode(')+s[b:]
a=s.index('func decodeSealBlock(');b=s.index('// sealBlocksInflated',a)
seg=s[a:b]
mark='func decodeSealBlock(path string, e sealIndexEntry) ([]byte, error) {'
assert seg.count(mark)==1
seg=seg.replace(mark,mark+'''
	return ma794DecodeWith(path,e,nil)
}

func (l *journalLog) ma794Decode(path string,e sealIndexEntry)([]byte,error){
	if l.ma794Readers==nil{return decodeSealBlock(path,e)}
	var zr io.ReadCloser
	select {
	case zr=<-l.ma794Readers:
		ma794Hits.Add(1)
	default:
		zr=flate.NewReader(bytes.NewReader(nil))
	}
	out,err:=ma794DecodeWith(path,e,zr)
	// The retained decoder must not keep a large compressed block alive.
	if e:=zr.(flate.Resetter).Reset(bytes.NewReader(nil),nil);e==nil{
		select {case l.ma794Readers<-zr: default: _=zr.Close()}
	}else{_=zr.Close()}
	return out,err
}

func ma794DecodeWith(path string,e sealIndexEntry,zr io.ReadCloser)([]byte,error){
''').replace('return inflateSealBlock(comp, e, filepath.Base(path))','return inflateSealBlockInto(nil,zr,comp,e,filepath.Base(path))')
s=s[:a]+seg+s[b:];p.unlink();p.write_text(s)
