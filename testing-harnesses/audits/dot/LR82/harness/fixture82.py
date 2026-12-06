from pathlib import Path
import sys
root=Path(sys.argv[1]); dirs=Path(sys.argv[2])
for f in root.glob('*_test.go'):
 s=f.read_text()
 if 'func TestDF23BenchDiskCache(' not in s:continue
 a=s.index('func TestDF23BenchDiskCache(')
 x=s[a:]
 old='remoteCacheBytes, remoteDiskCacheBytes = 64<<20, 0'
 assert x.count(old)==1
 x=x.replace(old,'remoteCacheBytes, remoteDiskCacheBytes = 1<<20, 0')
 q=dirs/f.name
 q.unlink()
 q.write_text(s[:a]+x)
 break
else:raise AssertionError('native source not found')
q=Path(sys.argv[3]);s=q.read_text().replace('TestLR80Native','TestLR82AuthenticTrace')
s=s.replace('seg, disk := smallObjectSegments, remoteDiskCacheBytes','seg, disk, mem := smallObjectSegments, remoteDiskCacheBytes, remoteCacheBytes')
s=s.replace('smallObjectSegments, remoteDiskCacheBytes = false, 0','smallObjectSegments, remoteDiskCacheBytes, remoteCacheBytes = false, 64<<20, 1<<20')
s=s.replace('smallObjectSegments, remoteDiskCacheBytes = seg, disk','smallObjectSegments, remoteDiskCacheBytes, remoteCacheBytes = seg, disk, mem')
a=s.index('\tlr80Hook =')
b=s.index('\trng :=',a)
s=s[:a]+s[b:]
s=s.replace('r := newDF22Remote(t)', 'r := newDF22Remote(t)\n remoteDiskCacheBytes = 64<<20')
(dirs/'actual82_test.go').write_text(s)
