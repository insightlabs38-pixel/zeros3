package main

import(
 "bytes"
 "crypto/sha256"
 "os"
 "testing"
)

func TestMA1093SignedPacked(t *testing.T){
 t.Setenv("ZEROS3_PQ_WORKERS","4")
 for _,name:=range []string{"ma1089/fixtures/wide-v2-snappy.parquet","ma1089/fixtures/wide-v1-none.parquet","ma1080/fixtures/datapage_v2.snappy.parquet"}{
  raw,e:=os.ReadFile("../../"+name);mustOK(t,e)
  l:=newAuthLab(t)
  l.put("obj.parquet",raw)
  p:=l.migrate(AuthPolicy{Strategy:"forced",AllowRep:true,MinSaving:-10,MinObject:1,MinRepGroup:1,HardCodecs:true})
  if len(p.Plans)!=1||p.Plans[0].Form!="rep"{t.Fatal("not admitted",name,p.Plans)}
  rec,e:=l.s.authLoad(sha256.Sum256(raw));mustOK(t,e)
  src:=l.s.newRepSource(rec.Root.Descs,nil)
  c,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(rec.Root.Rep);mustOK(t,e)
  if c.Rep.Kind!=repKindParquet{t.Fatal("not Parquet",name)}
  src.close()
  l.reclaim()
  rd:=gf2SignedReader(t,l)
  if !bytes.Equal(rd("obj.parquet",0,0),raw){t.Fatal("signed whole differs",name)}
  for _,off:=range []int{0,len(raw)/8,len(raw)/3,len(raw)-min(4096,len(raw))}{
   n:=min(4096,len(raw)-off)
   if !bytes.Equal(rd("obj.parquet",off,n),raw[off:off+n]){t.Fatal("signed range differs",name,off)}
  }
  l.verifyOK("V2 single output assembly")
  l.close()
  t.Logf("fixture=%s stored=%d root=%x",name,len(raw),rec.Root.Rep)
 }
}

func TestMA1093V2Frames(t *testing.T) {
 for _,name:=range []string{"ma1080/fixtures/datapage_v2.snappy.parquet","ma1080/fixtures/page_v2_empty_compressed.parquet","ma1089/fixtures/wide-v2-snappy.parquet"}{
  f,e:=os.ReadFile("../../"+name);mustOK(t,e)
  rd:=bytes.NewReader(f)
  p,e:=repPQOpen(rd,int64(len(f)),repPQLimits{});mustOK(t,e)
  nPage:=0
  for _,g:=range p.RowGroups{for i:=range g.Chunks{
   c:=&g.Chunks[i]
   e=p.Pages(rd,c,func(pg *repPQPage,hdr []byte)error{
    if pg.Type!=repPQPageDataV2{return nil}
    nPage++
    raw,e:=repPQReadPayload(rd,pg);if e!=nil{return e}
    pos:=int(pg.DefLen)+int(pg.RepLen)
    cp:=repPQNewCompressor(c.Codec,repPQLimits{})
    body,cr:=raw[pos:],repPQCompRec{ID:repPQCompNone}
    if pg.IsComp{body,cr,e=cp.Analyze(body,int64(pg.Uncomp)-int64(pos));if e!=nil{return e}}
    own:=&repPQpageJob{s:&repPQSeg{Hdr:hdr,Page:pg},levels:raw[:pos],values:body,rec:cr}
    got,e:=repPQpageFinish(cp,own);if e!=nil{return e}
    if !bytes.Equal(got,bytes.Join([][]byte{hdr,raw},nil)){t.Fatal("V2 producer bytes changed",name,nPage)}
    return nil
   });mustOK(t,e)
  }}
  if nPage==0{t.Fatal("no V2 page sampled",name)}
  t.Logf("V2 file=%s exact-pages=%d",name,nPage)
 }
}
