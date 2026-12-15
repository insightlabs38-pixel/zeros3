from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func (srv *Server) handleNativeStream('); j=s.index('\nfunc ',i+5); v=s[i:j]
x='var logical int64'
y='data, err := decodePackPayloadD(record.codec, payload, record.logical, record.sum, nil, nil, false)'
z='\t\tif _, err := batch.add(record.sum, data); err != nil {'
assert v.count(x)==v.count(y)==v.count(z)==1
v=v.replace(x,x+'\n\tvar decoded []byte')
v=v.replace(y,'data, err := decodePackPayloadD(record.codec, payload, record.logical, record.sum, decoded, nil, false)')
v=v.replace(z,'''		// add stages bytes synchronously. Only a successful DEFLATE
		// result owns decoded scratch; raw data aliases the wire buffer.
		if record.codec == packCodecDeflate {
			decoded = data
		}
'''+z)
b.write_text(s[:i]+v+s[j:])
