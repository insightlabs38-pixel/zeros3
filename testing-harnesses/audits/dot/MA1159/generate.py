from pathlib import Path
p=Path(__file__).resolve().parent
r=p.parent
s=(r/'ma1158/src/zeros3.go').read_text()
for a,b in [
 ('type authCtx struct {','type authCtx struct {\n ma1159Fix bool'),
 ('c := &authCtx{s: s, open:', 'c := &authCtx{ma1159Fix:ma1159Toggle.Load(),s:s,open:'),
 ('c.cc.getForRead(&p.SHA, false)','c.cc.getForRead(&p.SHA,!c.ma1159Fix)'),
 ('budget += hi - lo\n\t\tc.pf <- struct{}{}','budget += hi - lo\n ma1159Workers.Add(1)\n c.pf <- struct{}{}'),
]:
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
a=s.index('func (c *authCtx) prefetchPieces(');b=s.index('\n}',a)+2
f=s[a:b]
for old,new in [('c.readPieceSpan(p, lo, hi-lo)','c.readPieceSpanVia(p,lo,hi-lo,c.ma1159Fix)'),('c.readPiece(p)','c.readPieceVia(p,c.ma1159Fix)')]:
 assert f.count(old)==1,old
 f=f.replace(old,new,1)
s=s[:a]+f+s[b:]
(p/'src/zeros3.go').write_text(s)
t=(r/'ma1154/receipt_test.go').read_text().replace('ma1154','ma1159').replace('MA1154','MA1159')
t=t.replace('ma1159Mode atomic.Int32','ma1159Toggle atomic.Bool').replace('ma1159Channels,ma1159Workers','ma1159Workers')
t=t.replace('ma1159Mode.Store(0)','ma1159Toggle.Store(false)').replace('ma1159Mode.Store(mode)','ma1159Toggle.Store(mode)')
t=t.replace('[4][4]int32{{0,1,2,3},{1,2,3,0},{2,3,0,1},{3,0,1,2}}','[6][2]bool{{false,true},{true,false},{false,true},{true,false},{false,true},{true,false}}')
t=t.replace('makes,workers:=ma1159Channels.Load(),ma1159Workers.Load()','workers:=ma1159Workers.Load()').replace('variant=%d','variant=%v').replace(' channels=%d','').replace('ma1159Channels.Load()-makes,','')
assert 'ma1159Channels' not in t and '[4][4]' not in t
(p/'src/ma1159_test.go').write_text(t)
