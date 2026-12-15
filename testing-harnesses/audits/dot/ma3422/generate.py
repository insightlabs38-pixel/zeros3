from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func scanSegmentFile(')
j=s.index('// recoverSegments',i)
q=s[i:j]
x='seen := make(map[[32]byte]struct{}, len(sc.entries))\n\t\tfor i, e := range sc.entries {'
assert q.count(x)==1
q=q.replace(x,'''narrow := ma3422Narrow.Load()
        n := len(sc.entries)
        if narrow {n=min(n,2*set.hits)}
        seen := make(map[[32]byte]struct{}, n)
        for i, e := range sc.entries {
            if narrow {
                w,b:=set.slot(&e.sha)
                if set.again[w]&b==0 {continue}
            }''')
b.write_text(s[:i]+'var ma3422Narrow atomic.Bool\n\n'+q+s[j:])
