from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace("MA2318CleanEqualBudgetSpans","MA2330SignedSidecarLayouts").replace("MA2318 row","MA2330 row")
def repl(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
repl('defer ma2318Enabled.Store(false)','defer ma2328Layout.Store(0)')
repl('for arm := range 3 {','for arm := range 4 {')
repl('mode := (rep + arm) % 3','mode := (rep + arm) % 4')
a=s.index('budget := int64(0)');z=s.index('for _, totalBudget',a)
s=s[:a]+'ma2328Layout.Store(uint32(mode))\n\n'+s[z:]
repl('[]int64{2 << 20, 8 << 20}','[]int64{8 << 20}')
repl('[]int{100}','[]int{1000}')
repl('[]string{"4k", "rotated-4k", "bursty"}','[]string{"4k","rotated-4k","whole"}')
a=s.index('if ma2318SpanBytes(ss)');z=s.index('ma2318Purge(ss)',a)
s=s[:a]+s[z:]
repl('pending_at_end=%d slice_cache_bytes=%d cpu','pending_at_end=%d index_slots=%d cpu')
repl('tarPath,rep,mode,budget,totalBudget', 'tarPath,rep,mode,0,totalBudget')
repl('pendingAtEnd,ma2318SpanBytes(ss),cpu','pendingAtEnd,ma2330LayoutCheck(t,mode),cpu')
repl('"path/filepath"','"path/filepath"\n "runtime"')
repl("start, cpu := time.Now(), df72CPU()", "var m0,m1 runtime.MemStats\n runtime.ReadMemStats(&m0)\n start, cpu := time.Now(), df72CPU()")
repl("cpu, wall := df72CPU()-cpu, time.Since(start)", "cpu, wall := df72CPU()-cpu, time.Since(start)\n runtime.ReadMemStats(&m1)")
repl('index_slots=%d cpu=%d','index_slots=%d alloc=%d allocs=%d cpu=%d')
repl('pendingAtEnd,ma2330LayoutCheck(t,mode),cpu','pendingAtEnd,idxSlots,m1.TotalAlloc-m0.TotalAlloc,m1.Mallocs-m0.Mallocs,cpu')
repl('t.Logf("MA2330 row','idxSlots:=ma2330LayoutCheck(t,mode)\n if !warm && kind!="whole" && idxSlots==0 { t.Fatal("cold span never used a read index") }\n t.Logf("MA2330 row')
a=s.index('func ma2318SpanBytes(')
s=s[:a]+'''
func ma2330LayoutCheck(t *testing.T, mode int) int {
 c:=&remoteReadIndexes
 c.Lock();defer c.Unlock()
 var slots int
 for _,ri:=range c.m{
  if (ri.raw!=nil)!=(mode==1||mode==3) || (ri.offsets!=nil)!=(mode==3) { t.Fatal("a trace reused the wrong sidecar layout", mode) }
  slots+=max(len(ri.starts)-1,len(ri.entries))
 }
 return slots
}
'''
Path(sys.argv[2]).write_text(s)
