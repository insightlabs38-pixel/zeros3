from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace('TestLR307NativeRawHotSelective','TestLR310SignedHotRaw').replace('LR307_REVERSE','LR310_REVERSE').replace('LR307 family=','LR310 family=')
def edit(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
edit('[]string{"raw", "selective-cold", "selective-raw-hot"}','[]string{"raw", "selective-cold", "selective-raw-hot", "raw-alias"}')
edit('if m != "raw" {','if m != "raw" && m != "raw-alias" {')
edit('''					part, cPart := lr306Latency(t, s, requests, true)
					mustOK(t, s.Close())''','''					part, cPart := lr306Latency(t, s, requests, true)
					signedFull,signedRange,signedCPU := lr310SignedPair(t,s,requests)
					t.Logf("LR310 signed family=%s arm=%s requests=%d fullP95NS=%d rangeP95NS=%d verifiedCPU=%d exact=true",row.family,m,len(requests)*4,signedFull,signedRange,signedCPU)
					mustOK(t, s.Close())''')
Path(sys.argv[2]).write_text(s)
