from pathlib import Path
import sys
a,b,c=map(Path,sys.argv[1:])
s=a.read_text().replace('MA3872','MA3894').replace('ma3872Wide','ma3894Wide')
s=s.replace('"runtime"','').replace('"fmt"','').replace('"time"','').replace('var ma3872Mode int','')
x=s.index('func TestMA3894ReconScratch')
s=s[:x]+'''func TestMA3894ExactWideRank(t *testing.T) {
    for _,n:=range []int{64,4095,4096,32768}{
      f:=ma3894Wide(n)
      for _,mode:=range []int{reconInterleave,reconPinsApart}{
        want:=f.ma3894ReferenceRank(mode,reconCluster)
        got:=f.layoutAs(mode,reconCluster)
        if !slices.Equal(want,got){t.Fatal("rank changed")}
      }
      t.Logf("MA3894 exact: %d rank matches both pin layouts",n)
    }
}

func TestMA3894RealPlan(t *testing.T){
 g1CDCSpecific(t,"cdcbaseline")
 lab:=b5Family(t)
 live:=b5Live(t,lab.s)
 p,e:=lab.s.planRecon(live,true);mustOK(t,e)
 q,e:=lab.s.planRecon(live,true);mustOK(t,e)
 if p.Records==0||p.Probes==0||!reflect.DeepEqual(p,q){t.Fatal("actual relocation plan changed on repeat")}
 lab.exact("stable real family")
 t.Log("MA3894 exact: real relocation family, surviving bytes and stable windows")
}
'''
src=c.read_text();x=src.index('func (f *reconFamily) layoutAs(');z=src.index('// crossCluster counts',x)
donor=src[x:z].replace('layoutAs','ma3894ReferenceRank')
s=s.replace('"encoding/binary"','"encoding/binary"\n "cmp"')
b.write_text(s+'\n'+donor)
