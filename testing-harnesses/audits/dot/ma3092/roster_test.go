package roster

import (
    "fmt"
    "reflect"
    "testing"
)

type request struct {seg []segRecord}
type segment struct{}
type segUnitRef struct{ seg *segment }

func stock(req []request,unit segRecord)[]segRecord{
    var gathered []segRecord
    for _,r:=range req{gathered=append(gathered,r.seg...)}
    all:=make([]segRecord,0,len(gathered)+1)
    all=append(all,gathered...)
    return append(all,unit)
}
func stockControl(req []request,unit segRecord)[]segRecord{return stock(req,unit)}
func reserve(req []request,unit segRecord)[]segRecord{
    n:=1
    for _,r:=range req{n+=len(r.seg)}
    all:=make([]segRecord,0,n)
    for _,r:=range req{all=append(all,r.seg...)}
    return append(all,unit)
}
func spare(req []request,unit segRecord)[]segRecord{
    var gathered []segRecord
    for _,r:=range req{gathered=append(gathered,r.seg...)}
    if cap(gathered)>len(gathered) {return append(gathered,unit)}
    all:=make([]segRecord,0,len(gathered)+1)
    all=append(all,gathered...)
    return append(all,unit)
}
var arms=[]struct{name string;call func([]request,segRecord)[]segRecord}{
   {"stock",stock},{"same",stockControl},{"reserve",reserve},{"spare",spare},
}
func fixture(groups,width int,sparse bool)[]request{
    rs:=make([]request,groups)
    for i:=range rs{
        if sparse&&i%4!=0{continue}
        rs[i].seg=make([]segRecord,width)
        for j:=range rs[i].seg{
            v:=&rs[i].seg[j];v.data=[]byte(fmt.Sprint(i*257+j))
            v.sum[0]=byte(i);v.sum[1]=byte(j)
        }
    }
    return rs
}
func TestMA3092Exact(t *testing.T){
    n:=0
    unit:=segRecord{data:[]byte("publication unit"),unit:&segUnitRef{&segment{}}}
    for m:=0;m<48;m++{
        for width:=0;width<16;width++{
            q:=fixture(m,width,m%3==2)
            ref:=stock(q,unit)
            for _,a:=range arms{
                got:=a.call(q,unit)
                if !reflect.DeepEqual(ref,got){t.Fatal("inexact roster",a.name,m,width)}
                if got[len(got)-1].unit!=unit.unit{t.Fatal("unit descriptor identity changed")}
                if len(got)>1{
                    got[0].data[0]^=1
                    if reflect.DeepEqual(ref,got)==false{t.Fatal("payload alias changed")}
                    got[0].data[0]^=1
                    before:=q[0].seg[0].sum
                    got[0].sum[0]^=1
                    if q[0].seg[0].sum!=before||reflect.DeepEqual(ref,got){t.Fatal("descriptor aliases input")}
                }
                n++
            }
        }
    }
    t.Logf("MA3092 exact descriptor rosters=%d",n)
}
var out []segRecord
func BenchmarkMA3092(b *testing.B){
  unit:=segRecord{data:[]byte("unit"),unit:&segUnitRef{}}
  for _,p:=range []struct{n,w int;sparse bool}{{1,0,false},{1,2,false},{16,1,false},{32,2,false},{128,2,true},{128,2,false},{256,4,false}}{
     q:=fixture(p.n,p.w,p.sparse)
     for _,a:=range arms{
        name:=fmt.Sprintf("g%d-w%d-s%t/%s",p.n,p.w,p.sparse,a.name)
        b.Run(name,func(b *testing.B){b.ReportAllocs();for b.Loop(){out=a.call(q,unit)}})
     }
  }
}
