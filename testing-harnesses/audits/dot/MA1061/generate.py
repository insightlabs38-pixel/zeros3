from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
needle='opts := ncNumcoreEncOpts{Workers: pol.workers(), CompactBases: pol.CompactNumericBases}'
a=s.index(needle);b=s.index('\n\tps, err := pw.finish()',a)
q=s[a:b]
old='''	var usedAux []int
	var added int64'''
assert q.count(old)==1
q=q.replace(old,old+'''
 var replay *ma1061Capture
 limit:=ma1061Mode.Load()
 if pol.Apply&&limit>0&&(o.man.TotalLength<=limit*2||limit==512<<10) {replay=&ma1061Capture{limit:limit}}
''',1)
old='''		var cw authCountWriter
		stats, err := ncNumcoreEncode(m.ctx, &cw, tgt, tinfo.lay, bases, cands, aux, opts)'''
new='''		var cw authCountWriter
        var w io.Writer=&cw
        if replay!=nil {w=io.MultiWriter(&cw,replay)}
        ma1061CountRuns.Add(1)
		stats, err := ncNumcoreEncode(m.ctx, w, tgt, tinfo.lay, bases, cands, aux, opts)'''
assert q.count(old)==1
q=q.replace(old,new,1)
o='''	if _, err := ncNumcoreEncode(m.ctx, pw, tgt, tinfo.lay, bases, cands, aux, opts); err != nil {
		if storeErr := cmp.Or(pw.err, m.ctx.Err()); storeErr != nil {
			return true, storeErr
		}
		return false, nil
	}'''
n=''' if replay!=nil&&replay.n>0&&!replay.overflow {
  if err:=m.ctx.Err();err!=nil{return true,err}
  for _,block:=range replay.chunks {
   if _,err:=pw.Write(block);err!=nil{return true,err}
  }
  replay.chunks=nil
  ma1061Reused.Add(1)
 } else {
  ma1061NativeWrites.Add(1)
  if _, err := ncNumcoreEncode(m.ctx, pw, tgt, tinfo.lay, bases, cands, aux, opts); err != nil {
   if storeErr := cmp.Or(pw.err, m.ctx.Err()); storeErr != nil {
    return true, storeErr
   }
   return false, nil
  }
 }'''
assert q.count(o)==1
(p/'src'/'zeros3.go').write_text(s[:a]+q.replace(o,n,1)+s[b:])
