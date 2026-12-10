package main

import(
 "bytes"
 "crypto/sha256"
 "os"
 "testing"
)

func TestMA1094SignedPacked(t *testing.T){
 t.Setenv("ZEROS3_PQ_WORKERS","4")
 for _,name:=range []string{"ma863/source/testdata/p7/pa_brotli.parquet","ma863/source/testdata/p7/pa_brotli_q6.parquet","ma863/source/testdata/p7/pa_lz4_raw.parquet"}{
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
  l.verifyOK("bounded Brotli traced staging")
  l.close()
  t.Logf("fixture=%s stored=%d root=%x",name,len(raw),rec.Root.Rep)
 }
}
