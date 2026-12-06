package main

import (
 "fmt"
 "os"
 "testing"
)

func TestMA128DiagnosticContinuation(t *testing.T){
 file,want:=write128(t,24,768,"raw")
 _,rec,e:=statPackFile(file)
 if e!=nil||len(rec)!=24{t.Fatal(e)}
 // Ordinary local data-integrity control. Test fixture only: alter one
 // payload byte and one header byte, leaving the declared layout intact.
 f,e:=os.OpenFile(file,os.O_RDWR,0600);if e!=nil{t.Fatal(e)}
 for _,off:=range []int64{int64(rec[4].off)+1,int64(rec[11].off)-packRecordHeaderSize}{
  var x [1]byte
  if _,e=f.ReadAt(x[:],off);e!=nil{t.Fatal(e)}
  x[0]^=1
  if _,e=f.WriteAt(x[:],off);e!=nil{t.Fatal(e)}
 }
 if e=f.Close();e!=nil{t.Fatal(e)}
 var codes []string
 accepted:=0
 _,_,e=verifyPackFileReport(file,func(_ packEntry,data,stored []byte)bool{
  if len(data)!=len(want[0])||len(stored)!=len(want[0]){t.Fatal("length")}
  accepted++;return true
 },func(code string,i int,_ packEntry,_ error){codes=append(codes,fmt.Sprintf("%s:%d",code,i))})
 if e==nil||len(codes)!=3||accepted!=23{t.Fatalf("diagnostic contract codes %v accepted %d error %v",codes,accepted,e)}
 fmt.Printf("DIAGNOSTIC128\t%v\t%d\n",codes,accepted)
}
