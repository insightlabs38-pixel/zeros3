from pathlib import Path
import sys
out,*paths=sys.argv[1:]
s='''package main

import ("io"; "sort"; "fmt")

type authPiece struct { SHA [32]byte; Len int64 }
type authCtx struct { sparse,ranged bool; pieces map[[32]byte][]byte }
func(c *authCtx) readPiece(p authPiece)([]byte,error){
 b,ok:=c.pieces[p.SHA]
 if !ok{return nil,fmt.Errorf("absent synthetic model piece")}
 return b,nil
}
func(c *authCtx) readPieceSpan(p authPiece, lo,n int64)([]byte,int64,error){
 b,e:=c.readPiece(p)
 if e!=nil{return nil,0,e}
 return b[lo:lo+n],lo,nil
}
'''
for n,p in zip(("Stock","Cursor","Uniform"),paths):
    v=Path(p).read_text()
    a=v.index('type pieceSeq struct {')
    b=v.index('type authPinBody struct',a)
    v=v[a:b].replace('newPieceSeq','new'+n).replace('pieceSeq',n+'Seq')
    s+='\n'+v
Path(out).write_text(s)
