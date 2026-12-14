package main

import (
    "bytes"
    "fmt"
    "slices"
    "testing"
)
type ma3308Counts struct{finished,steps,unique,bodyBytes,allChunks,missing,fileHandles int}

func TestMA3308AuthorityRecentRetention(t *testing.T){
    defer ma3308Observe.Store(nil)
    defer ma3308Compact.Store(false)
    defer ma3308DropBody.Store(false)
    src,cur,newDest:=df99Chains(t,36)
    var pin syncStats
    var defaultVersions map[string]int
    for arm:=range 5{
        ma3308DropBody.Store(arm==1||arm==3)
        ma3308Compact.Store(arm==2||arm==3)
        dst:=newDest(true)
        initial:=map[string]int{}
        for k:=range cur{initial[k]=df88Versions(dst.s,k)}
        var peak ma3308Counts
        inspect:=func(i int, rr []ma3308Recent){
            c:=ma3308Counts{finished:i+1}
            for _,r:=range rr{
                c.unique+=len(r.unique)
                if s:=r.retained;s!=nil{
                    c.steps++
                    c.allChunks+=len(s.p.desc.Chunks)+len(s.p.plan.ordered)
                    c.missing+=len(s.p.missing)
                    if q:=s.prep;q!=nil{
                        c.bodyBytes+=cap(q.body)
                        if q.file!=nil {c.fileHandles++}
                    }
                }
            }
            if i+1==authReplLookahead {peak=c}
        }
        ma3308Observe.Store(&inspect)
        res,batches,attempts:=df99Replicate(t,src,dst,32,nil,nil)
        ma3308Observe.Store(nil)
        if !res.OK()||res.Replicated!=len(cur)||len(attempts)==0||!slices.IsSorted(attempts)||batches==0{
            t.Fatal("did not use real ordered batches",res,batches,len(attempts))
        }
        versions:=map[string]int{}
        for k,w:=range cur{
            _,got,e:=dst.s.GetObject("b",k)
            mustOK(t,e)
            if !bytes.Equal(got,w){t.Fatal("wrong destination bytes",k)}
            versions[k]=df88Versions(dst.s,k)-initial[k]
            if versions[k]!=1{t.Fatal("wrong newly published version count",k,versions[k])}
        }
        rerun,b,a:=df99Replicate(t,src,dst,32,nil,nil)
        if !rerun.OK()||rerun.Stats.Unchanged!=len(cur)||b!=0||len(a)!=0{t.Fatal("wrong idempotent rerun",rerun,b,a)}
        if arm==0{
            pin,defaultVersions=res.Stats,versions
        }else{
            if pin!=res.Stats{t.Fatalf("published stats differ:\nstock %+v\narm %d %+v",pin,arm,res.Stats)}
            for k,n:=range versions{if n!=defaultVersions[k]{t.Fatal("version totals diverged",k)}}
        }
        if peak.finished!=32||peak.unique==0||peak.fileHandles!=0{t.Fatalf("missing 32-step cut: %+v",peak)}
        if arm==2||arm==3 {
            if peak.steps!=0||peak.bodyBytes!=0||peak.missing!=0{t.Fatalf("compact ring retained a step: %+v",peak)}
        }else if peak.steps!=32||peak.allChunks==0 || arm==1&&peak.bodyBytes!=0 || arm!=1&&peak.bodyBytes==0{
            t.Fatalf("unexpected warm retention arm %d: %+v",arm,peak)
        }
        t.Logf("MA3308 exact arm=%d finished=%d retained_steps=%d unique=%d body_bytes=%d other_chunks=%d missing=%d versions=%d imports=%d batches=%d",
            arm,peak.finished,peak.steps,peak.unique,peak.bodyBytes,peak.allChunks,peak.missing,len(versions),len(attempts),batches)
    }
}

func TestMA3308RecentStaleMatrix(t *testing.T){
    for _,compact:=range []bool{false,true}{
        ma3308Compact.Store(compact)
        defer ma3308Compact.Store(false)
        for w:=range 16{
            n:=3+w%5
            r:=make([]ma3308Recent,n)
            for j:=w;j<w+n;j++{
                p:=&authReplStep{}
                p.p.plan.unique=[]syncChunkDescriptor{{SHA256:fmt.Sprint(j%5),Length:int64(j)}}
                if j%4==0{p.err=fmt.Errorf("failed-%d",j)}
                r[j%n]=p.ma3308Retired()
            }
            for key:=range 5{
                for epoch:=w-2;epoch<=w+n;epoch++{
                    next:=&authReplStep{epoch:epoch}
                    next.p.missing=map[string]bool{fmt.Sprint(key):true}
                    expected:=false
                    for k:=max(w,epoch);k<w+n;k++{
                        if k%4!=0&&k%5==key{expected=true}
                    }
                    if next.stale(r,w+n)!=expected{t.Fatal("stale decision changed",compact,w,key,epoch)}
                }
            }
        }
        t.Logf("MA3308 exact variant=%t stale ring matrix",compact)
    }
}
