from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace('MA2321ReservationSweep','MA2325BorrowedRangeSweep').replace('MA2321 row','MA2325 row').replace('MA2321 chunk','MA2325 chunk')
def repl(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
repl('case 4: budget=64<<10','case 4: budget=256<<10')
repl('ma2321Reservation.Store(budget)','ma2321Reservation.Store(budget)\n                            ma2325Borrow.Store(mode==4)')
repl('ss.ccache.budget+ss.ccache.spanBudget != totalBudget','ss.ccache.budget+ma2325Fixed(ss.ccache.spanBudget) != totalBudget')
repl('func ma2318SpanBytes(s *Store)int64{','''func ma2318SpanBytes(s *Store)int64{
 if s.ccache.borrowSpans{
  var total int64
  for i:=range s.ccache.shards {
   sh:=&s.ccache.shards[i]
   sh.mu.RLock()
   n,whole,cap:=s.ccache.borrowed[i].bytes,sh.bytes,sh.cap
   sh.mu.RUnlock()
   if n+whole>cap || n>s.ccache.spanBudget/chunkCacheShards{panic("shared shard exceeded charged budget")}
   total+=n
  }
  return total
 }''')
Path(sys.argv[2]).write_text(s)
with Path(sys.argv[2]).open("a") as f:
 f.write(r'''
func TestMA2325BorrowingPreservesWholePriority(t *testing.T) {
    c:=newChunkCache(2<<20)
    c.spanBudget=256<<10
    c.borrowSpans=true
    c.borrowed=new([chunkCacheShards]clockShard[[]byte])
    s:=new(Store)
    m:=&manifestReader{s:s,cc:c,m:&servedManifest{},epoch:c.epoch.Load(),agen:s.auth.gen.Load()}
    v:=bytes.Repeat([]byte{123},4096)
    var keys [3][32]byte
    for i:=range keys{
        k:=&keys[i]
        k[1]=byte(i+1)
        m.putShortSpan(*k,v)
        if !bytes.Equal(m.getShortSpan(*k),v){t.Fatal("idle shard did not retain verified span")}
    }
    if b:=c.borrowed[0].bytes;b!=3*(4096+128){t.Fatal("wrong span byte charge",b)}
    var sum [32]byte
    sum[1]=21
    full:=bytes.Repeat([]byte{88},126<<10)
    c.offer(&sum,full,m.epoch)
    c.offer(&sum,full,m.epoch)
    if out,ok:=c.get(&sum);!ok||!bytes.Equal(out,full){t.Fatal("borrow displaced full entry")}
    for _,k:=range keys{
        if m.getShortSpan(k)!=nil{t.Fatal("span survived shard capacity reclamation")}
        m.putShortSpan(k,v)
        if m.getShortSpan(k)!=nil{t.Fatal("span exceeded remainder")}
    }
    c.purge()
    m.putShortSpan(keys[0],v)
    if m.getShortSpan(keys[0])!=nil{t.Fatal("stale reader reinserted rented space after purge")}
    fresh:=&manifestReader{s:s,cc:c,m:m.m,epoch:c.epoch.Load(),agen:s.auth.gen.Load()}
    fresh.putShortSpan(keys[0],v)
    if m.getShortSpan(keys[0])!=nil||!bytes.Equal(fresh.getShortSpan(keys[0]),v){t.Fatal("read epoch changed")}
}
''')
