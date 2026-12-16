from pathlib import Path
import sys,re
p=Path(sys.argv[1]);s=p.read_text()
s=s.replace("TestMA4448RateLimitedRangeReplay","TestMA4460AdaptiveReadAheadFloor").replace("remoteAdaptive = false","remoteAdaptive = true")
s,n=re.subn(r"remoteAheadBytes = 0\s*if arm == 1 \{\s*remoteAheadBytes = 4 << 20\s*\}", "remoteAheadBytes = []int64{1<<20,4<<20}[arm]", s)
assert n==1
s=s.replace('MA4448 link=%s round=%d arm=%d logical=', 'MA4460 link=%s round=%d floor=%d logical=').replace('shape.label, round, arm, logical','shape.label, round, remoteAheadBytes, logical')
s=s.replace('hits=%d wall_ns=%d", shape.label','hits=%d wall_ns=%d estimate_rtt_ms=%.3f estimate_MBps=%.3f", shape.label').replace('x.PageHits, elapsed)', 'x.PageHits, elapsed, x.LinkRTTms, x.LinkMBps)')
p.write_text(s)
