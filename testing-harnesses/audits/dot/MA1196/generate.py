from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1194/src/zeros3.go').read_text().replace('ma1194','ma1196')
def one(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
one('if bytes>spare{\n   slots:=spare/r.disk.slot()', '''if mode==4{spare=max(0,spare-r.disk.slot())}
  if bytes>spare{
   slots:=spare/r.disk.slot()
   if mode==3||mode==4{fmt.Printf("ma1196_budget mode=%d first=%d last=%d slots=%d spare=%d\\n",mode,first,last,slots,spare)}''')
one('case 3:\n    head,tail', 'case 3,4:\n    head,tail')
one('if full {\n\t\tc.evict(name)', 'if full {\n\t\tc.evictAt(name,"before-write")')
one('c.mu.Unlock()\n\tc.evict(name)\n}', 'c.mu.Unlock()\n\tc.evictAt(name,"after-write")\n}')
one('func (c *remoteDiskCache) evict(keep string) {', '''func (c *remoteDiskCache) evict(keep string) {c.evictAt(keep,"other")}

func (c *remoteDiskCache) evictAt(keep,where string) {''')
one('c.evictTo(keep, c.limit*9/10)', '''before,evicted:=c.used,c.stats.DiskEvictions.Load()
 c.evictTo(keep, c.limit*9/10)
 if delta:=c.stats.DiskEvictions.Load()-evicted;delta>0{
   fmt.Printf("ma1196_evict mode=%d where=%s used=%d slot=%d cap=%d target=%d after=%d removed=%d\\n",ma1196Mode.Load(),where,before,c.slot(),c.limit,c.limit*9/10,c.used,delta)
 }''')
(p/'src/zeros3.go').write_text(s)
