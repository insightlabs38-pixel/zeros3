from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func scanSegmentFile(');j=s.index('// recoverSegments',i)
v=s[i:j]
x='seen := make(map[[32]byte]struct{}, len(sc.entries))\n\t\tfor i, e := range sc.entries {'
assert v.count(x)==1
v=v.replace(x,'''// A repeat can only be on a bit set by multiple verified digests.
        // Keep their full digests and preserve record order for truncation.
        seen := make(map[[32]byte]struct{}, min(len(sc.entries),2*set.hits))
        for i, e := range sc.entries {
            w,b:=set.slot(&e.sha)
            if set.again[w]&b==0{
                continue
            }''')
b.write_text(s[:i]+v+s[j:])
