from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
if '--add-on' not in sys.argv:
 subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/'ma2317'/'generate.py'),str(p)],check=True)
s=p.read_text()
a=s.index('func (s *Store) dumpReadCacheStats() {')
z=s.index('\n// manifestCacheBytes',a)
cur=s[a:z]
old='''		Manifest manifestCacheStats `json:"manifest"`
		Chunk    chunkCacheStats    `json:"chunk"`
	}{s.mcache.stats(), s.ccache.stats()})'''
new='''		Manifest manifestCacheStats `json:"manifest"`
		Chunk    chunkCacheStats    `json:"chunk"`
		Span     *spanCacheStats    `json:"verified_span,omitempty"`
	}{s.mcache.stats(), s.ccache.stats(), s.ccache.spanStats()})'''
assert cur.count(old)==1
s=s[:a]+cur.replace(old,new)+s[z:]
a=s.index('type chunkCacheStats struct {')
p.write_text(s[:a]+'''// spanCacheStats mirrors retained charged data, not memory allocator overhead.
type spanCacheStats struct { Entries, Bytes, Budget int64 }

func (c *chunkCache) spanStats() *spanCacheStats {
 if c==nil||c.spanBudget==0 { return nil }
 sh:=&c.spans
 sh.mu.RLock()
 st:=spanCacheStats{Entries:int64(len(sh.m)),Bytes:sh.bytes,Budget:c.spanBudget}
 sh.mu.RUnlock()
 return &st
}

'''+s[a:])
