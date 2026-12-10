from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
a=s.index('func (s *sealSegRef) index(');b=s.index('// block returns',a)
seg=s[a:b]
mark='	hdr := make([]byte, sealSegHeaderSize)'
assert seg.count(mark)==1
seg=seg.replace(mark,'''	return s.ma797IndexFile(store,f)
}
func(s *sealSegRef) ma797IndexFile(store [16]byte,f *os.File)([]sealIndexEntry,error){
'''+mark)
s=s[:a]+seg+s[b:]
a=s.index('func (s *sealSegRef) verify(buf');b=s.index('// openJournalLog',a)
seg=s[a:b]
mark='	fi, err := f.Stat()'
assert seg.count(mark)==1
seg=seg.replace(mark,'''	return s.ma797VerifyFile(f,buf)
}
func(s *sealSegRef) ma797VerifyFile(f *os.File,buf []byte) error{
'''+mark)
extra='''var ma797ReuseFD bool

func (s *sealSegRef) ma797VerifyIndex(store [16]byte,buf []byte)error{
	f,e:=os.Open(s.path)
	if e!=nil{return sealDamage("segment %s: %v",filepath.Base(s.path),e)}
	defer f.Close()
	if e=s.ma797VerifyFile(f,buf);e!=nil{return e}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.idx=nil
	_,e=s.ma797IndexFile(store,f)
	return e
}

'''
s=s[:a]+extra+seg+s[b:]
a=s.index('func (st *sealState) verifySegments()');b=s.index('var ma797ReuseFD',a)
seg=s[a:b];mark='			for s := range todo {'
assert seg.count(mark)==1
seg=seg.replace(mark,mark+'''
				if ma797ReuseFD {
					if errs[w]=s.ma797VerifyIndex(st.desc.Store,buf);errs[w]!=nil {return}
					continue
				}
''')
p.unlink();p.write_text(s[:a]+seg+s[b:])
