package main

import(
    "bytes"
    "crypto/md5"
    "crypto/sha256"
    "fmt"
    "io"
    "io/fs"
    "net/http"
    "net/http/httptest"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "syscall"
    "testing"
    "time"
)
func TestLR907FreshSignedStore(t *testing.T){
    defer ma3320Mode.Store(0)
    for _,name:=range []string{"ext4.raw","ext4.gz","squashfs.raw","squashfs.gz"}{
        t.Run(name,func(t *testing.T){
            body,e:=os.ReadFile(filepath.Join(os.Getenv("LR907_IMG"),name))
            mustOK(t,e)
            etag:=fmt.Sprintf("%x",md5.Sum(body))
            var sums [][32]byte
            ma3320Mode.Store(0)
            for rem:=body;len(rem)>0;{
                n:=findCDCBoundary(rem)
                sums=append(sums,sha256.Sum256(rem[:n]))
                rem=rem[n:]
            }
            rounds:=3
            if os.Getenv("LR907_SHORT_LANE")=="1"{rounds=1}
            for round:=range rounds{
                for arm,mode:=range []int64{0,2,4,0}{
                    t.Run(fmt.Sprintf("%d/%d",round,arm),func(t *testing.T){
                        dir:=t.TempDir()
                        s,e:=OpenStore(dir)
                        mustOK(t,e)
                        defer s.Close()
                        mustOK(t,s.CreateBucket("b"))
                        if _,e:=s.casStat(sums[0]);e==nil{t.Fatal("fresh store already holds first chunk")}
                        api,sign:=newTestServerAndSignerFor(t,s)
                        front:=httptest.NewServer(api)
                        defer front.Close()
                        key:=front.URL+"/b/first"
                        req:=mustSignedRequest(t,sign,"PUT",key,body)
                        runtime.GC()
                        ma3320Mode.Store(mode)
                        g0,p0:=ma3320Selected.Load(),ma3320PipeStarts.Load()
                        now:=time.Now()
                        res,e:=front.Client().Do(req)
                        mustOK(t,e)
                        _,e=io.Copy(io.Discard,res.Body)
                        res.Body.Close()
                        mustOK(t,e)
                        elapsed:=time.Since(now).Nanoseconds()
                        gated,pipe:=ma3320Selected.Load()-g0,ma3320PipeStarts.Load()-p0
                        if res.StatusCode!=http.StatusOK||strings.Trim(res.Header.Get("ETag"),"\"")!=etag||pipe!=1{
                            t.Fatal("wrong signed result or no actual ingest pipeline",res.Status,pipe)
                        }
                        _,m,e:=s.headServed("b","first")
                        mustOK(t,e)
                        if m.chunkCount()!=len(sums){t.Fatal("native chunks differ")}
                        for i,want:=range sums{if m.sum(i)!=want{t.Fatal("native chunk identity differs",i)}}
                        get:=mustSignedRequest(t,sign,"GET",key,nil)
                        data,e:=front.Client().Do(get)
                        mustOK(t,e)
                        exact:=&lr907Writer{rest:body}
                        _,e=io.Copy(exact,data.Body)
                        data.Body.Close()
                        mustOK(t,e)
                        if data.StatusCode!=http.StatusOK||len(exact.rest)!=0{t.Fatal("signed readback differs")}
                        mustOK(t,s.Close())
                        physical:=int64(0)
                        mustOK(t,filepath.WalkDir(dir,func(p string,ent fs.DirEntry,err error)error{
                            if err!=nil{return err}
                            if ent.IsDir(){return nil}
                            f,e:=ent.Info()
                            if e!=nil{return e}
                            if f.Mode().IsRegular(){physical+=f.Sys().(*syscall.Stat_t).Blocks*512}
                            return nil
                        }))
                        if round==0 {
                            again,e:=OpenStore(dir)
                            mustOK(t,e)
                            defer again.Close()
                            vr,e:=again.Verify(true)
                            mustOK(t,e)
                            if !vr.OK(){t.Fatal("deep verification differs",vr.Issues)}
                        }
                        t.Logf("LR907 exact name=%s bytes=%d round=%d arm=%d chunks=%d ns=%d pipe=%d gated=%d physical=%d",name,len(body),round,arm,len(sums),elapsed,pipe,gated,physical)
                    })
                }
            }
        })
    }
}
type lr907Writer struct{rest []byte}
func(w *lr907Writer)Write(b []byte)(int,error){
    if len(b)>len(w.rest)||!bytes.Equal(w.rest[:len(b)],b){return 0,fmt.Errorf("body mismatch")}
    w.rest=w.rest[len(b):]
    return len(b),nil
}
