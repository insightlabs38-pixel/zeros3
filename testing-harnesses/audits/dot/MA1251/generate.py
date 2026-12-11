from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1247/src/zeros3.go').read_text().replace('ma1247','ma1251')
a='''			if marked {
				select {
				case limit.scan <- struct{}{}:
					limit.hits.Add(1)
					putBack = func() { <-limit.scan }
				case <-ctx.Done():
					return ctx.Err()
				}
			}'''
assert s.count(a)==1
s=s.replace(a,'''   if limit.dynamic!=nil {
    release,e:=limit.dynamic.take(ctx,marked)
    if e!=nil{return e}
    if marked{limit.hits.Add(1)}
    putBack=release
   }else if marked {
    select {
    case limit.scan <- struct{}{}:
     limit.hits.Add(1)
     putBack=func(){<-limit.scan}
    case <-ctx.Done():return ctx.Err()
    }
   }''')
(p/'src/zeros3.go').write_text(s)
t=(p.parent/'ma1247/src/ma1247_test.go').read_text().replace('ma1247','ma1251').replace('MA1247SharedPackReserve','MA1251BorrowIdleReserve')
t=t.replace('type ma1251Gate struct {','type ma1251Gate struct {\n dynamic *ma1251Arbiter')
pos=t.index('type ma1251Delayer')
t=t[:pos]+'''type ma1251Arbiter struct{
 mu sync.Mutex
 wake chan struct{}
 active,scans,wants int
}
func(a *ma1251Arbiter)notify(){
 close(a.wake);a.wake=make(chan struct{})
}
func(a *ma1251Arbiter)take(ctx context.Context,bg bool)(func(),error){
 a.mu.Lock()
 if !bg{a.wants++}
 for {
  if e:=ctx.Err();e!=nil{
   if !bg{a.wants--;a.notify()}
   a.mu.Unlock();return nil,e
  }
  if a.active<remoteFanout && (!bg||a.wants==0||a.scans<remoteFanout-2){
   a.active++
   if bg{a.scans++}else{a.wants--}
   a.mu.Unlock()
   return func(){
    a.mu.Lock();a.active--;if bg{a.scans--}
    a.notify();a.mu.Unlock()
   },nil
  }
  ch:=a.wake;a.mu.Unlock()
  select{case <-ch:case <-ctx.Done():}
  a.mu.Lock()
 }
}
func(a *ma1251Arbiter)empty()bool{
 a.mu.Lock();defer a.mu.Unlock()
 return a.active==0&&a.scans==0&&a.wants==0
}

'''+t[pos:]
for old,new in [
 ('{{3 * time.Millisecond, 32}, {12 * time.Millisecond, 32}}','{{3*time.Millisecond,32},{12*time.Millisecond,32},{12*time.Millisecond,0}}'),
 ('for j := range 4 {','for j := range 5 {'),
 ('mode := (pair + j) % 4','mode := (pair + j) % 5'),
 ('ma1251Limit.Store(&ma1251Gate{same: rs.objectURL(b.side.Key, ""), scan: make(chan struct{}, remoteFanout-(mode-1))})',
  '''gate:= &ma1251Gate{same:rs.objectURL(b.side.Key,"")}
      if mode==4{gate.dynamic=&ma1251Arbiter{wake:make(chan struct{})}}else{gate.scan=make(chan struct{},remoteFanout-(mode-1))}
      ma1251Limit.Store(gate)'''),
 ('len(cap.scan) != 0 || hits == 0 || marked == 0 || unmarked == 0','len(cap.scan)!=0 || cap.dynamic!=nil&&!cap.dynamic.empty() || hits==0 || marked==0 || lane.peers>0&&unmarked==0'),
 ]:
 assert t.count(old)==1,old
 t=t.replace(old,new,1)
(p/'src/ma1251_test.go').write_text(t)
