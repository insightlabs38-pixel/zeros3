from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1266/src/zeros3.go').read_text().replace('ma1266','ma1268')
def one(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
one('if ma1268Mode.Load() != 1 {','mode:=ma1268Mode.Load()\n if mode==0 || mode==2&&size>512<<10 {')
one('''	buf, _ := pool.Get().(*[]byte)
	if buf == nil || int64(cap(*buf)) != capBytes {''',''' var buf *[]byte
 if ma1268Mode.Load()==3 && clipped!=nil{
  if old,_:=remoteScanBufs.Get().(*[]byte);old!=nil&&int64(cap(*old))==win{
   buf,capBytes,clipped=old,win,nil
  }
 }
 if buf==nil{buf,_=pool.Get().(*[]byte)}
 if buf == nil || int64(cap(*buf)) != capBytes {''')
(p/'src/zeros3.go').write_text(s)
t=(p.parent/'ma1266/src/ma1266_test.go').read_text().replace('ma1266','ma1268').replace('MA1266','MA1268').replace('NativeIdleSlabs','PoolShapePolicies')
t=t.replace('for _, gc := range []int{72, -1} {\n\t\tt.Run(fmt.Sprint(gc),','for _, shortOnly := range []bool{false,true} {\n\t\tt.Run(fmt.Sprint(shortOnly),')
t=t.replace('old := debug.SetGCPercent(gc)','old := debug.SetGCPercent(72)')
t=t.replace('for pair := range 4 {','for pair := range 3 {').replace('for arm := range 2 {','for arm := range 4 {').replace('mode := (pair + arm) % 2','mode := (pair + arm) % 4')
t=t.replace('cohort := phases[phase%len(phases)]','cohort:=phases[phase%len(phases)]\n if shortOnly{cohort=phases[0]}')
t=t.replace('r0 := rs.snapshot()','r0:=rs.snapshot();started:=time.Now()')
t=t.replace('r1 := rs.snapshot()','elapsed:=time.Since(started);r1:=rs.snapshot()')
t=t.replace('gc=%d pair=%d','short_only=%t pair=%d').replace('auto=%d gets=%d bytes=%d','auto=%d gets=%d bytes=%d elapsed=%d')
t=t.replace('gc, pair, mode,total','shortOnly, pair, mode,total').replace('gc, pair, mode, total','shortOnly, pair, mode, total')
t=t.replace('r1.GetBytes-r0.GetBytes)', 'r1.GetBytes-r0.GetBytes,elapsed.Nanoseconds())')
assert 'short_only=' in t and 'elapsed.Nanoseconds()' in t
(p/'src/ma1268_test.go').write_text(t)
