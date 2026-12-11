from pathlib import Path
import subprocess, sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,"ma1680/generate.py",str(p)],check=True)
s=p.read_text()
o='listRecordScratch *[]byte'
assert s.count(o)==1
s=s.replace(o,o+'\n\tlistDecodeScratch *[]byte')
a=s.index('func (st *packState) readPackedRecord(');b=s.index('// decodePackPayload turns',a)
q=s[a:b]
o='data, err := decodePackPayloadD(loc.codec, buf[rh:], loc.logical, sum, nil, st.dictFor(loc.pack), maint)'
assert q.count(o)==1
n='''var decoded []byte
	if h != nil && h.listDecodeScratch != nil && loc.logical <= listRecordScratchMax &&
		(loc.codec == packCodecDeflate || loc.codec == packCodecPreset || isBlockedCodec(loc.codec)) {
		// Do not alias the stored record: refetch verifies into the same two
		// separate request buffers if a read has to be retried.
		decoded = takeListRecordScratch(h.listDecodeScratch,int(loc.logical))
	}
	data, err := decodePackPayloadD(loc.codec, buf[rh:], loc.logical, sum, decoded, st.dictFor(loc.pack), maint)'''
q=q.replace(o,n)
q=q.replace('data, err = decodePackPayloadD(loc.codec, buf[rh:], loc.logical, sum, nil,','data, err = decodePackPayloadD(loc.codec, buf[rh:], loc.logical, sum, decoded,')
s=s[:a]+q+s[b:]
o='''	var scratch []byte
	if len(page.contents)>=16{h.listRecordScratch=&scratch}'''
assert s.count(o)==1
s=s.replace(o,'''	var scratch, decoded []byte
	if len(page.contents)>=16 {
		h.listRecordScratch=&scratch
		h.listDecodeScratch=&decoded
	}''')
p.write_text(s)
