from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/'ma2321'/'generate.py'),str(p)],check=True)
s=p.read_text()
def repl(old,new):
 global s
 assert s.count(old)==1,(old,s.count(old))
 s=s.replace(old,new)
repl('var ma2321Reservation atomic.Int64','var ma2321Reservation atomic.Int64\nvar ma2325Borrow atomic.Bool')
repl('ccache:    newChunkCache(decodedBudget-spanBudget),','ccache:    newChunkCache(decodedBudget-ma2325Fixed(spanBudget)),')
repl('s.ccache.spanBudget=spanBudget','s.ccache.spanBudget=spanBudget\n s.ccache.borrowSpans=spanBudget>0 && ma2325Borrow.Load()\n if s.ccache.borrowSpans {s.ccache.borrowed=new([chunkCacheShards]clockShard[[]byte])}')
repl('type chunkCache struct {\n spanBudget int64','type chunkCache struct {\n borrowSpans bool\n borrowed *[chunkCacheShards]clockShard[[]byte] // lock with the matching whole shard\n spanBudget int64')
a=s.index('func (c *chunkCache) offerAs(');z=s.index('\n// adapt closes one',a)
head,mid,tail=s[:a],s[a:z],s[z:]
old='e.tag, e.agen = tag, agen'
assert mid.count(old)==1
mid=mid.replace(old,old+'''
  if c.borrowSpans {
   b:=&c.borrowed[sum[0]&(chunkCacheShards-1)]
   if b.bytes>0 {sh.trimBorrowed(b,c.spanBudget/chunkCacheShards)}
  }''')
s=head+mid+tail
repl('func (m *manifestReader) getShortSpan(key [32]byte)[]byte{','''func (m *manifestReader) getShortSpan(key [32]byte) []byte {
 if m.cc.borrowSpans {
  sh:=m.cc.shard(&key)
  sh.mu.Lock()
  defer sh.mu.Unlock()
  if !m.shortSpanCurrent(){return nil}
  b:=&m.cc.borrowed[key[0]&(chunkCacheShards-1)]
  e:=b.getLocked(key)
  if e==nil{return nil}
  if e.expired(){b.removeLocked(e);return nil}
  return e.val
 }''')
repl('func (m *manifestReader) putShortSpan(key [32]byte,data []byte){','''func (m *manifestReader) putShortSpan(key [32]byte, data []byte) {
 if m.cc.borrowSpans {
  sh:=m.cc.shard(&key)
  sh.mu.Lock()
  defer sh.mu.Unlock()
  if !m.shortSpanCurrent(){return}
  b:=&m.cc.borrowed[key[0]&(chunkCacheShards-1)]
  budget:=min(m.cc.spanBudget/chunkCacheShards,sh.cap-sh.bytes)
  cost:=int64(len(data))+128
  if cost>budget{return}
  if b.m==nil{b.init(budget)}
  if b.getLocked(key)!=nil{return}
  b.cap=budget
  b.insertLocked(key,bytes.Clone(data),cost,b.gen)
  return
 }''')
repl('func (c *chunkCache) purgeSpans(){','''func (c *chunkCache) purgeSpans() {
 if c.borrowSpans {
  for i:=range c.shards {
   sh:=&c.shards[i]
   sh.mu.Lock()
   b:=&c.borrowed[i]
   if b.m!=nil{b.purgeLocked()}
   sh.mu.Unlock()
  }
  return
 }''')
repl('// adapt closes one feedback window', '''func ma2325Fixed(spanBudget int64)int64 {
 if ma2325Borrow.Load(){return 0}
 return spanBudget
}

// Whole decoded chunks always retain their incumbent capacity and policy.
// A span may consume only the currently unused part of its own shard; a
// successful whole admission evicts borrowed spans before unlocking.
func (sh *chunkCacheShard) trimBorrowed(b *clockShard[[]byte],maxBytes int64) {
 b.cap=min(maxBytes,sh.cap-sh.bytes)
 for b.bytes>b.cap && len(b.ring)>0 {
  if b.hand>=len(b.ring){b.hand=0}
  e:=b.ring[b.hand]
  if e.ref.Swap(false){b.hand++;continue}
  b.removeLocked(e)
 }
}

// adapt closes one feedback window''')
p.write_text(s)
