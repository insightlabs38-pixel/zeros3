from pathlib import Path
p=Path(__file__).resolve().parent;r=p.parent
s=(r/'recovery-df6970/src/zeros3.go').read_text()
def change(a,b,count=1):
 global s
 assert s.count(a)==count,a
 s=s.replace(a,b,count)
change('type authCtx struct {','type authCtx struct {\n ma1154Flags int32\n')
change('c := &authCtx{s: s, open:', 'c := &authCtx{ma1154Flags: ma1154Mode.Load(),s:s,open:')
change('''if c.pf == nil {
		c.pf = make(chan struct{}, authPrefetchWorkers)
	}''','''if c.pf==nil&&c.ma1154Flags&1==0 {
 c.pf=make(chan struct{},authPrefetchWorkers)
 ma1154Channels.Add(1)
 }''')
change('_, have := c.pieces[p.SHA]','_,have:=c.ma1154Piece(p.SHA,false)')
change('budget += hi - lo\n\t\tc.pf <- struct{}{}','''budget+=hi-lo
  if c.pf==nil{c.pf=make(chan struct{},authPrefetchWorkers);ma1154Channels.Add(1)}
  ma1154Workers.Add(1)
  c.pf<-struct{}{}''')
change('''d, ok := c.pieces[p.SHA]
		var wait <-chan struct{}
		if !ok {
			wait, mine = c.flight(p.SHA)
		} else if e := c.pieceAt[p.SHA]; e != nil {
			c.pieceLRU.MoveToBack(e)
		}''','''d,ok:=c.ma1154Piece(p.SHA,true)
 var wait <-chan struct{}
 if !ok{wait,mine=c.flight(p.SHA)}''')
change('d, ok := c.pieces[p.SHA]','d,ok:=c.ma1154Piece(p.SHA,false)')
change('if _, dup := c.pieces[p.SHA]; dup {','if _,dup:=c.ma1154Piece(p.SHA,false);dup{')
change('if c.pieces == nil {\n\t\tc.pieces = map[[32]byte][]byte{}','if c.pieces==nil&&c.ma1154Flags&2==0{\n c.pieces=map[[32]byte][]byte{}')
change('''old := c.pieceLRU.Remove(c.pieceLRU.Front()).([32]byte)
		c.pieceBytes -= int64(len(c.pieces[old]))
		delete(c.pieces, old)
		delete(c.pieceAt, old)
	}
	c.pieces[p.SHA] = data
	c.pieceAt[p.SHA] = c.pieceLRU.PushBack(p.SHA)''','''v:=c.pieceLRU.Remove(c.pieceLRU.Front())
  if c.ma1154Flags&2!=0{
   old:=v.(ma1154Piece)
   c.pieceBytes-=int64(len(old.data))
   delete(c.pieceAt,old.sha)
  }else{
   old:=v.([32]byte)
   c.pieceBytes-=int64(len(c.pieces[old]))
   delete(c.pieces,old)
   delete(c.pieceAt,old)
  }
 }
 if c.ma1154Flags&2!=0{
  c.pieceAt[p.SHA]=c.pieceLRU.PushBack(ma1154Piece{p.SHA,data})
 }else{
  c.pieces[p.SHA]=data
  c.pieceAt[p.SHA]=c.pieceLRU.PushBack(p.SHA)
 }''')
tag='// keepPiece accounts for and caches'
assert s.count(tag)==1
s=s.replace(tag,'''type ma1154Piece struct{sha [32]byte;data []byte}
// Caller holds pmu.
func(c *authCtx) ma1154Piece(sha [32]byte,touch bool)([]byte,bool){
 if c.ma1154Flags&2!=0{
  e:=c.pieceAt[sha]
  if e==nil{return nil,false}
  if touch{c.pieceLRU.MoveToBack(e)}
  return e.Value.(ma1154Piece).data,true
 }
 d,ok:=c.pieces[sha]
 if ok&&touch {if e:=c.pieceAt[sha];e!=nil{c.pieceLRU.MoveToBack(e)}}
 return d,ok
}
'''+tag,1)
(p/'src/zeros3.go').write_text(s)
