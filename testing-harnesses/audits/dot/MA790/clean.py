from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:]);s=src.read_text()
a=s.index('func (st *sealState) verifySegments()');b=s.index('func (s *sealSegRef) verify(',a)
seg=s[a:b]
old='''	todo := make(chan *sealSegRef, len(st.segs))
	for _, s := range st.segs {
		todo <- s
	}'''
new='''	todo := make(chan *sealSegRef, len(st.segs))
	var largest int64
	for _, s := range st.segs {
		todo <- s
		largest = max(largest, s.meta.Size)
	}
	// The descriptor is an allocation hint only, bounded by the old
	// cap; verify still checks actual size and both digests.
	bufLen := int(max(1,min(1<<20,largest)))'''
assert seg.count(old)==1 and seg.count('make([]byte, 1<<20)')==1
dst.write_text(s[:a]+seg.replace(old,new).replace('make([]byte, 1<<20)','make([]byte, bufLen)')+s[b:])
