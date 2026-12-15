func TestMA3838SignedPublicCAR(t *testing.T) {
 for _,name:=range []string{"sample-v1.car","sample-wrapped-v2.car","sample-v2-indexless.car"}{
  t.Run(name,func(t *testing.T){
   raw,e:=os.ReadFile(filepath.Join(os.Getenv("MA3838_ASSETS"),name));mustOK(t,e)
   l:=newAuthLab(t)
   l.put(name,raw)
   local:=map[[32]byte][]byte{}
   root,_,e:=l.s.repConstructMem(l.man(name),bytes.NewReader(raw),nil,0,true,local);mustOK(t,e)
   r,e:=unmarshalRep(local[root.Rep],repProdLimits);mustOK(t,e)
   if r.Kind!=repKindCAR{t.Fatal("public CAR fell back from native layout")}
   mustOK(t,l.s.repStageMem(root,local))
   sha:=sha256Sum(raw);previous,e:=l.s.authLoad(sha);mustOK(t,e)
   gen:=uint64(1);if previous!=nil{gen=previous.Gen+1}
   rec:=&authRecord{SHA:sha,Gen:gen,Size:int64(len(raw)),Form:authFormRep,Root:root}
   _,_,e=l.s.authProveContext(context.Background(),rec,nil,0);mustOK(t,e);mustOK(t,l.s.authPublish(rec))
   read:=gf2SignedReader(t,l)
   beforeR,beforeF:=l.s.auth.rangeReads.Load(),l.s.auth.fallbacks.Load()
   for _,off:=range []int{0,len(raw)/3,len(raw)-1024,len(raw)-128}{
    if got:=read(name,off,64);!bytes.Equal(got,raw[off:off+64]){t.Fatal("signed CAR clip differs")}
   }
   if got:=read(name,0,0);!bytes.Equal(got,raw){t.Fatal("signed whole CAR differs")}
   if l.s.auth.rangeReads.Load()-beforeR!=4||l.s.auth.fallbacks.Load()!=beforeF{t.Fatal("signed control did not exercise the native ranges")}
  })
 }
}
