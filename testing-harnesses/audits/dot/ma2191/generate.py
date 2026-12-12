from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (b *remoteBody) readIndex('); b=s.index('// spanReadable reports',a);q=s[a:b]
old='mode:=ma2189Mode.Load()'
assert q.count(old)==1
q=q.replace(old,'''mode:=ma2189Mode.Load()
        switch {
        case n>0 && c.order[n-1]==k:
            ma2191MRU.Add(1)
        case n>1 && c.order[n-2]==k:
            ma2191Near.Add(1)
        default:
            ma2191Other.Add(1)
        }''')
p.write_text(s[:a]+q+s[b:]+'\nvar ma2191MRU,ma2191Near,ma2191Other atomic.Int64\n')
