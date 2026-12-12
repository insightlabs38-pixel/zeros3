"""Test-only private stored/decoded scratch for local DEFLATE deep checks."""
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
old="verifyScratch *[]byte"
assert s.count(old)==1
s=s.replace(old,old+"\n verifyDecoded []byte")
a=s.index("func (st *packState) readPackedRecord(")
z=s.index("// decodePackPayload turns",a)
v=s[a:z]
old="if h != nil && h.verifyScratch != nil && loc.codec == packCodecRaw {"
assert v.count(old)==1
v=v.replace(old,'''privateDeflate := ma1858Mode && h!=nil && h.verifyScratch!=nil && f.body==nil && loc.codec==packCodecDeflate
 if h != nil && h.verifyScratch != nil && (loc.codec == packCodecRaw || privateDeflate) {''')
old="data, err := decodePackPayloadD(loc.codec, buf[rh:], loc.logical, sum, nil, st.dictFor(loc.pack), maint)"
assert v.count(old)==1
v=v.replace(old,'''var dst []byte
 if privateDeflate{
  need:=int(loc.logical)
  if cap(h.verifyDecoded)<need{h.verifyDecoded=make([]byte,need)}
  dst=h.verifyDecoded[:need]
 }
 data, err := decodePackPayloadD(loc.codec, buf[rh:], loc.logical, sum, dst, st.dictFor(loc.pack), maint)''')
old="data, err = decodePackPayloadD(loc.codec, buf[rh:], loc.logical, sum, nil, st.dictFor(loc.pack), maint)"
assert v.count(old)==1
v=v.replace(old,old.replace("sum, nil","sum, dst"))
p.write_text(s[:a]+"var ma1858Mode bool\n\n"+v+s[z:])
