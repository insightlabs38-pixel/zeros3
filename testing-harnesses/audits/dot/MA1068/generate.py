from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
o='''	winAdded  map[[32]byte]int64    // plan-only added bytes of windowed deltas'''
assert s.count(o)==1
s=s.replace(o,o+'''
 wprep map[[32]byte]*ma1068Tape
 wprepBudget,wprepUsed int64
''',1)
o='''		dp.cache, rp.cache = pol.cache, pol.cache'''
assert s.count(o)==1
s=s.replace(o,'''        if pol.Apply&&ma1068Limit.Load()>0 {
         pol.cache.wprepBudget=ma1068Limit.Load()
         pol.cache.wprep=make(map[[32]byte]*ma1068Tape)
        }
'''+o,1)
a=s.index('func (m *authMigrator) processWindowed(')
b=s.index('\n// commitRep applies',a)
q=s[a:b]
o='''	idx, err := dwDcoreBuildWIndex(base, bo.man.TotalLength, wp.Anchor, wp.Workers, &bo.sha)
	if err != nil {
		return keep("base unreadable: " + err.Error())
	}
	var added int64'''
n='''    var prepared,capture *ma1068Tape
    if c:=pol.cache;c!=nil&&!c.stale&&c.wprepBudget>0 {
     if pol.Apply {
      if t:=c.wprep[o.sha];t!=nil {
       delete(c.wprep,o.sha);c.wprepUsed-=t.cap
       if t.key==(ma1068Key{sha:bo.sha,size:bo.man.TotalLength,wp:wp,price:pol.PriceCurrentStorage}){prepared=t}
      }
     } else if cap:=c.wprepBudget-c.wprepUsed;cap>0 {
      capture=&ma1068Tape{limit:cap,key:ma1068Key{sha:bo.sha,size:bo.man.TotalLength,wp:wp,price:pol.PriceCurrentStorage}}
     }
    }
    var idx *dwDcoreWIndex
    var err error
    if prepared==nil {
     ma1068Builds.Add(1)
     idx,err=dwDcoreBuildWIndex(base, bo.man.TotalLength, wp.Anchor, wp.Workers, &bo.sha)
     if err!=nil{return keep("base unreadable: "+err.Error())}
    }
	var added int64'''
assert q.count(o)==1
q=q.replace(o,n,1)
o='''		if _, err := dwDcoreWEncode(out, tgt, o.man.TotalLength, base, bo.man.TotalLength, idx, wp); err != nil {'''
n='''        if capture!=nil {out=&ma1068Tee{out,capture}}
        ma1068Sizing.Add(1)
		if _, err := dwDcoreWEncode(out, tgt, o.man.TotalLength, base, bo.man.TotalLength, idx, wp); err != nil {'''
assert q.count(o)==1
q=q.replace(o,n,1)
o='''	if !pol.Apply {
		plan.Form, plan.Reason = "delta?", "plan only"'''
n='''	if !pol.Apply {
        if capture!=nil&&!capture.overflow {
         capture.seal()
         if len(capture.parts)!=0 {
          c:=pol.cache
          if c.wprep[o.sha]==nil {
           c.wprep[o.sha]=capture
           c.wprepUsed+=capture.cap
           ma1068Staged.Add(1)
          }
         }
        }
		plan.Form, plan.Reason = "delta?", "plan only"'''
assert q.count(o)==1
q=q.replace(o,n,1)
o='''	if _, err := dwDcoreWEncode(pw, tgt, o.man.TotalLength, base, bo.man.TotalLength, idx, wp); err != nil {
		if storeErr := cmp.Or(pw.err, m.ctx.Err()); storeErr != nil {
			return storeErr
		}
		return keep("windowed encoding failed: " + err.Error())
	}'''
n=''' if prepared!=nil {
  for _,chunk:=range prepared.parts {
   if err:=m.ctx.Err();err!=nil{return err}
   pw.align(-1)
   if _,err:=pw.Write(chunk);err!=nil{return err}
  }
  prepared=nil
  ma1068Reused.Add(1)
 } else {
  ma1068Writes.Add(1)
  if _, err := dwDcoreWEncode(pw, tgt, o.man.TotalLength, base, bo.man.TotalLength, idx, wp); err != nil {
   if storeErr := cmp.Or(pw.err, m.ctx.Err()); storeErr != nil {
    return storeErr
   }
   return keep("windowed encoding failed: " + err.Error())
  }
 }'''
assert q.count(o)==1
(p/'src'/'zeros3.go').write_text(s[:a]+q.replace(o,n,1)+s[b:])
