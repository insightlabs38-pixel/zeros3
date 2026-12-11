from pathlib import Path
p=Path(__file__).resolve().parent;r=p.parent
s=(r/'ma1158/src/zeros3.go').read_text()
def change(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
change('''if recordMiss && sh.misses.Add(1)+sh.hits.Load() >= sh.snapLooks.Load()+chunkAdaptEvery {
			sh.adapt()
		}''','''if recordMiss {sh.noteReadMiss()}''')
tag='// repeat records a sighting of sum'
change(tag,'''// A prefetched flight that already probed the cache can account
// for its miss without taking the shard's lookup lock again.
func (c *chunkCache) notePrefetchMiss(sum *[32]byte) {
 if c.enabled(){c.shard(sum).noteReadMiss()}
}
func (sh *chunkCacheShard) noteReadMiss(){
 if sh.misses.Add(1)+sh.hits.Load()>=sh.snapLooks.Load()+chunkAdaptEvery{sh.adapt()}
}

'''+tag)
a=s.index('func (c *authCtx) prefetchPieces(')
b=s.index('\n}',a)+2
f=s[a:b]
for old,new in [('c.readPieceSpan(p, lo, hi-lo)','c.readPieceSpanVia(p,lo,hi-lo,false)'),('c.readPiece(p)','c.readPieceVia(p,false)')]:
 assert f.count(old)==1,old
 f=f.replace(old,new,1)
s=s[:a]+f+s[b:]
change('if probe {\n\t\tdata, shared = c.cc.get(&p.SHA)\n\t}', 'if probe {\n data,shared=c.cc.get(&p.SHA)\n }else{c.cc.notePrefetchMiss(&p.SHA)}')
a=s.index('func (c *authCtx) readPieceSpanVia(')
b=s.index('\n}',a)+2
f=s[a:b]
old='''if probe {
		if data, shared := c.cc.get(&p.SHA); shared && int64(len(data)) == p.Len {
			c.st.sharedHits.Add(1)
			return c.keepPiece(p, data, true), 0, nil
		}
	}'''
assert f.count(old)==1
f=f.replace(old,old+'else{c.cc.notePrefetchMiss(&p.SHA)}',1)
s=s[:a]+f+s[b:]
s=s.replace('// readPieceVia is readPiece; probe is false when the caller just found the piece absent from the store\n// chunk cache (a prefetch), so the cache does not count that miss twice.', '// readPieceVia is readPiece; a prefetch can account for its already observed\n// miss without reacquiring the shared-cache lookup lock.')
(p/'src/zeros3.go').write_text(s)
