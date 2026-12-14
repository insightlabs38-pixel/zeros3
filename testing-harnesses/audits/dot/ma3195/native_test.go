package main

import (
 "bytes"
 "compress/flate"
 "io"
 "sync"
 "testing"
)
func TestMA3195CheckedInflaterConcurrent(t *testing.T) {
 var raw [][]byte
 var packed [][]byte
 for i:=0;i<12;i++{
  n:=i*6723+31
  b:=append(b5Text(uint64(1800+i),n),genRandomBytes(int64(40+i),800+i)...)
  var z bytes.Buffer
  w,e:=flate.NewWriter(&z,flate.BestSpeed);mustOK(t,e)
  _,e=w.Write(b);mustOK(t,e);mustOK(t,w.Close())
  raw=append(raw,b);packed=append(packed,z.Bytes())
 }
 var group sync.WaitGroup
 var results [12]error
 for i:=range raw{
  group.Add(1)
  go func(){
   defer group.Done()
   for j:=0;j<24;j++ {
    slot:=(i+j)%len(raw)
    b,e:=rgPlanInflate(packed[slot])
    if e!=nil{results[i]=e;return}
    if !bytes.Equal(raw[slot],b){results[i]=io.ErrUnexpectedEOF;return}
   }
  }()
 }
 group.Wait()
 for _,e:=range results{mustOK(t,e)}
 t.Log("MA3195 exact independently decoded payloads=288 with concurrent reader reuse")
}
