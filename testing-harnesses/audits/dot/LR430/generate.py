from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'lr426/src/lr426_test.go').read_text().replace('TestLR426FixedBudget','TestLR430OfficialArchiveHoldout')
a=s.index('v := b8Tree');b=s.index('l.s.rep.hardCodecs.Store(true)',a)
s=s[:a]+'''gzipNames:=[]string{"curl-8.14.1.tar.gz","nginx-1.28.0.tar.gz"}
 for _,key:=range gzipNames{
  d,e:=os.ReadFile("../inputs/"+key)
  mustOK(t,e)
  l.put(key,d)
 }
 l.reclaim()
 l.s.rep.hardCodecs.Store(true)
 for _,key:=range gzipNames{
  d:=l.want[key]
  root,_,e:=l.s.repConstructAt(l.man(key),nil,nil,0,true)
  if e!=nil { t.Fatalf("explicit release representation %s: %v",key,e) }
  src:=l.s.newRepSource(root.Descs,nil)
  call,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(root.Rep)
  src.close();mustOK(t,e)
  if call.Rep.Kind!=repKindGzip{t.Fatal("not routed to gzip",key)}
  mustOK(t,l.s.authPublish(&authRecord{SHA:sha256.Sum256(d),Size:int64(len(d)),Gen:1,Form:authFormRep,Root:root,Sketch:make([]uint64,16)}))
  t.Logf("geometry gzip=%s descriptors=%d",key,len(root.Descs))
 }
 l.reclaim()
 '''+s[b:]
for a,b in [
 ('[]int64{4, 8}','[]int64{4}'),
 ('[]string{"meta", "windows", "switch"}','[]string{"repeat", "unique"}'),
 ('[3][3]int64{{0, 1, 2}, {1, 2, 0}, {2, 0, 1}}','[3][3]int64{{0,512,1024},{512,1024,0},{1024,0,512}}'),
 ('(total - ws) << 20','(total<<20)-(ws<<10)'),
 ('ws << 20','ws << 10'),
 ('if ws == 0 && win.Hits != 0 || ws != 0 && win.Hits == 0 {','if ws==0&&win.Hits!=0 || regime=="repeat"&&ws>0&&win.Hits==0 || regime=="unique"&&(win.Hits!=0||win.Misses!=0) {'),
 ('window=%d signed=','window_kib=%d signed='),
]:
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
a=s.index('roots, recipes, nw :=')
b=s.index('for i, x := range aux',a)
s=s[:a]+'''roots,recipes,nw:=12,12,16
 '''+s[b:]
a=s.index('key := gzipNames[j%3]')
b=s.index('if b := read(key, p, 4096)',a)
s=s[:a]+'''key:=gzipNames[j%2]
   want:=l.want[key]
   slot:=r*2+j/2
   if regime=="unique"{slot=pass*8+j/2}
   p:=1024+slot*16384
   if p+4096>len(want){t.Fatal("holdout is too short",key,len(want),p)}
   '''+s[b:]
tag='if c.Rep.Kind != f.kind {'
assert s.count(tag)==1
s=s.replace(tag,'t.Logf("geometry stable_route=%d descriptors=%d",i,len(root.Descs))\n '+tag,1)
(p/'src/lr430_test.go').write_text(s)
