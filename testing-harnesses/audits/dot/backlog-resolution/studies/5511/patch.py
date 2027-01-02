import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text()
a='func agScan(b []byte, seq uint64, from int64) (ents []agEnt, end int64, sealed bool, damaged []string) {\n'
assert s.count(a)==1
b='''func agScan(b []byte, seq uint64, from int64) (ents []agEnt, end int64, sealed bool, damaged []string) {
 return agScanRows(b, seq, from, false)
}

// Only full group opening needs a length-exact retained collection. Keep
// ordinary tail/verification/small scan growth and use slabs beyond the
// initial allocation frontier to avoid repeated large copies.
func agScanRows(b []byte, seq uint64, from int64, tight bool) (ents []agEnt, end int64, sealed bool, damaged []string) {
 var slabs [][]agEnt
 var nSlabs int
 defer func() {
  if len(slabs)==0 { return }
  all:=make([]agEnt,nSlabs+len(ents))
  at:=0
  for _,slab:=range slabs {at+=copy(all[at:],slab)}
  copy(all[at:],ents)
  ents=all
 }()
'''
s=s.replace(a,b,1)
a='\t\tents = append(ents, agEnt{agFrameSHA(kind, p), agLoc{seq, off, n, kind}})\n'
assert s.count(a)==1
s=s.replace(a,'''  if tight && len(ents)==cap(ents) && (len(ents)>=512 || len(slabs)!=0) {
   slabs=append(slabs,ents)
   nSlabs+=len(ents)
   ents=make([]agEnt,0,128)
  }
'''+a,1)
a='g.ents, g.end, g.sealed, g.damaged = agScan(b, seq, agHeaderLen)';assert s.count(a)==1;s=s.replace(a,'g.ents, g.end, g.sealed, g.damaged = agScanRows(b, seq, agHeaderLen, true)',1)
a='func (x *agLog) apply(g *agGroup, ents []agEnt) {\n'
assert s.count(a)==1
s=s.replace(a,'''func (x *agLog) apply(g *agGroup, ents []agEnt) {
 x.applyOwned(g,ents,false)
}

// applyOwned can transfer a newly opened private exact-sized frame array.
// It never transfers a caller's appended tail or a larger backing array.
func (x *agLog) applyOwned(g *agGroup, ents []agEnt, own bool) {
''',1)
a='\tif !g.sealed {\n\t\tg.ents = append(g.ents, ents...)\n\t}\n';assert s.count(a)==1
s=s.replace(a,''' if !g.sealed {
  if own&&len(g.ents)==0&&cap(ents)==len(ents) {g.ents=ents} else {g.ents=append(g.ents,ents...)}
 }
''',1)
a='\t\tfr := g.ents\n\t\tg.ents = nil\n\t\tx.apply(g, fr)\n';assert s.count(a)==2
s=s.replace(a,'\t\tfr := g.ents\n\t\tg.ents = nil\n\t\tx.applyOwned(g, fr, true)\n')
p.write_text(s)
