func TestMA3832ValidSplitGitPiece(t *testing.T) {
 f:=repGitFixtures(t)[0]
 src:=newRepMem()
 for _,b:=range f.Objects{src.put(b)}
 call,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(src.put(f.Root));mustOK(t,e)
 meta,parts,e:=gitTable(call);mustOK(t,e)
 r:=&repGTmreader{b:meta}
 if r.byte()!=repGTmetaMagic{t.Fatal("fixture recipe magic")}
 r.byte();r.uv(3);r.uv(1<<32)
 x:=r.byte()
 kind,mode,zc:=x&7,(x>>3)&1,(x>>4)&7
 if kind<1||kind>4||mode!=repGTModeZ{t.Fatal("fixture first piece not a full compressed object")}
 if zc==7{r.take(2)}
 r.uv(1<<40);pos:=r.pos
 if r.uv(1<<20)!=1||r.err!=nil{t.Fatal("fixture first entry not a single stream")}
 split:=append(binary.AppendUvarint(append([]byte(nil),meta[:pos]...),2),meta[r.pos:]...)
 first:=src.objs[parts[0].sha]
 if len(first)<=2{t.Fatal("native fixture stream too small")}
 k:=len(first)/2
 pair:=[]gitEntry{{sha:src.put(first[:k]),size:int64(k)},{sha:src.put(first[k:]),size:int64(len(first)-k)}}
 pair=append(pair,parts[1:]...)
 var out bytes.Buffer
 mustOK(t,repGitRebuildSeq(split,pair,func(id [32]byte)([]byte,error){
  got,ok:=src.objs[id];if !ok{return nil,errRepMissing}
  return got,nil
 },&out))
 if !bytes.Equal(out.Bytes(),f.Input){t.Fatal("valid multi-piece fallback changed Git bytes")}
}
