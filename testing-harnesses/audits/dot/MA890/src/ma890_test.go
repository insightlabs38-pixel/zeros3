package main
import (
 "bytes"
 "crypto/sha256"
 "os"
 "slices"
 "testing"
)
func TestMA890SSTFailurePrefixDistribution(t *testing.T) {
 for _,name:=range []string{"wide_snappy","curl_curl-8_15_0_4096","jq_jq-1.7_16384","nginx_release-1.28.0_16384"}{
  t.Run(name,func(t *testing.T){
   data,e:=os.ReadFile("../data/"+name+".sst");mustOK(t,e)
   l:=newAuthLab(t);l.put("x",data);man:=l.man("x")
   var refID [32]byte
   var ref []repSSID
   for arm:=range 2 {
    ma890Enabled.Store(arm==1);ma890Tally=[4]ma890DiffStats{}
    root,_,e:=l.s.repConstructAt(man,nil,nil,0,true);mustOK(t,e)
    src:=l.s.newRepSource(root.Descs,nil)
    call,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(root.Rep);mustOK(t,e)
    raw,e:=repSCsstRecipe(call);mustOK(t,e)
    rec,e:=repSSParseRecipe(raw,repStructuredSSTLimits());mustOK(t,e)
    if arm==0 {refID=root.Rep;ref=slices.Clone(rec.Digests)}else{
     if root.Rep!=refID || !slices.Equal(ref,rec.Digests){t.Fatal("diagnostic changed recipe identity")}
     d:=sha256.Sum256(data);h:=sha256.New()
     mustOK(t,repSSDecode(h,raw,func(id repSSID)([]byte,error){return call.structuredGet(id)},repStructuredSSTLimits()))
     if !bytes.Equal(h.Sum(nil),d[:]){t.Fatal("source body changed")}
     for i:=1;i<=3;i++ {
      q:=ma890Tally[i]
      if q.attempts!=q.matched+q.failed {t.Fatal("wrong diagnostic coverage")}
      t.Logf("MA890 name=%s pred=%d attempts=%d matched=%d failed=%d failure_produced=%d failure_prefix=%d lt16=%d lt32=%d lt64=%d lt128=%d lt256=%d",name,i,q.attempts,q.matched,q.failed,q.produced,q.prefix,q.low[0],q.low[1],q.low[2],q.low[3],q.low[4])
     }
    }
    src.close()
   }
  })
 }
 ma890Enabled.Store(false)
}
