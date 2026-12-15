
func TestMA3558CurrentOwnerMethodCosts(t *testing.T){
 rounds,reps:=4,12
 for _,shape:=range []struct{name string; psize,stride,pmarker,limit int; umarker string}{
  {"dense-part32",10000,1,0,32,""},
  {"late-part",10000,1,8800,1000,""},
  {"wide-upload-tail",0,0,0,1000,"account-30/00500/file"},
  {"wide-upload-first",0,0,0,1000,"*"},
 } {
  t.Run(shape.name,func(t *testing.T){
   var check func(bool)
   if shape.psize>0{
    s:=ma2410Upload(shape.psize,shape.stride)
    want,e:=s.ma2410StockPage("b","k","u",shape.pmarker,shape.limit);mustOK(t,e)
    check=func(on bool){
     var got listPartsPage;var e error
     if on {got,e=s.ListPartsPage("b","k","u",shape.pmarker,shape.limit)}else{got,e=s.ma2410StockPage("b","k","u",shape.pmarker,shape.limit)}
     mustOK(t,e)
     if len(got.parts)!=len(want.parts)||got.truncated!=want.truncated||got.nextPartNumberMarker!=want.nextPartNumberMarker{t.Fatal("method page changed")}
    }
   }else{
    s:=ma2411Uploads(65536)
    m:=shape.umarker
    id:="00033000"
    if m=="*"{m,id="",""}
    want,e:=s.ma2411StockMultipartUploads("b","","",m,id,shape.limit);mustOK(t,e)
    check=func(on bool){
     var got listMultipartUploadsPage;var e error
     if on {got,e=s.ListMultipartUploads("b","","",m,id,shape.limit)}else{got,e=s.ma2411StockMultipartUploads("b","","",m,id,shape.limit)}
     mustOK(t,e)
     if !reflect.DeepEqual(got,want){t.Fatal("upload listing page changed")}
    }
   }
   for r:=0;r<rounds;r++{for _,m:=range []int{r%2,1-r%2}{
    var a,b runtime.MemStats
    runtime.ReadMemStats(&a);st:=time.Now()
    for i:=0;i<reps;i++{check(m!=0)}
    ns:=time.Since(st).Nanoseconds();runtime.ReadMemStats(&b)
    t.Logf("MA3558 price shape=%s r=%d mode=%d ns=%d alloc=%d reps=%d",shape.name,r,m,ns,b.TotalAlloc-a.TotalAlloc,reps)
   }}
  })
 }
 t.Log("MA3558 exact: current-owner bounded part and upload pagination oracles")
}
