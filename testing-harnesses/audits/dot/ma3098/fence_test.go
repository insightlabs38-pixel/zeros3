package main

import (
    "bytes"
    "context"
    "crypto/sha256"
    "os"
    "os/exec"
    "path/filepath"
    "strings"
    "testing"
    "time"
)

func TestMA3098OlderGrouped(t *testing.T){
    t.Setenv("ZEROS3_JOURNAL_FORMAT","j2")
    t.Setenv("ZEROS3_MANIFEST_BINARY","off")
    t.Setenv("ZEROS3_PACK_FORMAT","1")
    if smallObjectSegments{t.Fatal("compatibility fixture must not add segment format")}
    oldPaths:=[]string{os.Getenv("MA3098_OLD_A"),os.Getenv("MA3098_OLD_B")}
    for _,p:=range oldPaths{if p==""{t.Fatal("need exact historical executables")}}
    dir:=t.TempDir()
    must:=func(err error){t.Helper();if err!=nil{t.Fatal(err)}}
    s,err:=OpenStore(dir);must(err)
    must(s.CreateBucket("bkt"))
    _,err=s.PutObject("bkt","supported-first",[]byte("unchanged earlier body"),"text/plain",nil);must(err)
    _,err=s.PutObject("bkt","replace",[]byte("retained prior body"),"text/plain",nil);must(err)
    must(s.Close())
    bytesOf:=func(p string)[32]byte{b,e:=os.ReadFile(filepath.Join(dir,p));must(e);return sha256.Sum256(b)}
    snapshot:=func()[2][32]byte{return [2][32]byte{bytesOf("FORMAT.json"),bytesOf("journal/visibility.log")}}
    check:=func(p string,allowed bool){
        old:=snapshot()
        ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second);defer cancel()
        run:=exec.CommandContext(ctx,p,"verify","-store",dir,"-deep","-json")
        out,e:=run.CombinedOutput()
        if allowed{
            if e!=nil{t.Fatalf("legacy reader %s did not accept stock grouped control: %v %.400s",filepath.Base(p),e,out)}
        }else{
            received:=string(out)
            if e==nil||!strings.Contains(received,"journalcompact2"){
                t.Fatalf("legacy reader %s did not reject at the explicit fence: %v %.400s",filepath.Base(p),e,out)
            }
        }
        if old!=snapshot(){t.Fatal("historical reader modified journal or format")}
    }
    for _,p:=range oldPaths{check(p,true)}
    s,err=OpenStore(dir);must(err)
    if s.writeCompact2||s.journal.group==nil {t.Fatal("fixture is not ordinary J2")}
    // Experimental state only. This does not turn on the feature in ordinary
    // opens. The existing codec establishes the same durable format fence.
    s.writeCompact2=true
    _,err=s.PutObject("bkt","replace",[]byte("verified compact body"),"text/plain",nil);must(err)
    if !s.compact2AllowedNow(){t.Fatal("compact flag missing after actual write")}
    must(s.Close())
    for _,p:=range oldPaths{check(p,false)}
    cur,err:=OpenStoreShared(dir);must(err);defer cur.Close()
    _,data,err:=cur.GetObject("bkt","replace");must(err)
    if !bytes.Equal(data,[]byte("verified compact body")){t.Fatal("current shared reader returned wrong head")}
    v,_,err:=cur.ListVersions("bkt","replace");must(err)
    if len(v)!=1{t.Fatal("expected retained version")}
    m,err:=cur.readVerifiedManifest(v[0].manifestUUID,v[0].manifestSHA256);must(err)
    archived,err:=cur.readManifestRange(m,byteRange{start:0,end:v[0].size-1});must(err)
    if !bytes.Equal(archived,[]byte("retained prior body")){t.Fatal("current shared history changed")}
    t.Log("MA3098 exact old stock accepts=2 fenced refusals=2; modern shared body/history match")
}
