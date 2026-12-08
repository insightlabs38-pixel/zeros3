from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
def mod(a,b):
 global s
 assert s.count(a)==1, (a,s.count(a))
 s=s.replace(a,b)
mod('var testPlanEntry682 func(string) ([]byte, error)','''var testPlanEntry682 func(string) ([]byte, error)
var testPlanExist692 func(string) bool
var testPlanTouch692 bool

func (c *rgPlanCache) testPlanHas692(kind byte, k [32]byte) bool {
 p:=c.path(kind,k)
 if testPlanExist692!=nil { return testPlanExist692(p) }
 _,err:=os.Stat(p)
 return err==nil
}''')
mod("if _, err := os.Stat(g.pc.path('D', g.shortlistKey(v, cands))); err == nil {","if g.pc.testPlanHas692('D', g.shortlistKey(v, cands)) {")
mod("\t_, err := os.Stat(g.pc.path('P', k))\n\treturn err == nil","\treturn g.pc.testPlanHas692('P', k)")
mod('now := time.Now()\n\t_ = os.Chtimes(p, now, now) // recency for eviction','''if !testPlanTouch692 {
 now := time.Now()
 _ = os.Chtimes(p, now, now) // recency for eviction
}''')
mod('p, now := c.path(kind, k), time.Now()\n\tif os.Chtimes(p, now, now) == nil {','''p := c.path(kind,k)
 if testPlanTouch692 {
   if testPlanExist692(p) { c.use(p) }
   return
 }
 now:=time.Now()
 if os.Chtimes(p,now,now)==nil {''')
Path(argv[2]).write_text(s)
