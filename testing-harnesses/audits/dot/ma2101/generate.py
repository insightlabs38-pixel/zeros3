from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func authPieceEnds(');b=s.index('// authWritePieces',a)
r=s[a:b]
stock=r.replace('func authPieceEnds(', 'func ma2099StockEnds(',1)
replacement='''var ma2099Mode atomic.Int64

func authPieceEnds(blob []byte) []int{
 mode:=ma2099Mode.Load()
 if mode==0{return ma2099StockEnds(blob)}
 h,more,err:=xdParseHeader(blob)
 if err!=nil||more||h.total!=int64(len(blob)){return ma2099StockSimple(len(blob))}
 var ends []int
 if mode&2!=0&&len(h.frames)>=16{
  ends=make([]int,0,min(len(h.frames)+1+len(blob)/xdPieceSize,1+len(blob)/authAlignFill))
 }
 start,end:=0,0
 add:=func(n int64){
  if fill:=int64(end-start);fill>0&&(fill+n>xdPieceSize||fill>=authAlignFill){
   ends,start=append(ends,end),end
  }
  for end+=int(n);end-start>=xdPieceSize;start+=xdPieceSize{
   ends=append(ends,start+xdPieceSize)
  }
 }
 if mode&1!=0{
  add(h.hdrLen)
  for _,f:=range h.frames{add(f.plen)}
 }else{
  var units []int64
  units=append(units,h.hdrLen)
  for _,f:=range h.frames{units=append(units,f.plen)}
  for _,n:=range units{add(n)}
 }
 if end>start {ends=append(ends,end)}
 return ends
}

func ma2099StockSimple(n int)[]int{
 var ends []int
 at:=0
 for at+xdPieceSize<=n{
  at+=xdPieceSize;ends=append(ends,at)
 }
 if at<n{ends=append(ends,n)}
 return ends
}

'''
p.write_text(s[:a]+stock+replacement+s[b:])
s=p.read_text()
a=s.index('func (s *Store) authWritePieces(')
b=s.index('func chunkPieces(',a)
q=s[a:b]
old='var ps []authPiece\n\toff := 0\n\tfor _, end := range authPieceEnds(blob) {'
assert q.count(old)==1
q=q.replace(old,'''ends := authPieceEnds(blob)
 var ps []authPiece
 if ma2099Mode.Load()&4 != 0 && len(ends) > 1 {
    ps=make([]authPiece,0,len(ends))
 }
 off := 0
 for _, end := range ends {''')
p.write_text(s[:a]+q+s[b:])
