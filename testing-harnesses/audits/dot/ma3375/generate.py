"""Clean direct-dispatch repeated-prefix CDC candidate, no instrumentation."""
from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parents[1]
s=a.read_text()
i=s.index("func cdcCut(")
j=s.index("// cdcScan rolls",i)
repeat=s[i:j].replace("func cdcCut(","func cdcCutRepeated(").replace("cdcScan(","cdcScanRepeatedLowMask(")
assert repeat.count("cdcScanRepeatedLowMask(")==2
source=(root/"lr900/skip.go").read_text()
i=source.index("func prefixGate(")
j=source.index("\nfunc eachKiB",i)
prefix=source[i:j].replace("prefixGate","cdcScanRepeatedLowMask",1)
f=s.index("func (s *Store) ingestPipelinedTo(")
g=s.index("\nfunc ",f+1)
p=s[f:g]
q='''		b.cuts = b.cuts[:0]
		off := 0'''
assert p.count(q)==1
p=p.replace(q,'''		b.cuts = b.cuts[:0]
		repeated := cdcTryRepeatedBuffer(b.buf[:filled])
		off := 0''')
q="if n, scan, hash = cdcCut(d, scan, hash); n == 0 {"
assert p.count(q)==1
p=p.replace(q,'''if repeated {
                n,scan,hash=cdcCutRepeated(d,scan,hash)
            } else {
                n,scan,hash=cdcCut(d,scan,hash)
            }
            if n==0 {''')
s=s[:f]+p+s[g:]
s+="\n"+repeat+prefix+'''
// cdcTryRepeatedBuffer admits the same four-of-eight control used in the
// signed native holdouts. Each scan still verifies its own repeated prefix.
func cdcTryRepeatedBuffer(p []byte)bool{
    if len(p)<64<<10{return false}
    hits:=0
    step:=len(p)/8
    for i:=range 8{
        at:=i*step
        q:=p[at:at+16]
        w:=uint64(q[0])*0x0101010101010101
        if binary.LittleEndian.Uint64(q[:8])==w&&binary.LittleEndian.Uint64(q[8:])==w{
            hits++
            if hits>=4{return true}
        }
    }
    return false
}
'''
b.write_text(s)
