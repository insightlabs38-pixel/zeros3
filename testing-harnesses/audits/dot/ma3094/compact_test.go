package main

import (
    "bytes"
    "crypto/sha256"
    "errors"
    "fmt"
    "net/http"
    "path/filepath"
    "testing"
)

func TestMA3094J2CompactShadow(t *testing.T){
    t.Setenv("ZEROS3_JOURNAL_FORMAT","j2")
    var baseline [32]byte
    commonPayload:=[]byte("verified representation in mixed grouped frames")
    for _,family:=range []string{"long-grouped","short-uniform"}{
        for _,arm:=range []bool{false,true}{
           t.Run(fmt.Sprintf("%s/compact=%t",family,arm),func(t *testing.T){
               s,ts,sign:=z209Server(t,"us-east-1")
               if s.journal.group==nil||s.txnOn()||s.writeCompact2 {t.Fatal("unexpected stock J2 mode")}
               must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
               must(s.CreateBucket("bkt"))
               keys:=make([]string,192)
               for i:=range keys{
                  if family=="long-grouped" {
                      keys[i]=fmt.Sprintf("kitware/source/cmake/module/parse-version/layers/complex-component/releases/track/%06d/internal/state/source.go",i)
                  }else{keys[i]=fmt.Sprintf("short-key-%06d",i)}
               }
               // Seed with native JSON payloads in both arms. Measure the subsequent
               // proposed compact range separately from pre-existing frames.
               for _,k:=range keys{_,e:=s.PutObject("bkt",k,commonPayload,"text/plain",nil);must(e)}
               if _,e:=s.PutObject("bkt","kept",commonPayload,"text/plain",nil);e!=nil{t.Fatal(e)}
               s.writeCompact2=arm
               h:=func()(seq uint64,off int64){
                  s.journal.mu.Lock();defer s.journal.mu.Unlock()
                  return s.journal.nextSeq,s.journal.writeOffset
               }
               path:=filepath.Join(s.root,"journal","visibility.log")
               aSeq,aOff:=h();aBlocks:=allocatedBytes(path)
               payload:=deleteRequestXML(false,keys...)
               code,body:=z209Do(t,ts,sign,http.MethodPost,"/bkt?delete",payload)
               if code!=200{t.Fatalf("signed grouped DELETE code %d %.300s",code,body)}
               checksum:=sha256.Sum256([]byte(body))
               if !arm{baseline=checksum}else if checksum!=baseline{t.Fatal("signed DELETE reply changed")}
               zSeq,zOff:=h();zBlocks:=allocatedBytes(path)
               if zSeq-aSeq!=uint64(len(keys)){t.Fatalf("journal history count %d vs %d",zSeq-aSeq,len(keys))}
               t.Logf("MA3094_GROUP family=%s compact=%t keys=%d journal-bytes=%d ext4-increment=%d",
                    family,arm,len(keys),zOff-aOff,zBlocks-aBlocks)
               for i:=0;i<40;i++{
                   _,e:=s.PutObject("bkt",fmt.Sprintf("fresh-%02d",i),commonPayload,"text/plain",nil);must(e)
               }
               must(s.Close())
               re,e:=OpenStore(s.root);must(e)
               if re.journal.group==nil||re.writeCompact2{t.Fatal("reopen silently enabled new writer mode")}
               for _,k:=range keys{
                  vs,cur,e:=re.ListVersions("bkt",k);must(e)
                  if cur!=nil||len(vs)!=1||vs[0].reason!=historyReasonDeleted{t.Fatalf("reopen history incorrect at %q",k)}
                  m,e:=re.readVerifiedManifest(vs[0].manifestUUID,vs[0].manifestSHA256);must(e)
                  b,e:=re.readManifestRange(m,byteRange{start:0,end:vs[0].size-1});must(e)
                  if !bytes.Equal(b,commonPayload){t.Fatal("historical bytes damaged")}
               }
               for _,k:=range []string{"kept","fresh-00","fresh-39"}{
                  _,data,e:=re.GetObject("bkt",k);must(e)
                  if !bytes.Equal(data,commonPayload){t.Fatal("current bytes damaged",k)}
               }
               must(re.DeleteObject("bkt","fresh-00"))
               must(re.Close())
               re,e=OpenStore(s.root);must(e);defer re.Close()
               if _,_,e:=re.HeadObject("bkt","fresh-00");!errors.Is(e,errNoSuchKey){t.Fatal("mixed reopen lost final append",e)}
               _,data,e:=re.GetObject("bkt","fresh-39");must(e)
               if !bytes.Equal(data,commonPayload){t.Fatal("mixed reopen dropped surviving bytes")}
               t.Logf("MA3094 exact mixed replay family=%s compact=%t",family,arm)
           })
        }
    }
}
