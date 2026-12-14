package main

import (
    "archive/tar"
    "bytes"
    "compress/flate"
    "compress/gzip"
    "encoding/base64"
    "fmt"
    "io"
    "math/rand/v2"
    "net/http"
    "os"
    "path/filepath"
    "sort"
    "strings"
    "testing"
    "time"
)

func lr849Archive(t *testing.T,path string)[]string{
    f,e:=os.Open(path);if e!=nil{t.Fatal(e)};defer f.Close()
    z,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)};defer z.Close()
    ar:=tar.NewReader(z);m:=map[string]bool{}
    for {
        h,e:=ar.Next();if e==io.EOF{break};if e!=nil{t.Fatal(e)}
        if h.Typeflag==tar.TypeReg&&len(h.Name)<940{m[h.Name]=true}
    }
    a:=make([]string,0,len(m));for k:=range m{a=append(a,k)};sort.Strings(a)
    return a
}

func TestLR849Units(t *testing.T){
    archives:=os.Getenv("LR849_ARCHIVES");if archives==""{t.Fatal("archive path missing")}
    const count=192
    for _,format:=range []string{"","j2"}{
        for _,family:=range []string{"cmake-4.3.6.tar.gz","curl-8.24.0.tar.gz","independent"}{
            t.Run(fmt.Sprintf("%s/%s",format,family),func(t *testing.T){
                t.Setenv("ZEROS3_JOURNAL_FORMAT",format);df56Writer(t,true)
                var ks []string
                seeded:=rand.New(rand.NewPCG(849,13))
                if family=="independent"{
                    for range count{ks=append(ks,base64.RawURLEncoding.EncodeToString(df56Body(seeded,81)))}
                }else{
                    all:=lr849Archive(t,filepath.Join(archives,family))
                    for i:=0;i<count;i++{ks=append(ks,all[i*73%len(all)])}
                }
                store,ts,sign:=z209Server(t,"us-east-1")
                if err:=store.CreateBucket("bkt");err!=nil{t.Fatal(err)}
                for i,k:=range ks{
                    if _,err:=store.PutObject("bkt",k,df56Body(seeded,200+i%131),"application/octet-stream",nil);err!=nil{t.Fatal(err)}
                }
                store.journal.mu.Lock();before:=store.journal.writeOffset;store.journal.mu.Unlock()
                c,b:=z209Do(t,ts,sign,http.MethodPost,"/bkt?delete",deleteRequestXML(true,ks...))
                if c!=200||strings.Contains(b,"<Error>"){t.Fatalf("actual signed batch failed %d %q",c,b)}
                store.journal.mu.Lock();after:=store.journal.writeOffset;store.journal.mu.Unlock()
                if format=="j2" {
                    // The grouped format currently uses the split writer;
                    // it is a zero-unit control, not a comparable unit stream.
                    if store.txnOn(){t.Fatal("grouped J2 unexpectedly used units")}
                    if _,err:=os.Stat(txnKeyPath(store.root));!os.IsNotExist(err){t.Fatalf("J2 accepted an unexpected unit key state: %v",err)}
                    for _,k:=range ks {
                        vs,cur,e:=store.ListVersions("bkt",k)
                        if e!=nil||cur!=nil||len(vs)!=1||vs[0].reason!=historyReasonDeleted{t.Fatalf("grouped delete history changed: %v",e)}
                    }
                    t.Logf("LR849_GROUPED family=%s journal-frame-bytes=%d units=0 keys=%d",family,after-before,len(ks))
                    return
                }
                us,err:=txnUnitsOf(store.root,store.formatSnapshot(),true,&segScanMemo{})
                if err!=nil{t.Fatal(err)}
                if len(us)<2{t.Fatalf("fixture lost live authenticated units: %d",len(us))}
                f,err:=os.Open(filepath.Join(store.root,"journal","visibility.log"));if err!=nil{t.Fatal(err)};defer f.Close()
                var put,del []txnUnit
                for _,u:=range us{
                    data:=make([]byte,len(u.frames))
                    if _,e:=f.ReadAt(data,u.off);e!=nil||!bytes.Equal(data,u.frames){t.Fatalf("durable frame bytes differ at captured unit %d: %v",u.off,e)}
                    if u.off>=before&&u.end()<=after {del=append(del,u)} else if u.end()<=before{put=append(put,u)}
                }
                n:=0;for _,u:=range del{n+=int(u.n)}
                if n!=count||len(put)<count/2{t.Fatalf("incomplete native capture: %d PUT units, %d delete records",len(put),n)}
                for _,lane:=range []struct{name string;us []txnUnit}{{"put",put},{"delete",del}}{
                   for _,level:=range []int{flate.BestSpeed,flate.DefaultCompression}{
                      var buf bytes.Buffer
                      w,e:=flate.NewWriter(io.Discard,level);if e!=nil{t.Fatal(e)}
                      var original,shadow,eligible,frBytes int
                      var duration time.Duration
                      for _,u:=range lane.us{
                        frame:=u.frames
                        frBytes+=len(frame)
                        base:=txnFixedBytes+len(u.tail)+len(frame)
                        original+=base
                        if len(frame)<8<<10{shadow+=base;continue}
                        begin:=time.Now();buf.Reset();w.Reset(&buf)
                        if _,e=w.Write(frame);e!=nil{t.Fatal(e)}
                        if e=w.Close();e!=nil{t.Fatal(e)}
                        duration+=time.Since(begin);eligible++
                        rd:=flate.NewReader(bytes.NewReader(buf.Bytes()))
                        recovered,e:=io.ReadAll(rd);rd.Close()
                        if e!=nil||!bytes.Equal(frame,recovered){t.Fatal("shadow frame bytes mismatch",e)}
                        shadow+=base+min(0,buf.Len()+4-len(frame))
                      }
                      t.Logf("LR849_UNIT family=%s format=%q lane=%s level=%d authenticated=%d frames=%d raw-unit-bytes=%d shadow-unit-bytes=%d eligible=%d elapsed-ns=%d",
                          family,format,lane.name,level,len(lane.us),frBytes,original,shadow,eligible,duration.Nanoseconds())
                   }
                }
                for _,k:=range ks{
                    vs,cur,e:=store.ListVersions("bkt",k)
                    if e!=nil||cur!=nil||len(vs)!=1||vs[0].reason!=historyReasonDeleted{t.Fatalf("signed delete changed durable history: %v",e)}
                }
            })
        }
    }
    t.Log("LR849 exact authenticated frames and reconstructed shadows")
}
