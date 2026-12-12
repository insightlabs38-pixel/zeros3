from pathlib import Path
import subprocess,sys
d=Path(sys.argv[2])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/'ma2339'/'generate-test.py'),sys.argv[1],str(d)],check=True)
s=d.read_text().replace('MA2339ResidentIndexConcurrency','MA2343MetadataBorrowInteraction').replace('MA2339 row','MA2343 row')
def repl(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
repl('for arm := range 4 {','for arm := range 5 {')
repl('mode := (rep + arm) % 4','mode := (rep + arm) % 5')
repl('ma2331Ordering.Store(uint32(mode))','''idxOn:=mode==1||mode==4
 borrowOn:=mode==3||mode==4
 ma2337Enable.Store(borrowOn)
 if idxOn{ma2331Ordering.Store(3);ma2328Layout.Store(3)}else{ma2331Ordering.Store(0);ma2328Layout.Store(0)}''')
repl('defer func(){ma2331Ordering.Store(0);','defer func(){ma2337Enable.Store(false);ma2328Layout.Store(0);ma2331Ordering.Store(0);')
repl('wantCode := http.StatusOK','wantCode := http.StatusOK\n wantRange:=""')
repl('req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", a, a+4095))','req.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",a,a+4095))\n wantRange=fmt.Sprintf("bytes %d-%d/%d",a,a+4095,len(want))')
repl('resp.StatusCode != wantCode || !bytes.Equal','resp.StatusCode != wantCode || resp.Header.Get("Content-Range")!=wantRange || !bytes.Equal')
repl('index_hits=%d alloc=','index_hits=%d span_bytes=%d alloc=')
repl('idxSlots,resident,indexHits,m1.TotalAlloc','idxSlots,resident,indexHits,ma2343SpanCharge(t,ss.ccache),m1.TotalAlloc')
s+=r'''
func ma2343SpanCharge(t *testing.T,c *chunkCache)int64{
 if c.borrowed==nil{return 0}
 var total int64
 for i:=range c.shards{
  sh:=&c.shards[i]
  sh.mu.RLock()
  used,avail:=c.borrowed[i].bytes,sh.cap-sh.bytes
  sh.mu.RUnlock()
  if used>avail||used>c.spanBudget/chunkCacheShards{t.Fatal("borrow exceeded capacity")}
  total+=used
 }
 return total
}
'''
d.write_text(s)
