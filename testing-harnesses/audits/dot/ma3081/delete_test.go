package main

import (
    "bytes"
    "encoding/xml"
    "errors"
    "fmt"
    "net/http"
    "net/url"
    "os"
    "runtime"
    "strings"
    "syscall"
    "testing"
    "time"
)

type ma3081Shape struct {name string;n int;quiet,mixed,existing,duplicates bool}

func ma3081Body(q ma3081Shape) ([]byte,[]string){
    var b bytes.Buffer
    b.WriteString("<Delete>")
    var keys []string
    if q.quiet{b.WriteString("<Quiet>true</Quiet>")}
    for j:=0;j<q.n;j++{
        k:=fmt.Sprintf("pre/<&>-日本語-%04d",j)
        if q.duplicates && j%4==3{k=fmt.Sprintf("pre/<&>-日本語-%04d",j-1)}
        keys=append(keys,k)
        b.WriteString("<Object><Key>")
        _=xml.EscapeText(&b,[]byte(k))
        b.WriteString("</Key>")
        if q.mixed && j%2==0 {b.WriteString("<VersionId>not-a-current-version</VersionId>")} else if j%7==0 {b.WriteString("<VersionId>null</VersionId>")}
        b.WriteString("</Object>")
    }
    b.WriteString("</Delete>")
    return b.Bytes(),keys
}

func ma3081CPU() int64{
    var r syscall.Rusage
    if err:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);err!=nil{panic(err)}
    return r.Utime.Nano()+r.Stime.Nano()
}

func TestMA3081DeleteGroups(t *testing.T){
    s,ts,sign:=z209Server(t,"us-east-1")
    if err:=s.CreateBucket("bkt");err!=nil{t.Fatal(err)}
    defer ma3081Arm.Store(0)
    for _,p:=range []struct{
        path,body string
     }{{"/bkt?delete", "<Delete><Object><Key/></Object></Delete>"},
       {"/bkt?delete","<Delete><Object><VersionId>null</VersionId></Object></Delete>"},
       {"/bkt?delete","<Delete><Object><Key>A</Key><Key></Key></Object></Delete>"},
       {"/bkt?delete","<Delete>"+strings.Repeat("<Object><Key>x</Key></Object>",1001)+"</Delete>"},
       {"/missing?delete","<Delete><Object><Key>x</Key></Object></Delete>"}}{
        ma3081Arm.Store(0)
        sc,sb:=z209Do(t,ts,sign,http.MethodPost,p.path,[]byte(p.body))
        for arm:=uint32(1);arm<5;arm++{
            ma3081Arm.Store(arm)
            c,b:=z209Do(t,ts,sign,http.MethodPost,p.path,[]byte(p.body))
            if c!=sc||b!=sb{t.Fatalf("invalid shape differed arm=%d status=%d vs %d",arm,c,sc)}
        }
    }
    shapes:=[]ma3081Shape{{"solo",1,false,false,false,false},
       {"medium",32,false,false,false,false},{"quiet",256,true,false,false,false},
       {"max",1000,false,false,false,true},{"mixed",1000,false,true,false,false},
       {"existing128",128,false,false,true,true}}
    wantBodies:=map[string]string{}
    orders:=[5][5]uint32{{0,1,2,3,4},{4,3,1,0,2},{2,4,0,1,3},{3,0,4,2,1},{1,2,3,4,0}}
    model:=os.Getenv("MA3081_TIME")=="1"
    total:=0
    for _,shape:=range shapes{
        body,keys:=ma3081Body(shape)
        if shape.existing {
            for i,k:=range keys{
                if i%4==3{continue}
                if _,err:=s.PutObject("bkt",k,[]byte("real payload"),"",nil);err!=nil{t.Fatal(err)}
            }
        }
        ma3081Arm.Store(0)
        code,b:=z209Do(t,ts,sign,http.MethodPost,"/bkt?delete",body)
        if code!=200{t.Fatalf("baseline %s code %d: %s",shape.name,code,b)}
        wantBodies[shape.name]=b
        until:=len(orders)
        if !model{until=1}
        for rep,order:=range orders[:until]{
            for _,arm:=range order{
                ma3081Arm.Store(arm)
                n:=8
                if shape.existing||!model{n=1}
                var totalCPU,totalWall int64
                var totalBytes,totalAllocs uint64
                for range n{
                    if shape.existing{
                        for i,k:=range keys{
                            if i%4==3{continue}
                            if _,err:=s.PutObject("bkt",k,[]byte("real payload"),"",nil);err!=nil{t.Fatal(err)}
                        }
                    }
                    var before,after runtime.MemStats
                    runtime.ReadMemStats(&before);c:=ma3081CPU();start:=time.Now()
                    code,got:=z209Do(t,ts,sign,http.MethodPost,"/bkt?delete",body)
                    totalWall+=time.Since(start).Nanoseconds()
                    totalCPU+=ma3081CPU()-c
                    runtime.ReadMemStats(&after)
                    totalBytes+=after.TotalAlloc-before.TotalAlloc
                    totalAllocs+=after.Mallocs-before.Mallocs
                    if code!=200||got!=wantBodies[shape.name]{t.Fatalf("signed DELETE response differed arm=%d shape=%s code=%d",arm,shape.name,code)}
                    total++
                    if shape.existing{
                        for _,k:=range keys{code,_:=z209Do(t,ts,sign,http.MethodGet,"/bkt/"+url.PathEscape(k),nil);if code!=404{t.Fatalf("deleted key visible status %d",code)}}
                    }
                }
                t.Logf("MA3081_PAIR shape=%s rep=%d arm=%d cpu=%d wall=%d bytes=%d allocs=%d",shape.name,rep,arm,totalCPU/int64(n),totalWall/int64(n),totalBytes/uint64(n),totalAllocs/uint64(n))
            }
        }
    }
    if err:=s.Close();err!=nil{t.Fatal(err)}
    re,err:=OpenStore(s.root);if err!=nil{t.Fatal(err)}
    defer re.Close()
    for _,k:=range []string{"pre/<&>-日本語-0000","pre/<&>-日本語-0026","pre/<&>-日本語-0125"}{
        if _,err:=re.lookupObject("bkt",k);!errors.Is(err,errNoSuchKey){t.Fatalf("reopened delete %s: %v",k,err)}
        if rows,err:=re.historyRows("bkt","",k);err!=nil||len(rows[k])==0{t.Fatalf("archive lost for %s: %v",k,err)}
    }
    t.Logf("MA3081 exact signed batch responses=%d plus physical delete/reopen",total)
}
