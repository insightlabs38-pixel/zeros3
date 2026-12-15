func TestMA3914SignedMultiBase(t *testing.T) {
 defer func(){ma3858Mode=0}()
 lab:=newAuthLab(t)
 type witness struct {data []byte;sha [32]byte}
 var ws [6]witness
 for i:=range ws {
  blocks:=repTestBlocks(24,26<<10,3914+int64(i/2))
  raw:=repTestCAR(blocks)
  if i%2==1{raw=repTestCARv2(raw,blocks)}
  key:=fmt.Sprintf("native-base-%d.car",i)
  lab.put(key,raw)
  local:=map[[32]byte][]byte{}
  root,_,e:=lab.s.repConstructMem(lab.man(key),bytes.NewReader(raw),nil,0,true,local)
  mustOK(t,e);rep,e:=unmarshalRep(local[root.Rep],repProdLimits);mustOK(t,e)
  if rep.Kind!=repKindCAR{t.Fatal("missing verified CAR base")}
  mustOK(t,lab.s.repStageMem(root,local))
  sha:=sha256Sum(raw);old,e:=lab.s.authLoad(sha);mustOK(t,e)
  gen:=uint64(1);if old!=nil{gen=old.Gen+1}
  b:=&authRecord{SHA:sha,Size:int64(len(raw)),Gen:gen,Form:authFormRep,Root:root}
  _,_,e=lab.s.authProveContext(context.Background(),b,nil,0);mustOK(t,e)
  mustOK(t,lab.s.authPublish(b))
  ws[i]=witness{raw,sha}
 }
 lab.s.SetAuthorityCache(0)
 signed:=gf2SignedReader(t,lab)
 for offset,shape:=range [][]int{{0,1},{0,2},{0,2,4}}{
  t.Run(fmt.Sprint(shape),func(t *testing.T){
    refs:=make([]xdBaseRef,0,len(shape))
    for _,i:=range shape{refs=append(refs,xdBaseRef{ws[i].sha,int64(len(ws[i].data))})}
    var prog,target []byte
    for i:=range 64{
     j:=i%len(shape)
     at:=2048+(i%4)*128
     prog=append(prog,1)
     prog=binary.AppendUvarint(prog,uint64(j))
     prog=binary.AppendUvarint(prog,uint64(at))
     prog=binary.AppendUvarint(prog,128)
     target=append(target,ws[shape[j]].data[at:at+128]...)
    }
    prog=append(prog,0,1,byte(47+offset))
    target=append(target,byte(47+offset))
    key:=fmt.Sprintf("descendant-%d",offset)
    lab.put(key,target)
    h:=sha256Sum(target)
    blob:=df106Envelope(int64(len(target)),h,refs,[]int64{int64(len(target))},[][]byte{prog})
    pieces,e:=lab.s.authWritePieces(context.Background(),blob);mustOK(t,e)
    old,e:=lab.s.authLoad(h);mustOK(t,e)
    gen:=uint64(1);if old!=nil{gen=old.Gen+1}
    apply:=&authRecord{SHA:h,Size:int64(len(target)),Gen:gen,Form:authFormDelta,Depth:1,Bases:refs,Pieces:pieces}
    ma3858Mode=0
    _,_,e=lab.s.authProveContext(context.Background(),apply,nil,0);mustOK(t,e)
    mustOK(t,lab.s.authPublish(apply))
    for _,mode:=range []int{0,3,4,5,6} {
      ma3858Mode=mode
      ctx:=lab.s.newAuthCtx()
      ctx.ranged,ctx.sparse,ctx.structuredRange=true,true,true
      b,_,e:=ctx.body(h,int64(len(target)),1);mustOK(t,e)
      got:=make([]byte,len(target)-1)
      mustOK(t,authReadFull(b,got,0))
      if !bytes.Equal(got,target[:len(got)]){t.Fatal("direct descendant bytes")}
      var held int
      for _,i:=range shape {
        b,ok:=ctx.open[ws[i].sha].(*authRepBody)
        if !ok{t.Fatal("native base not exercised")}
        held+=cap(b.ma3858Data)
      }
      shared:=cap(ctx.ma3878Data)+cap(ctx.ma3898Data)
      if shared>256<<10{t.Fatal("extent capacity")}
      t.Logf("MA3914 price shape=%d mode=%d fetch=%d held-per=%d held-total=%d",offset,mode,ctx.fetched,held,shared)
      ctx.close()
      rr,fb:=lab.s.auth.rangeReads.Load(),lab.s.auth.fallbacks.Load()
      if out:=signed(key,0,len(target)-1);!bytes.Equal(out,target[:len(target)-1]){t.Fatal("signed clipped native bytes")}
      if out:=signed(key,0,0);!bytes.Equal(out,target){t.Fatal("signed whole native bytes")}
      if lab.s.auth.rangeReads.Load()-rr!=1||lab.s.auth.fallbacks.Load()!=fb{t.Fatal("signed serving bypassed authority")}
    }
    t.Logf("MA3914 exact: proved signed descendant scope %d",offset)
  })
 }
}
