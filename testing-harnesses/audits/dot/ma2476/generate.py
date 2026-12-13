from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
x='type packHandles struct {'
assert s.count(x)==1
s=s.replace(x,x+'\n\tverifyInput *[]byte',1)
a=s.index('func (st *packState) readPackedRecord(');b=s.index('\n// decodePackPayload',a)
f=s[a:b]
old='buf := make([]byte, rh+int64(loc.stored))'
assert f.count(old)==1
f=f.replace(old,'''size := int(rh)+int(loc.stored)
	var buf []byte
	// Only these decode paths guarantee that a returned logical slice
	// never aliases the stored input. Raw and native dictionary paths
	// keep the original owned record allocation.
	if h!=nil && h.verifyInput!=nil && (isBlockedCodec(loc.codec)||loc.codec==packCodecDeflate||loc.codec==packCodecPreset) {
		if cap(*h.verifyInput)>=size {ma2476Avoided.Add(uint64(size))}
		*h.verifyInput=slices.Grow((*h.verifyInput)[:0],size)[:size]
		buf=*h.verifyInput
	} else {
		buf=make([]byte,size)
	}''')
s=s[:a]+f+s[b:]
a=s.index('func (s *Store) runWhole(');b=s.index('\n// =============================================================================',a)
f=s[a:b]
assert f.count('&packHandles{}')==2
f=f.replace('h := &packHandles{}','h := &packHandles{}\n\t\tif ma2476Reuse{h.verifyInput=new([]byte)}')
p.write_text(s[:a]+'var ma2476Reuse bool\nvar ma2476Avoided atomic.Uint64\n\n'+f+s[b:])
