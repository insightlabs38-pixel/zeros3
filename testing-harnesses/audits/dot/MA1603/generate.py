from pathlib import Path
p=Path(__file__).resolve().parent/'src'/'zeros3.go';s=p.read_text()
x='''type packHandles struct {
	st *packState'''
assert s.count(x)==1
s=s.replace(x,'''var ma1603Mode int
var ma1603PackReads,ma1603LooseReads atomic.Int64
type ma1603Scratch struct {
	want int64
	input,decoded,loose []byte
}
type packHandles struct {
	st *packState
	mp *ma1603Scratch''')
a=s.index('func (s *Store) casReadH(')
b=s.index('// casReadSpan returns',a)
f=s[a:b]
x='''			data, err = os.ReadFile(s.chunkPath(sum))'''
assert f.count(x)==1
f=f.replace(x,'''			if h!=nil&&h.mp!=nil&&ma1603Mode&2!=0&&h.mp.want>0&&h.mp.want<=cdcMaxChunkSize {
				data,err=ma1603Loose(h.mp,s.chunkPath(sum))
			} else {
				data,err=os.ReadFile(s.chunkPath(sum))
			}''')
f+='''func ma1603Loose(mp *ma1603Scratch,path string)([]byte,error) {
	f,err:=os.Open(path)
	if err!=nil{return nil,err}
	n:=int(mp.want)
	mp.loose=slices.Grow(mp.loose[:0],n+1)[:n+1]
	got,err:=io.ReadFull(f,mp.loose)
	f.Close()
	if got==n&&err==io.ErrUnexpectedEOF {
		ma1603LooseReads.Add(1)
		return mp.loose[:n:n],nil
	}
	return os.ReadFile(path)
}

'''
s=s[:a]+f+s[b:]
a=s.index('func (st *packState) readPackedRecord(')
b=s.index('func decodePackPayloadD(',a)
f=s[a:b]
x='''	buf := make([]byte, rh+int64(loc.stored))'''
assert f.count(x)==1
f=f.replace(x,'''	var buf,dst []byte
	if h!=nil&&h.mp!=nil&&ma1603Mode&1!=0&&loc.stored<=2*cdcMaxChunkSize&&loc.logical<=cdcMaxChunkSize {
		ma1603PackReads.Add(1)
		n:=int(rh)+int(loc.stored)
		h.mp.input=slices.Grow(h.mp.input[:0],n)[:n]
		buf=h.mp.input
		if loc.codec==packCodecDeflate||loc.codec==packCodecPreset||isBlockedCodec(loc.codec) {
			h.mp.decoded=slices.Grow(h.mp.decoded[:0],int(loc.logical))
			dst=h.mp.decoded
		}
	} else {
		buf=make([]byte,rh+int64(loc.stored))
	}''')
x='''buf[rh:], loc.logical, sum, nil, st.dictFor(loc.pack), maint'''
assert f.count(x)==2
s=s[:a]+f.replace(x,'''buf[rh:], loc.logical, sum, dst, st.dictFor(loc.pack), maint''')+s[b:]
a=s.index('func (m *multipartReader) Read(')
b=s.index('// buildManifestV1FromRefs',a)
f=s[a:b]
x='''		data, err := m.s.casReadH(sum, nil, m.h)'''
assert f.count(x)==1
s=s[:a]+f.replace(x,'''		if m.h!=nil && m.h.mp!=nil {m.h.mp.want=ref.Length}
		data, err := m.s.casReadH(sum, nil, m.h)''')+s[b:]
x='''		mr := &multipartReader{s: s, h: &packHandles{fds: &s.fds}, parts: parts}'''
assert s.count(x)==1
s=s.replace(x,x+'\n\t\tif ma1603Mode!=0 {mr.h.mp=new(ma1603Scratch)}')
p.write_text(s)
