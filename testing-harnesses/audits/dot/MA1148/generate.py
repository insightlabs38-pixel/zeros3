from pathlib import Path
p=Path(__file__).resolve().parent;r=p.parent
s=(r/'lr428/src/zeros3.go').read_text()
checks=[
('if c.rix >= int64(len(c.rec.Trailers)) {','if c.rix >= int64(c.rec.ma1148TrailerCount()) {'),
('trailer = c.rec.Trailers[c.rix]','trailer = c.rec.ma1148Trailer(int(c.rix))'),
('b = repSSappendTrailers(b, r.Trailers)','trailers:=r.Trailers\n if r.servTrailerN!=0 {trailers=make([]uint64,r.servTrailerN);for i:=range trailers{trailers[i]=r.ma1148Trailer(i)}}\n b = repSSappendTrailers(b, trailers)'),
('func repSSTPrepareServing(r *repSSRecipe) {','func repSSTPrepareServing(r *repSSRecipe) {\n if ma1148Compact.Load() { r.ma1148CompactTrailers() }'),
('type repSSRecipe struct {','type repSSRecipe struct {\n servTrailerN int\n servTrailerBase uint64\n servTrailer16 []uint16\n servTrailer32 []uint32'),
('8*int64(cap(r.Trailers)) + 32*int64(cap(r.Digests))','8*int64(cap(r.Trailers)) + 2*int64(cap(r.servTrailer16)) + 4*int64(cap(r.servTrailer32)) + 32*int64(cap(r.Digests))'),
]
for a,b in checks:
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
k='type repSSRecipe struct {'
s=s.replace(k,(p/'helper.go.txt').read_text()+'\n\n'+k,1)
(p/'src/zeros3.go').write_text(s)
t=(r/'lr428/src/lr428_test.go').read_text().replace('TestLR428NoEligibleReplay','TestMA1148SSTTrailerCache')
t=t.replace('func TestMA1148SSTTrailerCache', 'var ma1148Compact atomic.Bool\nfunc TestMA1148SSTTrailerCache',1)
for a,b in [
 ('[]int64{4, 8}', '[]int64{3072,3328,3584,3840,4096}'),
 ('[3][3]int64{{0, 1, 2}, {1, 2, 0}, {2, 0, 1}}','[4][2]int64{{0,1},{1,0},{0,1},{1,0}}'),
 ('(total - ws) << 20','total << 10'),
 ('l.s.SetWindowCache(ws << 20)','ma1148Compact.Store(ws==1)'),
 ('total<<20','total<<10'),
 ('cap=%d regime=%s round=%d window=%d','cap_kib=%d regime=%s round=%d packed=%d'),
 ('windecode=%d charges=', 'windecode=%d charges='),
]:
 assert t.count(a)==1,a
 t=t.replace(a,b,1)
(p/'src/ma1148_test.go').write_text(t+(p/'test.go.txt').read_text())
