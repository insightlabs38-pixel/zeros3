package main

import (
 "crypto/sha256"
 "errors"
 "testing"
)
func TestMA3209PointLengthUsesWalkedRoot(t *testing.T){
 authEachLayout(t,func(t *testing.T){
  l:=newAuthLab(t)
  b:=b5Text(333200,210032)
  l.put("source",b)
  p,e:=l.s.authWritePieces(t.Context(),b);mustOK(t,e)
  mustOK(t,l.s.authPublish(&authRecord{SHA:sha256.Sum256(b),Size:int64(len(b)),Gen:1,Form:authFormPin,Pieces:p}))
  original:=l.man("source")
  altered:=original
  altered.TotalLength++
  if handled,e:=l.s.authAvailable(altered);!handled||!errors.Is(e,errAuthMismatch){t.Fatal("wrong-size root accepted",handled,e)}
  if handled,e:=l.s.authAvailable(original);!handled||e!=nil{t.Fatal("healthy root unavailable",handled,e)}
  authCopyAndRestoreOfBodyOnlyContent(t)
  t.Logf("MA3209 exact point copy and restore with size refusal layout=%s",t.Name())
 })
}
