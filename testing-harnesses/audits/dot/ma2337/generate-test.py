from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace('MA2327RangePhaseShift','MA2337CleanBorrowPhaseShift').replace('MA2327 row','MA2337 row').replace('MA2327 chunk','MA2337 chunk')
def repl(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
repl('defer ma2318Enabled.Store(false)','defer ma2337Enable.Store(false)')
repl('for arm := range 5 {','for arm := range 3 {')
repl('mode := (rep*2 + arm) % 5','mode := (rep + arm) % 3')
a=s.index('budget := int64(0)');z=s.index('for _, totalBudget',a)
s=s[:a]+'''budget:=int64(0)
                            if mode==1 {budget=256<<10}
                            ma2337Enable.Store(mode==1)

                            '''+s[z:]
repl('ss.ccache.budget+ma2325Fixed(ss.ccache.spanBudget) != totalBudget','ss.ccache.budget != totalBudget')
a=s.index('func ma2318SpanBytes(')
s=s[:a]+'''func ma2318SpanBytes(s *Store)int64 {
 if s.ccache.borrowed==nil{return 0}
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
}
'''
Path(sys.argv[2]).write_text(s)
