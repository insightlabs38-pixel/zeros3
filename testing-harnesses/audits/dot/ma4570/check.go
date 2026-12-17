package main

import (
 "bytes"
 "crypto/sha256"
 "crypto/subtle"
 "encoding/binary"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "testing"
)

type parityRead4570 struct{
 r io.ReaderAt
 lostLo,lostHi int64
 bytes int64
 calls int
}
func (p *parityRead4570) ReadAt(dst []byte,off int64)(int,error){
 if off<p.lostHi&&off+int64(len(dst))>p.lostLo{return 0,fmt.Errorf("fixture member absent")}
 n,e:=p.r.ReadAt(dst,off)
 p.bytes+=int64(n);p.calls++
 return n,e
}

func reconstruct4570(data,parity *parityRead4570, off int64, n int, expected [32]byte)([]byte,error){
 // This experiment deliberately admits only output wholly within the
 // first complete stripe and one absent member. Other cases use full repair.
 rel:=off%packParityBlock
 member:=off/packParityBlock
 if off<0||member>=packParityMembers||n<=0||rel+int64(n)>packParityBlock||
    data.lostLo!=member*packParityBlock||data.lostHi-data.lostLo!=packParityBlock {
  return nil,fmt.Errorf("unsupported stripe")
 }
 out:=make([]byte,n)
 pos:=int64(lenPackParityHeader+packParityMembers*sha256.Size)+rel
 if _,e:=parity.ReadAt(out,pos);e!=nil{return nil,e}
 buf:=make([]byte,n)
 for i:=int64(0);i<packParityMembers;i++{
  if i==member{continue}
  if _,e:=data.ReadAt(buf,i*packParityBlock+rel);e!=nil{return nil,e}
  subtle.XORBytes(out,out,buf)
 }
 if sha256.Sum256(out)!=expected{return nil,fmt.Errorf("reconstructed bytes fail the authenticated output digest")}
 return out,nil
}

func TestMA4570RealParityRangeProof(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 work:=t.TempDir()
 s,e:=OpenStore(work);must(e)
 defer s.Close()
 b,e:=s.newPackBuilder(tierHot,nil,180);must(e)
 defer b.Abort()
 for i:=0;i<160;i++{
  x:=make([]byte,64<<10)
  for j:=range x{x[j]=byte(j*61+j/11+i*3)}
  binary.LittleEndian.PutUint32(x[:4],uint32(i))
  b.addEncoded(sha256.Sum256(x),len(x),x,packCodecRaw)
 }
 path,entries,e:=b.Finish();must(e)
 defer os.Remove(path)
 f,e:=os.Open(path);must(e);defer f.Close()
 st,e:=f.Stat();must(e)
 if st.Size()<packParityStripe{t.Fatal("fixture must have one complete stripe")}
 packID:=fmt.Sprintf("%x",b.sum)
 wire,e:=buildRemoteReadIndex(f,st.Size(),packID,0);must(e)
 stub:=filepath.Join(work,"test-authenticated.stub")
 header:=make([]byte,packHeaderSize)
 _,e=f.ReadAt(header,0);must(e)
 must(os.WriteFile(stub,append(header,wire...),0600))
 rb:=&remoteBody{side:remoteSidecar{ReadIndexBytes:int64(len(wire)),ReadIndexSHA256:fmt.Sprintf("%x",sha256.Sum256(wire)),ID:packID}}
 idx:=rb.readIndex(stub)
 if idx==nil{t.Fatal("native read index did not verify")}
 var side bytes.Buffer
 p,e:=encodePackParity(io.NewSectionReader(f,0,st.Size()),st.Size(),packID,&side);must(e)
 if p.SidecarBytes!=int64(side.Len()){t.Fatal("wrong parity bytes",p)}
 valid:=0
 var input,sideInput,logical int64
 for _,en:=range entries{
  o:=int64(en.off)
  if o>=packParityStripe {break}
  ent,ok:=idx.find(en.off)
  if !ok||ent.kind!=remoteReadRaw{t.Fatal("expected raw record proof")}
  g1,count:=rawGrid(o,int64(en.logical),idx.align,idx.rawLog)
  if int64(len(ent.data))!=count*sha256.Size{t.Fatal("wrong digest table length")}
  for k:=int64(0);k<count;k++{
   lo:=o
   if k>0{lo=g1+(k-1)<<idx.rawLog}
   hi:=min(o+int64(en.logical),g1+k<<idx.rawLog)
   member:=lo/packParityBlock
   if member>=packParityMembers||hi<=lo||hi>(member+1)*packParityBlock{continue}
   if lo%packParityBlock>4<<16&&lo%packParityBlock<7<<16{continue}
   want:=make([]byte,hi-lo);_,e=f.ReadAt(want,lo);must(e)
   h:=[32]byte(ent.data[k*sha256.Size:])
   d:=&parityRead4570{r:f,lostLo:member*packParityBlock,lostHi:(member+1)*packParityBlock}
   c:=&parityRead4570{r:bytes.NewReader(side.Bytes())}
   got,e:=reconstruct4570(d,c,lo,len(want),h);must(e)
   if !bytes.Equal(got,want)||d.calls!=packParityMembers-1||c.calls!=1{t.Fatal("native repair or physical read shape differs",valid)}
   if valid==0 {
    wrong:=h;wrong[0]^=1
    bd:=&parityRead4570{r:f,lostLo:d.lostLo,lostHi:d.lostHi}
    bp:=&parityRead4570{r:bytes.NewReader(side.Bytes())}
    if out,e:=reconstruct4570(bd,bp,lo,len(want),wrong);e==nil||out!=nil {
     t.Fatal("a different output certificate was accepted")
    }
   }
   input+=d.bytes;sideInput+=c.bytes;logical+=int64(len(got))
   valid++
  }
 }
 if valid<200 {t.Fatal("too few actual proof blocks",valid)}
 t.Logf("MA4570 exact_blocks=%d verified_output=%d data_reads=%d parity_reads=%d all_helpers=%d",valid,logical,input,sideInput,input+sideInput)
 if input+sideInput!=logical*packParityMembers{t.Fatal("unexpected helper bytes")}
}
