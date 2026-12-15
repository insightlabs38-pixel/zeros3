package main

import(
 "bytes"
 "errors"
 "fmt"
 "reflect"
 "testing"
)

func TestMA3352ScanOnlyControls(t *testing.T){
  useProductionLayout(t)
  df56Writer(t,true)
  keys:=make([]string,192)
  for i:=range keys {keys[i]=fmt.Sprintf("scan/%05d",i)}
  dir,s:=pruneFixture(t,keys,4)
  mustOK(t,s.Close())
  data:=journalBytes(t,dir)
  if journalIsGrouped(bytes.NewReader(data)){t.Fatal("not contiguous native framing")}
  broken:=bytes.Clone(data)
  broken[journalHeaderSize+2]^=1
  for _,p:=range [][]byte{data,data[:len(data)-1],data[:len(data)-19],broken}{
    cand,err1,err2:=scanJournalRange(bytes.NewReader(p),0,int64(len(p)),0,false,nil)
    if err1!=nil||err2!=nil {t.Fatal("expected scanned damage, not I/O",err1,err2)}
    for _,keep:=range []bool{false,true}{
      calls:=0
      expected:=errors.New("stop synchronous callback")
      ctrl,a,e:=scanJournalRange(bytes.NewReader(p),0,int64(len(p)),0,keep,func(rec journalRecord)error{
        calls++
        _=append(rec.payload,'z','x','y','w','v','z') // only callback-owned bytes may be touched
        return expected
      })
      if e!=nil||calls>1||calls==1&&!errors.Is(a,expected)||calls==0&&a!=nil||!reflect.DeepEqual(cand,ctrl){
        t.Fatal("scan/error or callback fallback changed",keep,len(p),calls,a,e,cand,ctrl)
      }
    }
  }
  t.Log("MA3352 exact four physical journal inputs across no-callback, short callback and saved-copy modes")
}
