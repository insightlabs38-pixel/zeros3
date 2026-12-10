from pathlib import Path
p=Path(__file__).resolve().parent
r=p.parent
s=(r/'ma1125/src/zeros3.go').read_text()
fixes=[
('''if c.rix >= int64(len(c.rec.Trailers)) {
			return nil, 0, nil, repSSrecipeErr("trailer index")
		}
		trailer = c.rec.Trailers[c.rix]''','''if c.rec.servTrailerN == 0 {
 if c.rix >= int64(len(c.rec.Trailers)) {return nil,0,nil,repSSrecipeErr("trailer index")}
 trailer=c.rec.Trailers[c.rix]
 } else {
 if c.rix >= int64(c.rec.servTrailerN) {return nil,0,nil,repSSrecipeErr("trailer index")}
 trailer=c.rec.servTrailer(int(c.rix))
 }'''),
('b = repSSappendTrailers(b, r.Trailers)','trailers:=r.Trailers\n if r.servTrailerN!=0 {trailers=make([]uint64,r.servTrailerN);for i:=range trailers{trailers[i]=r.servTrailer(i)}}\n b = repSSappendTrailers(b, trailers)'),
('func repSSTPrepareServing(r *repSSRecipe) {','func repSSTPrepareServing(r *repSSRecipe) {\n r.compactServingTrailers()'),
('type repSSRecipe struct {','type repSSRecipe struct {\n servTrailerN int\n servTrailerBase uint64\n servTrailer16 []uint16\n servTrailer32 []uint32'),
('8*int64(cap(r.Trailers)) + 32*int64(cap(r.Digests))','8*int64(cap(r.Trailers)) + 2*int64(cap(r.servTrailer16)) + 4*int64(cap(r.servTrailer32)) + 32*int64(cap(r.Digests))'),
]
for a,b in fixes:
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
helper=(p/'helper.go.txt').read_text()
a=helper.index('func (r *repSSRecipe) ma1148TrailerCount')
b=helper.index('func (r *repSSRecipe) ma1148Trailer(',a)
helper=(helper[:a]+helper[b:]).replace('ma1148Trailer','servTrailer').replace('ma1148CompactTrailers','compactServingTrailers')
s=s.replace('type repSSRecipe struct {',helper+'\n\ntype repSSRecipe struct {',1)
(p/'src/zeros3.go').write_text(s)
test=(r/'ma1149/src/ma1149_test.go').read_text().replace('TestMA1149','TestMA1150')
a=test.index('ma1148Compact.Store(false)')
b=test.index('// Marshal expects regular Blocks',a)
test=test[:a]+'''repSSTPrepareServing(r)
 if r.servTrailerN!=len(tr)||len(r.servTrailer32)!=len(tr){t.Fatal("native projection absent",key)}
 for i,v:=range tr{if r.servTrailer(i)!=v{t.Fatal("native trailer changed",key,i)}}
 newCharge:=repSSTRetainedCharge(r,raw)
 '''+test[b:]
test=test.replace('r2.ma1148CompactTrailers()','r2.compactServingTrailers()').replace('charge_before=%d charge_after=%d", key, len(tr), lo, hi, oldCharge, newCharge','charge=%d", key, len(tr), lo, hi, newCharge')
a=test.index('for r, order := range [4][2]bool')
b=test.index('for _, k := range keys',a)
test=test[:a]+'''for round:=0;round<4;round++{
  c.purge()
  for j:=0;j<64;j++{
   k:=keys[j%2];d:=l.want[k];n:=4096;if j%10==0{n=65536}
   off:=(j*21739+round*7417)%(len(d)-n)
   if b:=read(k,off,n);!bytes.Equal(b,d[off:off+n]){t.Fatal("signed bytes changed",k,off,n)}
  }
  c.mu.Lock()
  seen:=0
  for _,entry:=range c.derived{
   if v,ok:=entry.v.(*repSSRecipe);ok{
    seen++
    if v.servTrailerN==0{c.mu.Unlock();t.Fatal("packed trailer route lost")}
   }
  }
  c.mu.Unlock()
  if seen!=len(keys){t.Fatal("no cached recipe",seen)}
 }
 '''+test[b:]
test=test.replace('ma1148Compact.Store(false)','').replace('lr426Mode.Store(0)','').replace('signed_ranges=512 signed_whole=2','signed_ranges=256 signed_whole=2').replace('../inputs/','../../ma1149/inputs/')
test+=(p/'test.go.txt').read_text().replace('TestMA1148','TestMA1150').replace('r.ma1148CompactTrailers()','r.compactServingTrailers()').replace('r.ma1148TrailerCount()','max(len(r.Trailers),r.servTrailerN)').replace('r.ma1148Trailer(i)','r.servTrailer(i)')
assert 'lr426' not in test and 'ma1148' not in test and 'oldCharge' not in test
(p/'src/ma1150_test.go').write_text(test)
