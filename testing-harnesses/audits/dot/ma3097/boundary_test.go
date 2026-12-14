package main

import (
    "bytes"
    "errors"
    "testing"
)

func TestMA3097DefiniteNoWrite(t *testing.T){
    df56Writer(t,true)
    s,dir:=newBucketStore(t)
    if !s.txnOn(){t.Fatal("fixture requires transactional publication")}
    before:=s.txnUnits.Load()
    // Internal sizing control only: the synthetic buffer is rejected
    // before its bytes or other segment data can be inspected.
    tail:=make([]byte,txnTailBytes)
    f,e:=s.commitTxn(nil,make([]byte,maxPackedChunkBytes),0,1,1,tail)
    var absent *segWriteUndone
    if f!=nil||!errors.As(e,&absent)||s.txnUnits.Load()!=before{
        t.Fatal("preflight did not prove absence before submission",e)
    }
    if _,e:=s.PutObject("b","supported",[]byte("checked valid publication"),"",nil);e!=nil{t.Fatal(e)}
    if s.txnUnits.Load()!=before+1{t.Fatal("rejection affected next valid write")}
    _,data,e:=s.GetObject("b","supported")
    if e!=nil||!bytes.Equal(data,[]byte("checked valid publication")){t.Fatal("valid object changed",e)}
    if e:=s.Close();e!=nil{t.Fatal(e)}
    re:=df56Check(t,dir,map[string][]byte{"supported":[]byte("checked valid publication")})
    re.Close()
    t.Log("MA3097 exact definite-not-written guard and healthy next unit")
}
