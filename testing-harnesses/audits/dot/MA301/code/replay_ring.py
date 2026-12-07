"""Count when a recently SHA-verified source span could avoid reparsing its hex.

The logs describe byte ranges only, not identities. The model credits a hit
only where native multipartSpans already reported that exact range reusable.
No plan may treat the mere presence of bytes at a different offset as proof.
"""
from pathlib import Path
from collections import defaultdict, deque
import sys

cases = defaultdict(list)
for line in Path(sys.argv[1]).read_text().splitlines():
    if line.startswith("TRACE301 "):
        _, family, shape, source, off, n, verified = line.split()
        cases[int(family),int(shape)].append((source=="true", int(off), int(n), verified=="true"))

print("family\tshape\tring_entries\tqueries\tnative_exact_matches\tring_exact_matches\trecent_source_bytes")
for (f,s),events in sorted(cases.items()):
    for count in (1,2,4,8,16,32,64,128):
        d=deque(maxlen=count)
        req=known=covered=lead=0
        for is_source,off,n,verified in events:
            if is_source:
                assert verified
                d.append((off,n))
            else:
                req+=1
                if verified:
                    known+=1
                    if (off,n) in d:
                        covered+=1
                lead=max(lead,sum(v for _,v in d))
        print(f,s,count,req,known,covered,lead,sep="\t")
