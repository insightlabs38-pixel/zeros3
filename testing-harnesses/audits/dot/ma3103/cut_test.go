package queuecut

import (
    "fmt"
    "math/rand/v2"
    "testing"
)

type rootCommitReq struct{
   lead chan struct{}
   seg []segRecord
}
type segment struct{}
type segUnitRef struct{}
type Store struct{ txn bool }
func (s *Store)txnOn()bool{return s.txn}
var txnGroupMaxBytes int

func (s *Store) same(q []*rootCommitReq) int {return s.rootGroupCut(q)}
func (s *Store) req(q []*rootCommitReq) int {
    if txnGroupMaxBytes<=0 || !s.txnOn(){return len(q)}
    i,total:=0,0
    for ;i<len(q);i++{
        r:=q[i]
        if i>0 && r.lead!=nil && total>0{break}
        for _,rec:=range r.seg{total+=len(rec.data)}
    }
    start:=i
    for ;i<len(q);i++{
        r:=q[i]
        if r.lead!=nil{start=i}
        for _,rec:=range r.seg{total+=len(rec.data)}
        if total>txnGroupMaxBytes{return start}
    }
    return len(q)
}
func (s *Store) record(q []*rootCommitReq) int {
    if txnGroupMaxBytes<=0 || !s.txnOn(){return len(q)}
    i,total:=0,0
    for ;i<len(q);i++{
        r:=q[i]
        if i>0 && r.lead!=nil && total>0{break}
        for _,rec:=range r.seg{total+=len(rec.data)}
    }
    start:=i
    for ;i<len(q);i++{
        r:=q[i]
        if r.lead!=nil{start=i;if total>txnGroupMaxBytes{return start}}
        for _,rec:=range r.seg{
            total+=len(rec.data)
            if total>txnGroupMaxBytes{return start}
        }
    }
    return len(q)
}
var choices=[]struct {name string; f func(*Store,[]*rootCommitReq)int}{
    {"stock",(*Store).rootGroupCut},{"same",(*Store).same},{"req",(*Store).req},{"record",(*Store).record},
}
func requests(r *rand.Rand,n,group,width,density int)[]*rootCommitReq{
    q:=make([]*rootCommitReq,n)
    lead:=make(chan struct{})
    body:=make([]byte,4096)
    for i:=range q{
        a:=new(rootCommitReq)
        if i==0||r.IntN(group)==0{a.lead=lead}
        if r.IntN(100)<density{a.seg=make([]segRecord,r.IntN(width+1))}
        for j:=range a.seg{a.seg[j].data=body[:r.IntN(len(body)+1)]}
        q[i]=a
    }
    return q
}
func TestMA3103Exact(t *testing.T) {
    rng:=rand.New(rand.NewPCG(3103,852))
    n:=0
    for i:=0;i<2000;i++{
        q:=requests(rng,rng.IntN(300),1+rng.IntN(32),rng.IntN(24),rng.IntN(101))
        for _,bound:=range []int{-1,0,1,i%(128<<10),(i*53)%(130<<10)}{
            txnGroupMaxBytes=bound
            for _,enabled:=range []bool{false,true}{
                s:=Store{txn:enabled}
                want:=s.rootGroupCut(q)
                for _,a:=range choices{
                    got:=a.f(&s,q)
                    if want!=got{t.Fatalf("cut differs: scenario=%d limit=%d txn=%t arm=%s stock=%d candidate=%d",i,bound,enabled,a.name,want,got)}
                }
                n++
            }
        }
    }
    t.Logf("MA3103 exact cut controls=%d",n)
}
var end int
func BenchmarkMA3103(b *testing.B){
    s:=Store{txn:true}
    for _,p:=range []struct{name string;n,group,width,density,cap int}{
        {"single",1,8,3,100,32<<10},{"no-records",1024,8,0,100,1<<20},{"sparse",512,8,4,8,1<<20},
        {"mixed",128,4,8,40,1<<20},{"dense",256,4,16,100,3<<20},
        {"tight",256,4,16,100,192<<10},{"single-sub",256,1<<28,16,100,3<<20},
    }{
        txnGroupMaxBytes=p.cap
        q:=requests(rand.New(rand.NewPCG(3103,17)),p.n,p.group,p.width,p.density)
        for _,a:=range choices {
            b.Run(fmt.Sprintf("%s/%s",p.name,a.name),func(b *testing.B){b.ReportAllocs();for b.Loop(){end=a.f(&s,q)}})
        }
    }
}
