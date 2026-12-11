"""Clean the two qualified experimental knobs out of the MA1644 source."""
from pathlib import Path
import re,subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,'ma1644/generate.py',str(p)],check=True)
s=p.read_text()
s=s.replace('var ma1644Experiment int\n\n','')
a=s.index('\t\t\tvar got []byte\n\t\t\tif ma1644Experiment')
b=s.index('\n\t\t\tif _, err := f.ReadAt(got, u.off);',a)
s=s[:a]+'''			compare=slices.Grow(compare[:0],len(u.frames))[:len(u.frames)]
			got:=compare'''+s[b:]
s=s.replace('if ma1644Experiment&2!=0 && verifier==nil {','if verifier==nil {')
assert 'ma1644Experiment' not in s
s=s.replace('func decodeTxnUnitMAC(','''// decodeTxnUnitMAC may reuse a verifier keyed for the current segment read.
// Reset starts the same HMAC for each independent record.
func decodeTxnUnitMAC(''')
p.write_text(s)
