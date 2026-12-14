package main

import (
    "bytes"
    "encoding/xml"
    "fmt"
    "net/http"
    "runtime"
    "strings"
    "testing"
    "time"
)

func TestMA3091Renderer(t *testing.T){
    defer ma3091Mode.Store(0)
    for _,stem:=range []string{"", "stable/path/", "日本語<>&/", "tab\t", string([]byte{0,0xff})}{
        var rows deleteResultXML
        for i:=0;i<80;i++{
            key:=fmt.Sprintf("%s%05d",stem,i)
            if i%3==0{rows.Errors=append(rows.Errors,deleteErrorXML{Key:key,Code:"InvalidArgument",Message:stem})}else{rows.Deleted=append(rows.Deleted,deletedXML{Key:key})}
        }
        want,err:=xml.Marshal(rows);if err!=nil{t.Fatal(err)}
        want=append([]byte(xml.Header),want...)
        for arm:=uint32(0);arm<5;arm++{
            ma3091Mode.Store(arm)
            got:=rows.appendXML(make([]byte,0,512))
            if !bytes.Equal(want,got){t.Fatalf("response differs arm=%d stem=%q",arm,stem)}
        }
    }
    t.Log("MA3091 exact XML oracle=25")
}

func TestMA3091SignedResponses(t *testing.T){
    s,ts,sign:=z209Server(t,"us-east-1")
    if err:=s.CreateBucket("bkt");err!=nil{t.Fatal(err)}
    defer ma3091Mode.Store(0)
    shapes:=[]struct{name,stem string;n int;quiet,mixed bool}{
     {"small","dir/",8,false,false},
     {"standard","release/entry-",1000,false,false},
     {"long","long/"+strings.Repeat("unit/",146),1000,false,false},
     {"xml-words","日本語/<&>""+strings.Repeat("file&name/",38),400,false,false},
     {"mixed","dir/",1000,false,true},
     {"quiet-mixed","dir/",1000,true,true},
     {"quiet","dir/",1000,true,false},
    }
    orders:=[5][5]uint32{{0,1,2,3,4},{4,3,1,0,2},{2,4,0,1,3},{3,0,4,2,1},{1,2,3,4,0}}
    exact:=0
    for _,q:=range shapes{
        var b bytes.Buffer
        b.WriteString("<Delete>")
        if q.quiet{b.WriteString("<Quiet>true</Quiet>")}
        for i:=0;i<q.n;i++{
            b.WriteString("<Object><Key>")
            _=xml.EscapeText(&b,[]byte(fmt.Sprintf("%s%05d",q.stem,i)))
            b.WriteString("</Key>")
            if q.mixed&&i%2==0 {b.WriteString("<VersionId>unsupported-version</VersionId>")}
            b.WriteString("</Object>")
        }
        b.WriteString("</Delete>")
        ma3091Mode.Store(0)
        code,want:=z209Do(t,ts,sign,http.MethodPost,"/bkt?delete",b.Bytes())
        if code!=200{t.Fatalf("stock %s %d %.200s",q.name,code,want)}
        for rep,order:=range orders{
            for _,arm:=range order{
                ma3091Mode.Store(arm)
                const n=5
                var bytesUsed,objects uint64
                var elapsed time.Duration
                for range n{
                    var a,z runtime.MemStats
                    runtime.ReadMemStats(&a);start:=time.Now()
                    code,raw:=z209Do(t,ts,sign,http.MethodPost,"/bkt?delete",b.Bytes())
                    elapsed+=time.Since(start);runtime.ReadMemStats(&z)
                    if code!=200||raw!=want{t.Fatalf("signed wire changed for %s arm %d",q.name,arm)}
                    bytesUsed+=z.TotalAlloc-a.TotalAlloc;objects+=z.Mallocs-a.Mallocs;exact++
                }
                t.Logf("MA3091_PAIR shape=%s rep=%d arm=%d response=%d bytes=%d allocs=%d ns=%d",
                    q.name,rep,arm,len(want),bytesUsed/n,objects/n,elapsed.Nanoseconds()/n)
            }
        }
    }
    t.Logf("MA3091 exact signed XML=%d",exact)
}
