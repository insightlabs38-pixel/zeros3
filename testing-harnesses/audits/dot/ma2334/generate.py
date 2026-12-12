from pathlib import Path
import subprocess,sys,re
p=Path(sys.argv[1])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/'ma2325'/'generate.py'),str(p)],check=True)
s=p.read_text()
def repl(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
for name,typ in (('ma2318Enabled','Bool'),('ma2321Reservation','Int64'),('ma2325Borrow','Bool')):
 repl(f'var {name} atomic.{typ}\n','')
repl('ma2318Enabled.Load() && decodedBudget>=2<<20','decodedBudget>=2<<20')
repl('spanBudget=ma2321Reservation.Load()','spanBudget=256<<10')
repl('newChunkCache(decodedBudget-ma2325Fixed(spanBudget))','newChunkCache(decodedBudget)')
repl(' s.ccache.borrowSpans=spanBudget>0 && ma2325Borrow.Load()\n if s.ccache.borrowSpans {',' if spanBudget>0 {')
repl(' borrowSpans bool\n','')
repl(' spans clockShard[[]byte]\n','')
repl('if c.borrowSpans {','if c.borrowed!=nil {') if s.count('if c.borrowSpans {')==1 else None
a=s.index('func ma2325Fixed(')
z=s.index('// Whole decoded chunks always retain',a)
s=s[:a]+s[z:]
a=s.index('func (m *manifestReader) getShortSpan(')
z=s.index('func (m *manifestReader) span(',a)
s=s[:a]+'''func (m *manifestReader) getShortSpan(key [32]byte) []byte {
 c:=m.cc
 if c.borrowed==nil { return nil }
 sh:=c.shard(&key)
 sh.mu.Lock()
 defer sh.mu.Unlock()
 if !m.shortSpanCurrent(){return nil}
 b:=&c.borrowed[key[0]&(chunkCacheShards-1)]
 e:=b.getLocked(key)
 if e==nil{return nil}
 if e.expired(){b.removeLocked(e);return nil}
 return e.val
}
func (m *manifestReader) putShortSpan(key [32]byte, data []byte) {
 c:=m.cc
 if c.borrowed==nil{return}
 sh:=c.shard(&key)
 sh.mu.Lock()
 defer sh.mu.Unlock()
 if !m.shortSpanCurrent(){return}
 b:=&c.borrowed[key[0]&(chunkCacheShards-1)]
 budget:=min(c.spanBudget/chunkCacheShards,sh.cap-sh.bytes)
 cost:=int64(len(data))+128
 if cost>budget{return}
 if b.m==nil{b.init(budget)}
 if b.getLocked(key)!=nil{return}
 b.cap=budget
 b.insertLocked(key,bytes.Clone(data),cost,b.gen)
}
func (c *chunkCache) purgeSpans() {
 if c.borrowed==nil{return}
 for i:=range c.shards{
  sh:=&c.shards[i]
  sh.mu.Lock()
  b:=&c.borrowed[i]
  if b.m!=nil{b.purgeLocked()}
  sh.mu.Unlock()
 }
}

'''+s[z:]
repl('if c.borrowSpans {','if c.borrowed!=nil {') if s.count('if c.borrowSpans {') else None
assert not re.search(r'ma23(?:17|18|21|25)|\.cc.spans|borrowSpans',s)
p.write_text(s)
