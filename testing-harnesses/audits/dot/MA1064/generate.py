from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
o='''	znAdded   map[[32]byte]int64    // plan-only added bytes of ZN7 containers'''
assert s.count(o)==1
s=s.replace(o,o+'''
 znPrepared map[[32]byte]*ma1064Entry
 znPreparedBudget,znPreparedUsed int64''',1)
o='''		dp.cache, rp.cache = pol.cache, pol.cache'''
assert s.count(o)==1
s=s.replace(o,'''        if pol.Apply && ma1064Mode.Load()>0 {
           pol.cache.znPreparedBudget=ma1064Mode.Load()
           pol.cache.znPrepared=make(map[[32]byte]*ma1064Entry)
        }
'''+o,1)
needle='opts := ncNumcoreEncOpts{Workers: pol.workers(), CompactBases: pol.CompactNumericBases}'
a=s.index(needle);b=s.index('\n\tps, err := pw.finish()',a)
q=s[a:b]
old='''	var usedAux []int
	var added int64'''
assert q.count(old)==1
q=q.replace(old,old+'''
 var prepared *ma1064Entry
 var capture *ma1064Capture
 if c:=pol.cache;c!=nil&&!c.stale&&!pol.CompactNumericBases&&c.znPreparedBudget>0 {
  if pol.Apply {
   if q:=c.znPrepared[o.sha];q!=nil {
    delete(c.znPrepared,o.sha)
    c.znPreparedUsed-=q.capacity
    if q.matches(opts,bases,aux){prepared=q}
   }
  } else if remain:=c.znPreparedBudget-c.znPreparedUsed;remain>0 {
   capture=&ma1064Capture{limit:remain}
  }
 }
''',1)
old='''		var cw authCountWriter
		stats, err := ncNumcoreEncode(m.ctx, &cw, tgt, tinfo.lay, bases, cands, aux, opts)'''
new='''		var cw authCountWriter
        var w io.Writer=&cw
        if capture!=nil {w=io.MultiWriter(&cw,capture)}
        ma1064CountRuns.Add(1)
		stats, err := ncNumcoreEncode(m.ctx, w, tgt, tinfo.lay, bases, cands, aux, opts)'''
assert q.count(old)==1
q=q.replace(old,new,1)
o='''	if !pol.Apply {
		plan.Form, plan.Reason = "delta?", "plan only (zn7)"'''
n='''	if !pol.Apply {
        if capture!=nil&&!capture.overflow&&capture.n>0&&pol.cache!=nil {
         if _,already:=pol.cache.znPrepared[o.sha];!already {
          z:=ma1064NewEntry(capture,opts,bases,aux)
          pol.cache.znPrepared[o.sha]=z
          pol.cache.znPreparedUsed+=z.capacity
          ma1064Staged.Add(1)
         }
        }
		plan.Form, plan.Reason = "delta?", "plan only (zn7)"'''
assert q.count(o)==1
q=q.replace(o,n,1)
o='''	if _, err := ncNumcoreEncode(m.ctx, pw, tgt, tinfo.lay, bases, cands, aux, opts); err != nil {
		if storeErr := cmp.Or(pw.err, m.ctx.Err()); storeErr != nil {
			return true, storeErr
		}
		return false, nil
	}'''
n=''' if prepared!=nil {
  for _,block:=range prepared.chunks {
   if err:=m.ctx.Err();err!=nil{return true,err}
   if _,err:=pw.Write(block);err!=nil{return true,err}
  }
  prepared=nil
  ma1064Reused.Add(1)
 } else {
  ma1064NativeWrites.Add(1)
  if _, err := ncNumcoreEncode(m.ctx, pw, tgt, tinfo.lay, bases, cands, aux, opts); err != nil {
   if storeErr := cmp.Or(pw.err, m.ctx.Err()); storeErr != nil {
    return true, storeErr
   }
   return false, nil
  }
 }'''
assert q.count(o)==1
(p/'src'/'zeros3.go').write_text(s[:a]+q.replace(o,n,1)+s[b:])
r=(p.parent/'ma1061/receipt_test.go').read_text().replace('ma1061','ma1064').replace('MA1061','MA1064').replace('var ma1064Mode,ma1064CountRuns,ma1064NativeWrites,ma1064Reused','var ma1064Mode,ma1064CountRuns,ma1064NativeWrites,ma1064Reused,ma1064Staged')
r=r.replace('&ma1064NativeWrites,&ma1064Reused}', '&ma1064NativeWrites,&ma1064Reused,&ma1064Staged}')
r=r.replace('writes=%d reused=%d alloc=', 'writes=%d reused=%d staged=%d alloc=')
r=r.replace('ma1064Reused.Load(),n.TotalAlloc', 'ma1064Reused.Load(),ma1064Staged.Load(),n.TotalAlloc')
r=r.replace('    l.close();if e=os.RemoveAll(l.dir);', '''    if mode==8<<20&&(ma1064Reused.Load()!=1||ma1064NativeWrites.Load()!=0){t.Fatal("expected cross-pass reuse")}
    if mode==512<<10&&ma1064Reused.Load()!=0{t.Fatal("cap fallback not exercised")}
    l.close();if e=os.RemoveAll(l.dir);''')
(p/'src'/'ma1064_test.go').write_text(r)
