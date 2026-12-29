from pathlib import Path
p=Path(__file__).parent
s=Path('studies/3809/regression_test.go').read_text()
s=s.replace('TestBacklogALPPhysicalPareto3809','TestBacklogALPHybridRestart3863')
a=s.index('\testimate := func');b=s.index('\ttype result struct',a)
s=s[:a]+''' // Cost each raw component under an independent, explicit restart profile.
 rawCost := map[uint8]map[[32]byte]int64{}
 for _, log := range []uint8{12,14} {
  rawCost[log]=map[[32]byte]int64{}
  c:=newBlockCompressor(true,log)
  for _, g:=range choices { raw:=g[0]; payload,_:=c.encode(all[raw.id]); rawCost[log][raw.id]=int64(len(payload))+packRecHdr(v2)+packIndexEntrySize }
 }
 estimate := func(sel, subset []int, log uint8) (int64, map[[32]byte]bool,map[[32]byte]bool) {
  seen,raws:=map[[32]byte]bool{},map[[32]byte]bool{}
  for i,j:=range subset { c:=choices[j][sel[i]]; if !c.recipe { raws[c.id]=true }; for h:=range c.pieces { seen[h]=true } }
  total:=int64(packHeaderSize+packFooterSize)
  for h:=range seen { if raws[h] && log!=0 { total+=rawCost[log][h] } else { total+=costs[h] } }
  return total,seen,raws
 }
'''+s[b:]
s=s.replace('actual := func(subset, sel []int) result {\n\t\twant, seen := estimate(sel, subset)','actual := func(subset, sel []int, log uint8) result {\n\t\twant, seen, raws := estimate(sel, subset,log)')
s=s.replace('s.newPackBuilder(tierHot, newCompressor(true), len(seen))','s.newPackBuilder(tierHot, nil, len(seen))')
s=s.replace('for _, id := range ids {\n\t\t\tbuilder.Add(id, all[id])\n\t\t}', '''ordinary:=newCompressor(true)
  restart:=newBlockCompressor(true,log)
  for _, id := range ids {
   if sha256.Sum256(all[id])!=id { t.Fatal("source identity") }
   c:=ordinary; if log!=0 && raws[id] { c=restart }
   enc,codec:=c.encode(all[id]);builder.addEncoded(id,len(all[id]),enc,codec)
  }''')
a=s.index('\tfor _, subset := range [][]int{{0, 1, 2, 3}, {1, 2, 3}} {')
s=s[:a]+''' for _, subset := range [][]int{{0,1,2,3},{1,2,3}} {
  for _,log:=range []uint8{0,12,14} {
   sel:=make([]int,len(subset))
   var points []result
   var walk func(int)
   walk=func(at int) {
    if at==len(sel) {
     nraw:=0;for _,v:=range sel {if v==0 {nraw++}}
     // Baseline all raw; new profiles need at least one raw component.
     if (log==0 && nraw!=len(sel)) || (log!=0 && nraw==0) {return}
     points=append(points,actual(subset,sel,log));return
    }
    for i:=range choices[subset[at]]{sel[at]=i;walk(at+1)}
   }
   walk(0)
   t.Logf("subset=%v restart=%d actual choice preparation=%s price=%s arms=%d",subset,log,prepare,priceTime,len(points))
   for _,p:=range points {
    if log==0 {want:=int64(268838);if len(subset)==3{want=105357};if p.stored!=want{t.Fatal("old exact automatic baseline",p.stored,want)}}
    t.Logf("actual lanes=%v restart=%d stored=%d allocated=%d wholeLogical=%d 3selectedLogical=%d",p.lanes,log,p.stored,p.allocated,p.whole,p.selected)
   }
  }
 }
}
'''
p.joinpath('regression_test.go').write_text(s)
