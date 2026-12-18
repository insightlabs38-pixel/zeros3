from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
a=s.index('func restoreHas('); b=s.index('// restoreLocal turns',a)
v=s[a:b]
old='if copySparseScratch(nil, f, l.size, h, scratch) != nil {'
h='h'
if old not in v:
 h='*h'; old='if copySparseScratch(nil, f, l.size, *h, scratch) != nil {'
assert v.count(old)==1
v=v.replace(old, '''if l.size > 0 && l.size <= 4<<10 {
        size := int(l.size)
        if len(*scratch) < size {
            *scratch = make([]byte, max(size,min(1<<20,len(*scratch)*2)))
        }
        buf := (*scratch)[:size]
        n, _ := f.ReadAt(buf, 0)
        if n != size { return false }
        ('''+h+''').Write(buf)
    } else '''+old)
p.write_text(s[:a]+v+s[b:])
