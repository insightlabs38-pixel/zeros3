from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
a=s.index('func newPackCompressor() *packCompressor {')
b=s.index('\n\n// encode returns',a)
s=s[:a]+'''func newPackCompressor() *packCompressor {
 return &packCompressor{}
}'''+s[b:]
needle='\tc.fw.Reset(&c.out)'
assert s.count(needle)==1
s=s.replace(needle,''' // Preset and small-record coding do not need the independent writer.
 if c.fw == nil {
  fw, err := flate.NewWriter(io.Discard, packDeflateLevel)
  if err != nil {
   panic(err)
  }
  c.fw = fw
 }
'''+needle)
p.write_text(s)
