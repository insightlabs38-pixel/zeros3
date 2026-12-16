from pathlib import Path
import sys,re
p=Path(sys.argv[1]);s=p.read_text()
s=s.replace("TestMA4448RateLimitedRangeReplay","TestMA4458IntermediateReadAhead")
s=s.replace('{"low-rtt", 4 * time.Millisecond, 128 << 20},\n','')
s=s.replace('for round := range 2 {','for round := range 3 {').replace('for j := range 2 {','for j := range 3 {').replace('arm := (round + j) % 2','arm := (round + j) % 3')
s,n=re.subn(r"remoteAheadBytes = 0\s*if arm == 1 \{\s*remoteAheadBytes = 4 << 20\s*\}", "remoteAheadBytes = []int64{256<<10,1<<20,4<<20}[arm]", s)
assert n==1
s=s.replace('MA4448 link=%s round=%d arm=%d logical=', 'MA4458 link=%s round=%d ahead=%d logical=').replace('shape.label, round, arm, logical','shape.label, round, remoteAheadBytes, logical')
p.write_text(s)
