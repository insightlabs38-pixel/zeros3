from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,"ma1671/generate.py",str(p)],check=True)
s=p.read_text()
o='listRecordScratch *[]byte'
assert s.count(o)==1
s=s.replace(o,o+'\n\tlistDecodeScratch *[]byte')
a=s.index('func (st *packState) readPackedRecord(');b=s.index('// decodePackPayload turns',a)
q=s[a:b]
o='''	data, err := decodePackPayloadD(loc.codec, buf[rh:], loc.logical, sum, nil, st.dictFor(loc.pack), maint)'''
assert q.count(o)==1
q=q.replace(o,'''	var out []byte
	if h!=nil && h.listDecodeScratch!=nil && loc.logical<=64<<10 && (loc.codec==packCodecDeflate || loc.codec==packCodecPreset || isBlockedCodec(loc.codec)){
		p:=h.listDecodeScratch
		n:=int(loc.logical)
		if cap(*p)<n{*p=make([]byte,min(64<<10,max(n,2*cap(*p))))}
		out=(*p)[:n]
	}
	data, err := decodePackPayloadD(loc.codec, buf[rh:], loc.logical, sum, out, st.dictFor(loc.pack), maint)''')
q=q.replace('data, err = decodePackPayloadD(loc.codec, buf[rh:], loc.logical, sum, nil, st.dictFor(loc.pack), maint)','data, err = decodePackPayloadD(loc.codec, buf[rh:], loc.logical, sum, out, st.dictFor(loc.pack), maint)')
s=s[:a]+q+s[b:]
o='var ma1671Scratch bool'
assert s.count(o)==1
s=s.replace(o,o+'\nvar ma1679DecodeScratch bool')
o='if ma1671Scratch && len(page.contents)>=16{h.listRecordScratch=&scratch}'
assert s.count(o)==1
s=s.replace(o,o+'\n\tvar decoded []byte\n\tif ma1679DecodeScratch && len(page.contents)>=16{h.listDecodeScratch=&decoded}')
p.write_text(s)
