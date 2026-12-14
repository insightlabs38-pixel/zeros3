package main

import (
    "crypto/sha256"
    "encoding/hex"
    "errors"
    "fmt"
    "reflect"
    "runtime"
    "strings"
    "syscall"
    "testing"
    "time"
)

func ma3085CPU() int64{
    var r syscall.Rusage
    if err:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);err!=nil{panic(err)}
    return r.Utime.Nano()+r.Stime.Nano()
}

type ma3085Root struct{ uuid string; hash [32]byte; man manifestV1 }
type ma3085History struct{sha string;reason string;size int64;relative uint64}
type ma3085View struct{current string;history []ma3085History}

func TestMA3085MixedHistory(t *testing.T){
    defer ma3085Arm.Store(0)
    orders:=[5][3]uint32{{0,1,2},{2,0,1},{1,2,0},{0,2,1},{2,1,0}}
    var total int
    for _,shape:=range []string{"new-only","wide-short","wide-long","same-key-long"}{
        for rep,order:=range orders{
            var oracle map[string]ma3085View
            var firstErrs []string
            // Compare against stock, independent of its position in the time pairing.
            recorded:=make(map[uint32]map[string]ma3085View)
            errs:=make(map[uint32][]string)
            for _,arm:=range order{
                ma3085Arm.Store(0)
                dir:=t.TempDir()
                s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)}
                must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
                must(s.CreateBucket("bkt"))
                must(s.CreateBucket("source"))
                payloads:=[][]byte{[]byte("source one bytes"),[]byte("source two bytes"),[]byte("source three bytes")}
                roots:=make([]ma3085Root,len(payloads))
                for i,p:=range payloads {
                    key:=fmt.Sprint(i)
                    _,e:=s.PutObject("source",key,p,"",nil);must(e)
                    entry,man,e:=s.HeadObject("source",key);must(e)
                    roots[i]=ma3085Root{entry.manifestUUID,entry.manifestSHA256,man}
                }
                keys:=make([]string,320)
                stem:="head/"
                if shape=="wide-long"||shape=="same-key-long"{stem+=strings.Repeat("branch/",74)}
                for i:=range keys{keys[i]=fmt.Sprintf("%s%04d",stem,i)}
                if shape=="same-key-long"{keys=keys[:20]}
                if shape!="new-only"{
                    for _,k:=range keys{_,e:=s.PutObject("bkt",k,payloads[0],"",nil);must(e)}
                }
                s.journal.mu.Lock()
                beforeSeq:=s.journal.nextSeq-1
                s.journal.mu.Unlock()
                requests:=make([]rootCommitReq,0,4*len(keys)+16)
                for i,k:=range keys{
                    a:=roots[1+i%2];b:=roots[2-i%2]
                    if shape=="new-only" {
                        requests=append(requests,rootCommitReq{bucket:"bkt",key:k,manUUID:a.uuid,manSHA:a.hash,man:a.man})
                        continue
                    }
                    requests=append(requests,rootCommitReq{bucket:"bkt",key:k,deleteRoot:true})
                    if i%5==0{requests=append(requests,rootCommitReq{bucket:"bkt",key:k,deleteRoot:true})}
                    requests=append(requests,rootCommitReq{bucket:"bkt",key:k,manUUID:a.uuid,manSHA:a.hash,man:a.man})
                    requests=append(requests,rootCommitReq{bucket:"bkt",key:k,manUUID:b.uuid,manSHA:b.hash,man:b.man,
                       check:func(cur *objectEntry,exists bool)error{if !exists||cur==nil{return errors.New("speculative predecessor missing")};return nil}})
                    if i%6==0{requests=append(requests,rootCommitReq{bucket:"bkt",key:k,manUUID:b.uuid,manSHA:b.hash,man:b.man,
                       check:func(*objectEntry,bool)error{return errors.New("intentional condition rejection")}})}
                    if shape=="same-key-long" {
                        requests=append(requests,rootCommitReq{bucket:"bkt",key:k,deleteRoot:true},
                          rootCommitReq{bucket:"bkt",key:k,manUUID:a.uuid,manSHA:a.hash,man:a.man},
                          rootCommitReq{bucket:"bkt",key:k,manUUID:b.uuid,manSHA:b.hash,man:b.man})
                    }
                }
                reqs:=make([]*rootCommitReq,len(requests))
                for i:=range requests{reqs[i]=&requests[i]}
                ma3085Arm.Store(arm)
                runtime.GC()
                var before,after runtime.MemStats
                runtime.ReadMemStats(&before);c:=ma3085CPU();start:=time.Now()
                s.submitRootCommits(reqs)
                dt,cpu:=time.Since(start),ma3085CPU()-c
                runtime.ReadMemStats(&after)
                for _,r:=range reqs{
                    msg:="nil"
                    if r.err!=nil{msg=r.err.Error()}
                    errs[arm]=append(errs[arm],msg)
                }
                t.Logf("MA3085_PAIR shape=%s rep=%d arm=%d members=%d cpu=%d wall=%d bytes=%d allocs=%d",
                    shape,rep,arm,len(reqs),cpu,dt.Nanoseconds(),after.TotalAlloc-before.TotalAlloc,after.Mallocs-before.Mallocs)
                view:=func(s *Store) map[string]ma3085View{
                    got:=map[string]ma3085View{}
                    for _,k:=range keys{
                        history,head,e:=s.ListVersions("bkt",k);must(e)
                        if head==nil{t.Fatal("expected final current root")}
                        _,data,e:=s.GetObject("bkt",k);must(e)
                        h:=sha256.Sum256(data)
                        v:=ma3085View{current:hex.EncodeToString(h[:])}
                        for _,x:=range history{
                            m,e:=s.readVerifiedManifest(x.manifestUUID,x.manifestSHA256);must(e)
                            raw,e:=s.readManifestRange(m,byteRange{start:0,end:x.size-1});must(e)
                            digest:=sha256.Sum256(raw)
                            sum:=hex.EncodeToString(digest[:])
                            if sum!=m.ObjectSHA256{t.Fatal("historical payload digest mismatch")}
                            v.history=append(v.history,ma3085History{sum,x.reason,x.size,x.seq-beforeSeq})
                        }
                        got[k]=v
                    }
                    return got
                }
                beforeClose:=view(s)
                must(s.Close())
                s,e=OpenStore(dir);must(e)
                reopened:=view(s)
                if !reflect.DeepEqual(beforeClose,reopened){t.Fatal("reopened history or payload differs")}
                must(s.Close())
                recorded[arm]=reopened
                total+=len(reqs)
            }
            oracle,firstErrs=recorded[0],errs[0]
            for _,arm:=range []uint32{1,2}{
                if !reflect.DeepEqual(oracle,recorded[arm])||!reflect.DeepEqual(firstErrs,errs[arm]){
                    t.Fatalf("batch history/status mismatch %s arm=%d",shape,arm)
                }
            }
        }
    }
    t.Logf("MA3085 exact durable/reopen group members=%d",total)
}
