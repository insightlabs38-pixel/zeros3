from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace("MA2317VerifiedSpanLifecycle","MA2334BorrowedSpanLifecycle")
def repl(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
repl('s.ccache.budget+s.ccache.spanBudget!=2<<20','s.ccache.budget!=2<<20')
repl('if s.ccache.spans.bytes!=0','if ma2334Charged(t,s.ccache)!=0')
a=s.index(' sh:=&s.ccache.spans');z=s.index(' s.purgeReadCaches()',a)
s=s[:a]+''' if ma2334Charged(t,s.ccache)==0{t.Fatal("no real verified ranges cached")}
 var key [32]byte
 var tag [32]byte
 var found bool
 for i:=range s.ccache.shards{
  sh:=&s.ccache.shards[i]
  sh.mu.Lock()
  for k,e:=range s.ccache.borrowed[i].m{
   key,tag,found=k,e.tag,true
   e.born=cacheNow()-int64(cacheRevalidateAfter)-1
   break
  }
  sh.mu.Unlock()
  if found{break}
 }
 if !found{t.Fatal("no entry to age")}
 m:=&manifestReader{s:s,cc:s.ccache,m:&servedManifest{sha:tag},epoch:s.ccache.epoch.Load(),agen:s.auth.gen.Load()}
 if got:=m.getShortSpan(key);got!=nil{t.Fatal("expired exact slice still served")}
'''+s[z:]
s=s.replace(' sh.mu.Lock()\n if sh.bytes',' if ma2334Charged(t,s.ccache)')
s=s.replace('",sh.bytes)}\n sh.mu.Unlock()','")}')
assert '.spans' not in s and 'sh.bytes' not in s
repl('t.Fatal("post-purge real reads did not refill spans")}\n sh.mu.Unlock()', 't.Fatal("post-purge real reads did not refill spans")}')
s+=r'''
func ma2334Charged(t *testing.T,c *chunkCache)int64{
 if c.borrowed==nil{return 0}
 var n int64
 for i:=range c.shards{
  sh:=&c.shards[i];sh.mu.RLock()
  charged,whole,cap:=c.borrowed[i].bytes,sh.bytes,sh.cap
  sh.mu.RUnlock()
  if charged+whole>cap||charged>c.spanBudget/chunkCacheShards{t.Fatal("shard budget exceeded",i,charged,whole,cap)}
  n+=charged
 }
 return n
}
func TestMA2334WholePriority(t *testing.T){
 s:=new(Store)
 c:=newChunkCache(2<<20)
 c.spanBudget=256<<10
 c.borrowed=new([chunkCacheShards]clockShard[[]byte])
 m:=&manifestReader{s:s,cc:c,m:&servedManifest{},epoch:c.epoch.Load(),agen:s.auth.gen.Load()}
 data:=bytes.Repeat([]byte{17},4096)
 var key,sum [32]byte
 key[1]=1;sum[1]=2
 m.putShortSpan(key,data)
 if ma2334Charged(t,c)==0||!bytes.Equal(m.getShortSpan(key),data){t.Fatal("borrowed data not available")}
 whole:=bytes.Repeat([]byte{29},126<<10)
 c.offer(&sum,whole,m.epoch);c.offer(&sum,whole,m.epoch)
 if got,ok:=c.get(&sum);!ok||!bytes.Equal(got,whole){t.Fatal("whole priority not preserved")}
 if ma2334Charged(t,c)!=0||m.getShortSpan(key)!=nil{t.Fatal("borrowed charge was not reclaimed")}
 c.purge()
 m.putShortSpan(key,data)
 if m.getShortSpan(key)!=nil{t.Fatal("pre-purge reader reused span")}
}
'''
Path(sys.argv[2]).write_text(s)
