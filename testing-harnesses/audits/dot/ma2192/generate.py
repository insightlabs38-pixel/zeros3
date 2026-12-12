from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (b *remoteBody) readIndex(');b=s.index('// spanReadable reports',a);q=s[a:b]
old='c.m[k], c.order, c.used = ri, append(c.order, k), c.used+ri.bytes'
assert q.count(old)==1
q=q.replace(old,'''ma2192Parsed.Add(1)
    if ma2192Charge.Load() {
        word:=bits.UintSize/8
        ri.bytes+=int64(cap(ri.entries)*(8+4*word)+cap(ri.starts)*4+cap(ri.search)*8)
    }
    '''+old)
p.write_text(s[:a]+q+s[b:]+'\nvar ma2192Charge atomic.Bool\nvar ma2192Parsed atomic.Int64\n')
