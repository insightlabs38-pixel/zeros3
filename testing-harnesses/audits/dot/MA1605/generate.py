from pathlib import Path
r=Path(__file__).resolve().parent
g=r.parent/'ma1602'/'generate.py'
exec(compile(g.read_text(),str(g),"exec"),{"__file__":str(r/'generate.py')})
p=r/'src'/'zeros3.go';s=p.read_text()
a=s.index('func (s *Store) casReadH(')
b=s.index('// casReadSpan returns',a)
t=s[a:b]
x='''func (s *Store) casReadH(sum [32]byte, skip map[int32]bool, h *packHandles) ([]byte, error) {'''
assert t.count(x)==1
t=t.replace(x,x+'''
	return s.casReadScratch(sum,skip,h,nil)
}

// Scratch is supplied only by the multipart reader, which consumes a
// chunk before asking for the next one. Normal CAS readers still own
// their independently allocated buffers.
func (s *Store) casReadScratch(sum [32]byte,skip map[int32]bool,h *packHandles,scratch *multipartReadScratch)([]byte,error){''')
x='''			data, err = os.ReadFile(s.chunkPath(sum))'''
assert t.count(x)==1
t=t.replace(x,'''			path:=s.chunkPath(sum)
			if scratch!=nil && scratch.want>0 && scratch.want<=cdcMaxChunkSize {
				data,err=scratch.readLoose(path)
			} else {
				data,err=os.ReadFile(path)
			}''')
x='''data, err := st.readPackedT(sum, loc, h, s.packTrace)'''
assert t.count(x)==1
t=t.replace(x,'''data, err := st.readPackedRecordScratch(sum,loc,h,s.packTrace,false,scratch)''')
s=s[:a]+t+s[b:]
a=s.index('func (st *packState) readPackedRecord(')
b=s.index('func decodePackPayloadD(',a)
t=s[a:b]
x='''func (st *packState) readPackedRecord(sum [32]byte, loc packLoc, h *packHandles, tr *packTrace, deferRawHash bool) ([]byte, error) {'''
assert t.count(x)==1
t=t.replace(x,x+'''
	return st.readPackedRecordScratch(sum,loc,h,tr,deferRawHash,nil)
}

func (st *packState) readPackedRecordScratch(sum [32]byte,loc packLoc,h *packHandles,tr *packTrace,deferRawHash bool,scratch *multipartReadScratch)([]byte,error){''')
x='''	buf := make([]byte, rh+int64(loc.stored))'''
assert t.count(x)==1
t=t.replace(x,'''	var buf,dst []byte
	if scratch!=nil && int64(loc.logical)==scratch.want && loc.logical<=cdcMaxChunkSize && loc.stored<=2*cdcMaxChunkSize {
		n:=int(rh)+int(loc.stored)
		scratch.encoded=slices.Grow(scratch.encoded[:0],n)[:n]
		buf=scratch.encoded
		if loc.codec==packCodecDeflate || loc.codec==packCodecPreset || isBlockedCodec(loc.codec) {
			scratch.decoded=slices.Grow(scratch.decoded[:0],int(loc.logical))
			dst=scratch.decoded
		}
	} else {
		buf=make([]byte,rh+int64(loc.stored))
	}''')
x='buf[rh:], loc.logical, sum, nil, st.dictFor(loc.pack), maint'
assert t.count(x)==2
s=s[:a]+t.replace(x,'buf[rh:], loc.logical, sum, dst, st.dictFor(loc.pack), maint')+s[b:]
a=s.index('type multipartReader struct {')
b=s.index('// buildManifestV1FromRefs',a)
t=s[a:b]
x='''	cur      []byte
}'''
assert t.count(x)==1
t=t.replace(x,x[:-1]+'''	scratch multipartReadScratch
}

type multipartReadScratch struct {
	want int64
	encoded,decoded,loose []byte
}

// The common exact-size read uses the private scratch. Anything else
// goes through the existing full-file path and verification.
func (s *multipartReadScratch) readLoose(path string) ([]byte,error) {
	f,err:=os.Open(path)
	if err!=nil { return nil,err }
	n:=int(s.want)
	s.loose=slices.Grow(s.loose[:0],n+1)[:n+1]
	got,err:=io.ReadFull(f,s.loose)
	f.Close()
	if got==n && err==io.ErrUnexpectedEOF {return s.loose[:n:n],nil}
	return os.ReadFile(path)
}''')
x='''		data, err := m.s.casReadH(sum, nil, m.h)'''
assert t.count(x)==1
t=t.replace(x,'''		m.scratch.want=ref.Length
		data,err:=m.s.casReadScratch(sum,nil,m.h,&m.scratch)''')
p.write_text(s[:a]+t+s[b:])
