from pathlib import Path
p=Path(__file__).resolve().parent/'src/zeros3.go'
s=p.read_text()
def one(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
one('buf    *[]byte\n\terr    error','buf    *[]byte\n pool *sync.Pool\n err    error')
x='''if remoteScanHeld.Add(win) > remoteScanBudget {
		remoteScanHeld.Add(-win)
		return nil
	}
	buf, _ := remoteScanBufs.Get().(*[]byte)
	if buf == nil || int64(cap(*buf)) != win {
		b := make([]byte, win)
		buf = &b
	}'''
one(x,'''capBytes,charge:=win,win
 pool:=&remoteScanBufs
 if mode:=ma1231Mode.Load();mode!=0{
  for i,v:=range []int64{128<<10,512<<10,2<<20}{
   if size<=v&&v<win{capBytes,pool=v,&ma1231Pools[i];break}
  }
  if mode==2{charge=capBytes}
 }
 budget:=remoteScanHeld.Add(charge)
 if budget>remoteScanBudget{
  remoteScanHeld.Add(-charge);ma1231Rejected.Add(1)
  return nil
 }
 ma1231Peak(&ma1231ChargedPeak,budget)
 buf,_:=pool.Get().(*[]byte)
 if buf==nil||int64(cap(*buf))!=capBytes{
  b:=make([]byte,capBytes);buf=&b
  ma1231Alloc.Add(capBytes)
 }
 ma1231Peak(&ma1231ActualPeak,ma1231Actual.Add(capBytes))''')
one('w := &scanWindow{charge: win, off: off, data: (*buf)[:size], buf: buf, done:', 'w := &scanWindow{charge: charge, off: off, data: (*buf)[:size], buf: buf, pool:pool, done:')
one('if int64(cap(*w.buf)) == remoteScanWindow {\n\t\tremoteScanBufs.Put(w.buf)\n\t}', 'ma1231Actual.Add(-int64(cap(*w.buf)))\n if w.pool!=nil{w.pool.Put(w.buf)}')
p.write_text(s)
