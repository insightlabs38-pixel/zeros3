package main
import "testing"

func TestBacklogPool67Admission(t *testing.T){
 a,b,c:=[32]byte{1},[32]byte{2},[32]byte{3}
 records:=[]*authRecord{
  {Form:authFormPin,Pieces:[]authPiece{{a,8192},{b,8192},{c,8192}}},
  {Form:authFormPin,Pieces:[]authPiece{{a,8192},{a,8192}}},
 }
 id:=func(r *authRecord)*authRecord{return r}
 m:=proofPinReuse(records,id,32<<20)
 if m==nil||!m[a]||m[b]||m[c]{t.Fatal("incorrect exact repeat membership")}
 if proofPinReuse(records,id,100)!=nil{t.Fatal("did not keep incumbent under census budget")}
 if proofPinReuse(append(records,nil),id,32<<20)!=nil{t.Fatal("unknown record should keep incumbent")}
 if proofPinReuse(append(records,&authRecord{Form:authFormDelta}),id,32<<20)!=nil{t.Fatal("mixed proof should keep incumbent")}
 pool:=newAuthPiecePool(32<<20);pool.keep=m
 pool.put(&b,make([]byte,8192));if pool.get(&b,8192)!=nil||pool.peak!=0{t.Fatal("single-use admission retained")}
 pool.put(&a,make([]byte,8192));if len(pool.get(&a,8192))!=8192||pool.peak!=8192{t.Fatal("reused admission refused")}
 if got:=pool.get(&a,4096);got!=nil{t.Fatal("length proof changed")}
}
