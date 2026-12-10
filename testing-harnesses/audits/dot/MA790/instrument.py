from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
a=s.index('func (st *sealState) verifySegments()');b=s.index('func (s *sealSegRef) verify(',a)
seg=s[a:b]
old='	var wg sync.WaitGroup'
add='''	bufLen := 1 << 20
	if ma790Bound {
		var largest int64
		for _,seg:=range st.segs {
			largest=max(largest,seg.meta.Size)
		}
		bufLen=int(max(1,min(int64(bufLen),largest)))
	}
'''+old
assert seg.count(old)==1 and seg.count('make([]byte, 1<<20)')==1
p.unlink();p.write_text(s[:a]+'var ma790Bound bool\n\n'+seg.replace(old,add).replace('make([]byte, 1<<20)','make([]byte, bufLen)')+s[b:])
