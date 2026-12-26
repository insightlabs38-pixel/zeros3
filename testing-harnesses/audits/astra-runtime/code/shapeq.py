"""BJ diagnostic. No policy changes or timing comparison. Count actual
program materializations after cache decisions and the disposition of
nested units. The same bytes may be observed at more than one layer."""
from pathlib import Path
import sys
out,src,lab=map(Path,sys.argv[1:])
s=src.read_text()
def edit(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
names='lower wire program contained largeWire largeTemp literalWire literalSpan literalFull literalSlice already literalMiss rejectedCopyB route retained partial fallback residual overlap reordered unsupported pinUsed pinDemand emitted literalCopy xorCopy plainCopy'.split()
edit('type authLongExt struct {','''var shapeQ struct { '''+', '.join(names)+''' atomic.Int64 }
type authLongExt struct {''')
edit('''p, err := xdLowerFrame(&d.hdr, i, buf, func(segs []xdDictSeg) ([]byte, error) { return x.dict(d, segs) })''','''p, err := xdLowerFrame(&d.hdr, i, buf, func(segs []xdDictSeg) ([]byte, error) { return x.dict(d, segs) })
 if err==nil {
 shapeQ.lower.Add(1)
 shapeQ.wire.Add(f.plen)
 shapeQ.program.Add(p.size())
 j:=authLongFind(d.blob.offs,f.poff)
 if j>=0 && j<len(d.blob.pieces) && f.poff+f.plen<=d.blob.offs[j]+d.blob.pieces[j].Len {shapeQ.contained.Add(f.plen)}
 if f.plen>=64<<10 && f.mode==xdModeDeflate {
   shapeQ.largeWire.Add(f.plen)
   shapeQ.largeTemp.Add(int64(cap(p.data)))
   if len(p.rel)==1 && p.tag[0]==0 {
    shapeQ.literalWire.Add(f.plen);shapeQ.literalSpan.Add(f.span)
   }
 }
 }''')
edit('if x.output.hit(frame, exts[0]) {','''if x.output.hit(frame, exts[0]) {
 shapeQ.already.Add(min(frame.tpos+frame.span,exts[0].off+int64(len(exts[0].p)))-max(frame.tpos,exts[0].off))''')
edit('''if collect {
		x.output.offer(frame, pr)''','''if ctx,ok:=d.(*authDeltaBody); ok && len(exts)==1 && ctx.hdr.frames[u.frame].mode==xdModeDeflate && len(pr.rel)==1 && pr.tag[0]==0 {
  frame:=ctx.hdr.frames[u.frame]
  shapeQ.literalMiss.Add(frame.span)
  m:=min(frame.tpos+frame.span,exts[0].off+int64(len(exts[0].p)))-max(frame.tpos,exts[0].off)
  if m==frame.span {shapeQ.literalFull.Add(m)}else{shapeQ.literalSlice.Add(m)}
 }
 if collect {
		x.output.offer(frame, pr)''')
edit('''var hint [xdMaxBases]int
	done := lo''','''var hint [xdMaxBases]int
 var lit,plain,res int64
 defer func(){shapeQ.literalCopy.Add(lit);shapeQ.plainCopy.Add(plain);shapeQ.xorCopy.Add(res)}()
 done := lo''')
edit('''dst := e.p[a-e.off : b-e.off]
		if data != nil {''','''dst := e.p[a-e.off : b-e.off]
 if base<0{lit+=b-a}else if data!=nil{res+=b-a}else{plain+=b-a}
 if data != nil {''')
edit('''p, cs := pin.rec.Pieces[need[k]], of(first+need[k])''','''p, cs := pin.rec.Pieces[need[k]], of(first+need[k])
 var used int64
 for _,op:=range cs {used+=int64(op.n &^ authLongRes)}
 shapeQ.pinUsed.Add(used);shapeQ.pinDemand.Add(p.Len)''')
edit('''if out[k] = x.kept[authLongKey{b, int32(need[k]), 0}]; out[k] != nil {''','''if out[k] = x.kept[authLongKey{b, int32(need[k]), 0}]; out[k] != nil {
 shapeQ.retained.Add(int64(len(out[k])))''')
edit('''if exts, projected = route.appendUnit(exts, i, at, size); projected {
				k++
				continue
			}''','''if exts, projected = route.appendUnit(exts, i, at, size); projected {
 shapeQ.route.Add(size)
 k++
 continue
 }
 cs:=route.copies(route.first+i)
 var end,volume int64
 residual,reverse:=false,false
 for _,o:=range cs{
   if o.n&authLongRes!=0 {residual=true}
   if int64(o.src)<end{reverse=true}
   span:=int64(o.n&^authLongRes)
   end=int64(o.src)+span
   volume+=span
 }
 shapeQ.rejectedCopyB.Add(volume)
 shapeQ.fallback.Add(size)
 switch {
 case residual:shapeQ.residual.Add(size)
 case reverse:
   cp:=slices.Clone(cs)
   slices.SortFunc(cp,func(a,b authLongCopy)int{return cmp.Compare(a.src,b.src)})
   for j,v:=range cp{if j>0 && v.src<cp[j-1].src+cp[j-1].n {shapeQ.overlap.Add(size);reverse=false;break}}
   if reverse{shapeQ.reordered.Add(size)}
 default:shapeQ.unsupported.Add(size)
 }''')
edit('''p := make([]byte, parts[k].size)''','''shapeQ.partial.Add(parts[k].size)
 p := make([]byte, parts[k].size)''')
edit('''n := at[need[j-1]+1] - off
		var p []byte''','''n := at[need[j-1]+1] - off
 shapeQ.emitted.Add(n)
 var p []byte''')
(out/'zeros3.go').write_text(s)
s=lab.read_text()
edit('before := current()', '''before := current()
 snapshot:=func()[]int64{return []int64{'''+','.join('shapeQ.'+k+'.Load()' for k in names)+'''}}
 startQ:=snapshot()''')
edit('after := current()', '''after := current()
 fmt.Printf("shape=%s",spec)
 for i,n:=range snapshot(){fmt.Printf(" %s=%d",strings.Fields("'''+' '.join(names)+'''")[i],n-startQ[i])}
 fmt.Println()''')
(out/'zeros3_astra_lab_test.go').write_text(s)
