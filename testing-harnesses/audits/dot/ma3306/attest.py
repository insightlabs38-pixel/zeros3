from pathlib import Path
import hashlib,re

a=Path("ma3259/upstream/zeros3.go").read_bytes()
b=Path("ma3306/upstream/zeros3.go").read_bytes()
names=[
    r"cdcScan\(",r"\(s \*Store\) maintBegin\(",
    r"\(s \*Store\) Verify\(",r"\(m \*manifestReader\) prefetchRemote\(",
    r"\(s \*Store\) reachabilityScanOpts\(",
    r"\(s \*Store\) ingestStream\(",
    r"encodeSnapshotDescriptor\(",r"planReplication\(",
]
for name in names:
    vals=[]
    for s in [a,b]:
        r=re.search(rb"^func "+name.encode(),s,re.M)
        assert r
        end=s.find(b"\nfunc ",r.end())
        assert end>r.end()
        vals.append(hashlib.sha256(s[r.start():end]).hexdigest())
    print("same" if vals[0]==vals[1] else "changed",name,*vals)
