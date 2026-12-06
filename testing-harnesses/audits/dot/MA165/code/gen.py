#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
mode=sys.argv[2]
assert mode in ('paired','selected')
def edit(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
i=s.index('type packHandles struct {')
j=s.index('\n}',i)
prefix='''// packDataScratch165 is private to a reader that copies each chunk before
// fetching another. It is never used by callers that retain returned bytes.
type packDataScratch165 struct {stored, decoded []byte; limit int}

func (v *packDataScratch165) buffer(cur *[]byte,size,header int) []byte {
	payload:=size-header
	if payload>v.limit{return make([]byte,size)}
	if cap(*cur)<size {
		capacity:=4096
		for capacity<payload{capacity<<=1}
		*cur=make([]byte,capacity+header)
	}
	return (*cur)[:size]
}

'''
s=s[:i]+prefix+s[i:j]+'''
	ordinary165 bool
	data165 *packDataScratch165'''+('''
	noKeep165 bool''' if mode=='paired' else '')+s[j:]
i=s.index('func (st *packState) readPackedRecord(')
j=s.index('\n// provePackedWindow',i)
f=s[i:j]
if mode=='paired':
 assert f.count('if h != nil {')==1
 f=f.replace('if h != nil {','if h != nil && !h.noKeep165 {',1)
old='''	var buf []byte
	if proof == nil {
		buf = make([]byte, size)
	} else {
		buf = packProofBuffer(&proof.stored, size, packRecordHeaderSize)
	}'''
new='''	var dataScratch *packDataScratch165
	if proof==nil && h!=nil && h.data165!=nil && loc.logical<=cdcMaxChunkSize && size<=2*cdcMaxChunkSize{
		dataScratch=h.data165
	}
	var buf []byte
	if proof != nil {
		buf = packProofBuffer(&proof.stored, size, packRecordHeaderSize)
	} else if dataScratch!=nil {
		buf=dataScratch.buffer(&dataScratch.stored,size,packRecordHeaderSize)
	} else {
		buf=make([]byte,size)
	}'''
assert f.count(old)==1
f=f.replace(old,new,1)
needle='''	data, err := decodePackPayloadD(loc.codec, buf[packRecordHeaderSize:], loc.logical, sum, work, st.dictFor(loc.pack), h != nil)'''
assert f.count(needle)==1
f=f.replace(needle,'''	if dataScratch!=nil && (isBlockedCodec(loc.codec) || loc.codec==packCodecDeflate || loc.codec==packCodecPreset) &&
		checkPackLengths(loc.codec,loc.stored,loc.logical)==nil{
		work=dataScratch.buffer(&dataScratch.decoded,int(loc.logical),0)
	}
	// Owning a descriptor does not turn a serving read into a maintenance proof.
	checkBlocks:=h!=nil&&!h.ordinary165
	data, err := decodePackPayloadD(loc.codec, buf[packRecordHeaderSize:], loc.logical, sum, work, st.dictFor(loc.pack), checkBlocks)''')
f=f.replace('work, st.dictFor(loc.pack), h != nil)','work, st.dictFor(loc.pack), checkBlocks)')
s=s[:i]+f+s[j:]
i=s.index('type multipartReader struct {')
j=s.index('\n}',i)
s=s[:j]+'''
	handles packHandles'''+('''
	study165 uint32''' if mode=='paired' else '')+s[j:]
i=s.index('func (m *multipartReader) Read(')
j=s.index('\n// buildManifestV1FromRefs',i)
f=s[i:j]
assert f.count('data, err := m.s.casRead(sum)')==1
f=f.replace('data, err := m.s.casRead(sum)',('''partFetches102.Add(1)
		var data []byte
		if m.study165==0 {data,err=m.s.casRead(sum)}else{data,err=m.s.casReadH(sum,nil,&m.handles)}''' if mode=='paired' else '''data, err := m.s.casReadH(sum,nil,&m.handles)'''))
if mode=='paired':
 f=f.replace('for len(m.cur) == 0 {','partReads102.Add(1)\n\tfor len(m.cur) == 0 {',1)
s=s[:i]+f+s[j:]
old='var src io.Reader = &multipartReader{s: s, parts: parts}'
common='''reader:=&multipartReader{s:s,parts:parts}
		reader.handles.ordinary165=true
		defer reader.handles.close()
		var src io.Reader = reader'''
if mode=='paired':
 common=common.replace('reader.handles.ordinary165=true','''reader.handles.ordinary165=true
		reader.study165=partMode102.Load()
		if reader.study165>=2{
			limit:=128<<10
			if reader.study165==4{limit=256<<10}
			if reader.study165==5{limit=64<<10}
			reader.handles.data165=&packDataScratch165{limit:limit}
		}
		reader.handles.noKeep165=reader.study165==3''')
else:
 common=common.replace('reader.handles.ordinary165=true','''reader.handles.ordinary165=true
		scratch:=packDataScratch165{limit:cdcMaxChunkSize}
		reader.handles.data165=&scratch''')
edit(old,common)
edit('ing, err = s.ingestStream(src, false, opt)','ing, err = s.ingestStream(src, false, opt)\n\t\treader.handles.close()')
if mode=='paired':
 edit('func (m *multipartReader) Read(','var partMode102 atomic.Uint32\nvar partOpens102, partFetches102, partReads102 atomic.Int64\n\nfunc (m *multipartReader) Read(')
 edit('func openPackMode(path string, cached bool) (*packFile, error) {','func openPackMode(path string, cached bool) (*packFile, error) {\n\tpartOpens102.Add(1)')
sys.stdout.write(s)
