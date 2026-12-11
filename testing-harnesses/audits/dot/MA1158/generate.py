from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'recovery-df6970/src/zeros3.go').read_text()
def one(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
one('func (c *chunkCache) get(sum *[32]byte) ([]byte, bool) {','''func (c *chunkCache) get(sum *[32]byte) ([]byte, bool) {
 return c.getForRead(sum,true)
}

// A prefetch probe may immediately serve a hit, but defers recording any
// miss to the request-local flight owner. The foreground can obtain that
// ownership before a scheduled worker even starts.
func (c *chunkCache) getForRead(sum *[32]byte, recordMiss bool) ([]byte, bool) {''')
one('if sh.misses.Add(1)+sh.hits.Load() >= sh.snapLooks.Load()+chunkAdaptEvery {','if recordMiss&&sh.misses.Add(1)+sh.hits.Load()>=sh.snapLooks.Load()+chunkAdaptEvery {')
a=s.index('func (c *authCtx) prefetchPieces(');b=s.index('\n}',a)+2
t=s[a:b]
for old,new in [
 ('c.cc.get(&p.SHA)','c.cc.getForRead(&p.SHA,false)'),
 ('c.readPieceSpanVia(p, lo, hi-lo, false)','c.readPieceSpan(p,lo,hi-lo)'),
 ('c.readPieceVia(p, false)','c.readPiece(p)')]:
 assert t.count(old)==1
 t=t.replace(old,new,1)
s=s[:a]+t+s[b:]
(p/'src/zeros3.go').write_text(s)
