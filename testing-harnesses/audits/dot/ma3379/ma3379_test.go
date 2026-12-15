package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "encoding/hex"
 "fmt"
 "maps"
 "strings"
 "testing"
)

func ma3379Fixtures(n int) []syncChunkDescriptor {
 out:=make([]syncChunkDescriptor,n)
 for i:=range n {
    h:=sha256.Sum256(binary.LittleEndian.AppendUint64(nil,uint64(i)))
    s:=hex.EncodeToString(h[:])
    if i%7==0{s=strings.ToUpper(s)}
    out[i]=syncChunkDescriptor{SHA256:s,Length:int64(i+1)}
 }
 return out
}
func TestMA3379Exact(t *testing.T) {
 for _, n:=range []int{1,32,1024} {
    batch:=ma3379Fixtures(n)
    for _,shape:=range []string{"empty","singleton","sparse","all","unrequested","length","short","trailing","empty-tail","duplicate","case-last","case-old"}{
       b:=batch
       var response []syncChunkDescriptor
       switch shape {
       case "singleton":response=b[n/2:n/2+1]
       case "sparse":for i:=0;i<n;i+=13{response=append(response,b[i])}
       case "all","short","trailing":response=b
       case "unrequested":response=[]syncChunkDescriptor{{SHA256:strings.Repeat("f",64),Length:1}}
       case "length":response=[]syncChunkDescriptor{{SHA256:b[0].SHA256,Length:b[0].Length+1}}
       case "duplicate":response=[]syncChunkDescriptor{b[0],b[0]}
       case "case-last","case-old":
          b=append(append([]syncChunkDescriptor(nil),b...),syncChunkDescriptor{SHA256:strings.ToLower(b[0].SHA256),Length:b[0].Length+13})
          response=b[len(b)-1:]
          if shape=="case-old"{response=b[:1]}
       }
       req,e:=encodeBulkDescriptors(bulkKindNegotiate,b);mustOK(t,e)
       reply,e:=encodeBulkDescriptors(bulkKindMissing,response);mustOK(t,e)
       switch shape{case "short":reply=reply[:len(reply)-1];case "trailing","empty-tail":reply=append(reply,1)}
       stock:=map[string]bool{}
       want:=ma3379PureStock(bytes.NewReader(reply),b,stock)
       for mode:=int32(1);mode<=3;mode++{
          got:=map[string]bool{}
          err:=ma3379MissingResponse(bytes.NewReader(reply),b,req,got,mode)
          if fmt.Sprint(err)!=fmt.Sprint(want)||!maps.Equal(got,stock){t.Fatalf("n=%d shape=%s mode=%d: %v (%d) != %v (%d)",n,shape,mode,err,len(got),want,len(stock))}
       }
    }
 }
 t.Log("MA3379 exact parser: 36 response and error shapes in three arms")
}
func TestMA3379Signed(t *testing.T) {
 p:=newDF86Peer(t,"b")
 cfg:=p.cfg()
 cfg.LocalPath=writeSyncTempFile(t,t.TempDir(),"original",genRandomBytes(3379,2<<20))
 cfg.Bucket,cfg.Key="b","original"
 chunks,_,err:=scanLocalFileForSync(cfg.LocalPath);mustOK(t,err)
 real:=make([]syncChunkDescriptor,0,len(chunks))
 seen:=map[string]bool{}
 for _,c:=range chunks{if !seen[c.SHA256]{real=append(real,syncChunkDescriptor{SHA256:c.SHA256,Length:c.Length});seen[c.SHA256]=true}}
 private:=ma3379Fixtures(170)
 mixed:=append(append([]syncChunkDescriptor(nil),real...),private...)
 cap:=bulkCaps{maxRecords:64,maxBytes:maxBulkBytes}
 check:=func(stage string,b []syncChunkDescriptor,missing int){
    before:=p.count("POST "+zeros3BulkNegotiatePath)
    want,e:=ma3379StockNegotiation(cfg,cap,b);mustOK(t,e)
    if len(want)!=missing{t.Fatalf("%s stock %d want %d",stage,len(want),missing)}
    for mode:=int32(0);mode<=3;mode++{
       ma3379Mode.Store(mode)
       got,e:=ma3379Negotiate(cfg,cap,b);mustOK(t,e)
       if !maps.Equal(got,want){t.Fatalf("%s mode %d: %d vs %d",stage,mode,len(got),len(want))}
    }
    if used:=p.count("POST "+zeros3BulkNegotiatePath)-before;used!=5*((len(b)+63)/64){t.Fatalf("%s request counts %d",stage,used)}
 }
 check("cold",real,len(real))
 _,err=syncFile(cfg);mustOK(t,err)
 check("warm",real,0)
 check("mixed",mixed,len(private))
 t.Log("MA3379 exact signed negotiation: cold, warm, mixed with exact request counts")
}
var ma3379Kept map[string]bool
func BenchmarkMA3379Response(b *testing.B) {
 for _,n:=range []int{128,1024,4096} {
   full:=ma3379Fixtures(n)
   req,e:=encodeBulkDescriptors(bulkKindNegotiate,full);if e!=nil{b.Fatal(e)}
   for _,counts:=range []int{0,1,n/8,n} {
     reply,e:=encodeBulkDescriptors(bulkKindMissing,full[:counts]);if e!=nil{b.Fatal(e)}
     for mode:=int32(0);mode<=3;mode++{
       b.Run(fmt.Sprintf("n%d/m%d/mode%d",n,counts,mode),func(b *testing.B){
         b.ReportAllocs()
         for range b.N {
            out:=make(map[string]bool)
            if e:=ma3379MissingResponse(bytes.NewReader(reply),full,req,out,mode);e!=nil{b.Fatal(e)}
            ma3379Kept=out
         }
       })
     }
   }
 }
}
