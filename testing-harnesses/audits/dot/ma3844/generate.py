from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
subprocess.run([sys.executable,"ma3784/generate.py",str(a),str(b)],check=True)
s=b.read_text()
x='\tcacheBudget int64 // decoded-object cache bytes; 0 disables (never required for correctness)'
assert s.count(x)==1
s=s.replace(x,x+'\n\tma3844DecodedEnabled atomic.Bool')
lo=s.index('func (s *Store) SetAuthorityCache(')
hi=s.index('func (s *Store) authCacheGet(',lo)
p=s[lo:hi]
x='\ts.auth.cache, s.auth.cacheOrder, s.auth.cacheBytes = nil, nil, 0'
assert p.count(x)==1
p=p.replace(x,x+'\n\ts.auth.ma3844DecodedEnabled.Store(bytes > 0)')
s=s[:lo]+p+s[hi:]
lo=s.index('func (b *authRepBody) readSeek(')
hi=s.index('func (b *authRepBody) ReadAt(',lo)
p=s[lo:hi]
x='if ma3784Range && (call.Rep.Kind==repKindCAR || call.Rep.Kind==repKindConcat) {'
assert p.count(x)==1
p=p.replace(x,'''if ma3844Mode!=0 && (call.Rep.Kind==repKindCAR || call.Rep.Kind==repKindConcat) {
        if ma3844Mode>=2 && !b.c.structuredRange {
            b.noSeek=true
            return 0,false,nil
        }
        if ma3844Mode==3 && b.c.s.auth.ma3844DecodedEnabled.Load() {
            a:=&b.c.s.auth
            a.cacheMu.Lock()
            cached:=a.cache["obj:"+hex.EncodeToString(b.rec.SHA[:])]
            a.cacheMu.Unlock()
            if int64(len(cached))==b.rec.Size && cached!=nil {
               a.cacheHits.Add(1)
               b.data=cached
               return 0,false,nil
            }
        }
''')
assert 'ma3784Range' not in p
b.write_text(s[:lo]+p+s[hi:])
