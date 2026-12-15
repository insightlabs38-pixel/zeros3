from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
lo=s.index('func repGitRebuildSeq(')
hi=s.index('const maxGitTable',lo)
p=s[lo:hi]
def once(x,y):
 global p
 assert p.count(x)==1,x
 p=p.replace(x,y)
once('pi := 0','pi := 0\n\tvar hdrScratch [32]byte\n\tvar ofsScratch [10]byte')
once('baseEnc = repGTencodeOfs(nil, uint64(off-offs[i-d]))','''if ma3804Mode&2 != 0 {
  baseEnc = repGTencodeOfs(ofsScratch[:0], uint64(off-offs[i-d]))
 } else {baseEnc = repGTencodeOfs(nil, uint64(off-offs[i-d]))}''')
once('baseEnc = append([]byte(nil), m.take(a.Size())...)','''if ma3804Mode&2 != 0 {
  baseEnc = m.take(a.Size())
 } else {baseEnc = append([]byte(nil), m.take(a.Size())...)}''')
once('z = append(z, b...)','''if ma3804Mode&1 != 0 && nz == 1 {z=b} else {z = append(z, b...)}''')
once('eh := repGTencodeEntryHeader(nil, kind, size)','''var eh []byte
 if ma3804Mode&2 != 0 {eh = repGTencodeEntryHeader(hdrScratch[:0], kind, size)
 } else {eh = repGTencodeEntryHeader(nil, kind, size)}''')
b.write_text(s[:lo]+p+s[hi:])
