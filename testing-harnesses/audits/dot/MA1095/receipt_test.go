package main

import(
 "bytes"
 "crypto/sha256"
 "os"
 "testing"
)

func TestMA1095BrotliV2(t *testing.T){
 f,e:=os.ReadFile("../fixture/v2-brotli.parquet");mustOK(t,e)
 l:=newAuthLab(t)
 l.put("v2.parquet",f)
 rd:=bytes.NewReader(f);pq,e:=repPQOpen(rd,int64(len(f)),repPQLimits{});mustOK(t,e)
 a:=repPQNewAnalyzer(rd,pq,repPQLimits{Hard:true})
 frames:=0
 for _,g:=range pq.RowGroups{for i:=range g.Chunks{
  c:=&g.Chunks[i]
  if c.Codec!=repPQCodecBrotli{continue}
  col:=pq.Columns[c.Col]
  spec:=repPQcolSpec{Phys:col.Phys,TypeLen:col.TypeLen,MaxDef:col.MaxDef}
  e:=pq.Pages(rd,c,func(p *repPQPage,hdr []byte)error{
   if p.Type!=repPQPageDataV2||!p.IsComp{return nil}
   raw,e:=repPQReadPayload(rd,p);if e!=nil{return e}
   lev,vals,prec,e:=a.readPage(c,p,spec);if e!=nil{return e}
   rebuilt,e:=repPQpageFinish(a.comp(c.Codec),&repPQpageJob{levels:lev,values:vals,rec:prec,s:&repPQSeg{Page:p,Hdr:hdr}})
   if e!=nil{return e}
   if !bytes.Equal(rebuilt,bytes.Join([][]byte{hdr,raw},nil)){t.Fatal("V2/Brotli producer bytes differ",frames)}
   frames++
   return nil
  });mustOK(t,e)
 }}
 if frames<20{t.Fatalf("V2/Brotli coverage too low: %d",frames)}
 out:=l.migrate(AuthPolicy{Strategy:"forced",AllowRep:true,MinSaving:-10,MinObject:1,MinRepGroup:1,HardCodecs:true})
 if len(out.Plans)!=1||out.Plans[0].Form!="rep"{t.Fatal("fixture not admitted natively",out.Plans)}
 rec,e:=l.s.authLoad(sha256.Sum256(f));mustOK(t,e)
 src:=l.s.newRepSource(rec.Root.Descs,nil)
 c,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(rec.Root.Rep);mustOK(t,e)
 if c.Rep.Kind!=repKindParquet{t.Fatal("not exact Parquet")}
 _,parsed,e:=repSCparseParquetRecipe(c);mustOK(t,e)
 n:=0
 for _,s:=range parsed.Segs{if s.Page!=nil&&s.Page.Type==repPQPageDataV2&&s.Kind==repPQSegData&&s.Comp>=repPQcompHard{n++}}
 if n<20{t.Fatal("insufficient reconstructed Brotli V2",n)}
 src.close()
 l.reclaim(); signed:=gf2SignedReader(t,l)
 if !bytes.Equal(signed("v2.parquet",0,0),f){t.Fatal("signed whole differs")}
 for _,at:=range []int{0,33,4031,len(f)/7,len(f)/2,len(f)-500}{
  n:=min(4096,len(f)-at)
  if !bytes.Equal(signed("v2.parquet",at,n),f[at:at+n]){t.Fatal("signed range differs",at)}
 }
 l.verifyOK("combined typed/Brotli/V2")
 l.close()
 t.Logf("real producer V2 plus Brotli frames=%d native hard segments=%d root=%x",frames,n,rec.Root.Rep)
}
