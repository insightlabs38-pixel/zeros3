from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
mode=sys.argv[3]
a=s.index('type packWindows struct {')
b=s.index('// readAt reads n bytes at off',a)
h=s[a:b]
k='start := off &^ (packWindowBytes - 1)'
assert h.count(k)==1
sizes={'forward128':'off','page128':'off &^ ((4 << 10) - 1)','hedge128':'max(0, off-(16 << 10))'}
if mode=="window64rev":
    h=h.replace("resident int", "resident int\n\tlastPath string\n\tlastOff int64", 1)
    h=h.replace("w.mu.Lock()\n\tif b := w.windowHit", "w.mu.Lock()\n\treverse := w.lastPath == path && off+4096 < w.lastOff\n\tw.lastPath, w.lastOff = path, off\n\tif b := w.windowHit", 1)
    h=h.replace(k, "start := off &^ ((64 << 10) - 1)\n\tif reverse { start = max(0, (off &^ ((16 << 10) - 1)) - (64 << 10)) }",1)
else:
    h=h.replace(k,"start := "+sizes[mode],1)
Path(sys.argv[2]).write_text(s[:a]+h+s[b:])
