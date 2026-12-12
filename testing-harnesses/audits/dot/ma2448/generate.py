from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) ListMultipartUploads(');b=s.index('// multipartETag',a)
x=s[a:b]
v='\ts.mu.Lock()\n\tif _, ok := s.buckets[bucket]; !ok {'
assert x.count(v)==1
x=x.replace(v,'\ts.mu.Lock()\n\tma2448Begin:=time.Now()\n\tif _, ok := s.buckets[bucket]; !ok {')
v='\ts.mu.Unlock()\n\tif ma2444GroupMode.Load()'
assert x.count(v)==1
x=x.replace(v,'\tma2448Hold.Store(time.Since(ma2448Begin).Nanoseconds())\n\ts.mu.Unlock()\n\tif ma2444GroupMode.Load()')
p.write_text(s[:a]+'var ma2448Hold atomic.Int64\n\n'+x+s[b:])
