func TestMA3868IndexArms(t *testing.T) {
 defer func(){ma3868Mode=0}()
 for _,wide:=range []bool{false,true}{
  for _,codec:=range []uint64{carIdxSorted,carIdxMultihash}{
   n,pc:=1800,5
   if wide {n,pc=100,65}
   rep:=&carRep{indexCodec:codec,refs:make([]carRef,0,n)}
   rep.prefixes=[][]byte{{0x12,0x20},{1,0x55,0x12,0x20},{1,0x55,0,0x20},{1,0x55,0x16,0x20},{1,0x71,0x12,0x20}}
   for i:=len(rep.prefixes);i<pc;i++{rep.prefixes=append(rep.prefixes,[]byte{1,byte(i),0x12,0x20})}
   identity:=[]byte{1,0x55,0,2,'x','y'}
   rawSHA:=append([]byte{1,0x55,0x12,32},make([]byte,32)...)
   for i:=range n{
    key:=sha256Sum([]byte(fmt.Sprintf("%d",i%43)))
    r:=carRef{sum:key,length:int64(290+(i%3)),derived:true,prefix:i%pc}
    if i%9==0{r.derived=false;r.cid=identity}
    if i%11==0{r.derived=false;r.cid=rawSHA}
    rep.refs=append(rep.refs,r)
   }
   ma3868Mode=0;want:=rep.buildDerivedIndex()
   rounds:=7;if testRace{rounds=2}
   for j:=range rounds{
    for _,arm:=range []int{(j%2)*2,((j+1)%2)*2}{
      ma3868Mode=arm
      var a,b runtime.MemStats
      runtime.ReadMemStats(&a);start:=time.Now()
      got:=rep.buildDerivedIndex()
      ns:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&b)
      if !bytes.Equal(want,got){t.Fatal("exact index differs")}
      t.Logf("MA3868 index n=%d unique-prefixes=%d codec=%x round=%d arm=%d ns=%d alloc=%d mallocs=%d",n,pc,codec,j,arm,ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs)
    }
   }
  }
 }
 t.Log("MA3868 exact: mixed CID versions, identity exclusion, duplicate keys and prefix-cap fallback")
}
