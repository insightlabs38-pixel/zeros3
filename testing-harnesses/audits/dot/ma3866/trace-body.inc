 type record struct{ pack int32; first,last int64 }
 for _, shape:=range shapes {
   if shape.name!="small" && shape.name!="spray-16KiB" && shape.name!="full-64KiB" {continue}
   for _,warm:=range []bool{false,true} {
     l.s.SetAuthorityCache(0)
     if warm {
       l.s.SetAuthorityCache(32<<20)
       ma3844Mode=0
       prime:=l.s.newAuthCtx()
       defer prime.close()
       b,_,e:=prime.body(sha,size,1);mustOK(t,e)
       var x [4]byte;mustOK(t,authReadFull(b,x[:],0))
       if !bytes.Equal(x[:],raw[:4]){t.Fatal("warm control")}
     }
     ma3844Mode=3
     ctx:=l.s.newAuthCtx()
     ctx.ranged=true
     ctx.sparse=true
     ctx.structuredRange=shape.short
     defer ctx.close()
     b,_,e:=ctx.body(sha,size,1);mustOK(t,e)
     seen:=make([]record,0,16)
     var traceMu sync.Mutex
     var traced,unpacked int64
     var sourceBytes int64
     repFetchObserver=func(sum [32]byte){
       traceMu.Lock(); defer traceMu.Unlock()
       loc,ok:=l.s.packLookup(sum)
       if !ok {unpacked++;return}
       rh:=l.s.packSnap().locEntry(sum,loc).recHdr()
       if int64(loc.off)<rh || loc.stored==0 {t.Error("invalid fixture packed extent");return}
       a,z:=int64(loc.off)-rh,int64(loc.off)+int64(loc.stored)
       seen=append(seen,record{loc.pack,a,z})
       traced+=z-a
     }
     repSourceObserver=func(st repReadStats,_ repCodecTrace){
       traceMu.Lock();defer traceMu.Unlock()
       sourceBytes+=st.StoredBytes
     }
     for i,p:=range shape.spans {
       seen=seen[:0];traced,unpacked,sourceBytes=0,0,0
       data:=make([]byte,p[1])
       mustOK(t,authReadFull(b,data,p[0]))
       if !bytes.Equal(data,raw[p[0]:p[0]+p[1]]){t.Fatal("exact structural bytes changed")}
       if traced!=sourceBytes {t.Fatalf("fixture trace not exact: pack extents sum %d want %d; unpacked %d",traced,sourceBytes,unpacked)}
       if warm && (len(seen)>0||unpacked>0){t.Fatal("warm decoded control touched source")}
       if !warm && i==0 && len(seen)==0 && unpacked==0{t.Fatal("cold source not exercised")}
       q:=make([]string,0,len(seen))
       for _,e:=range seen{q=append(q,fmt.Sprintf("%d:%d-%d",e.pack,e.first,e.last))}
       t.Logf("MA3866 trace family=%s warm=%t shape=%s ordinal=%d plain=%d wire=%d loose=%d %s",family,warm,shape.name,i,p[1],traced,unpacked,strings.Join(q,","))
     }
     repFetchObserver=nil
     repSourceObserver=nil
   }
 }
 t.Logf("MA3866 exact: %s packed source trace reconciled across cold and warm controls",family)
