package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "encoding/hex"
 "errors"
 "fmt"
 "reflect"
 "runtime"
 "testing"
 "time"
)

type ma1295Ref struct{ dictionary string; inline []byte }
func (v ma1295Ref) value()string{
 if v.inline!=nil{return string(v.inline)}
 return v.dictionary
}
func ma1295ReadRef(r *nsReader) ma1295Ref {
 i:=r.uv()
 if i==0{return ma1295Ref{inline:r.lenBytes()}}
 if i>uint64(len(r.strs)){r.fail();return ma1295Ref{}}
 return ma1295Ref{dictionary:r.strs[i-1]}
}
func ma1295ReadHistoryVersion(payload []byte,strs []string,want string) (*historyVersionEntry,error){
 r:=nsReader{b:payload,strs:strs}
 n:=r.uv()
 if r.err!=nil||n==0||n>uint64(len(payload)){return nil,errNSCorrupt}
 wantUUID,hasUUID:=nsParseUUID(want)
 var seq uint64
 var out *historyVersionEntry
 for range n {
  fl:=r.take(1)
  if r.err!=nil{return nil,r.err}
  flags:=fl[0]
  seq+=r.uv()
  var archived time.Time
  if flags&nsFlagUTC!=0{
   sec,k:=binary.Varint(r.b)
   if k<1{return nil,errNSCorrupt}
   r.b=r.b[k:]
   archived=time.Unix(sec,int64(r.uv())).UTC()
  }else if e:=archived.UnmarshalBinary(r.lenBytes());e!=nil{return nil,e}
  reason,ctype:=ma1295ReadRef(&r),ma1295ReadRef(&r)
  digest:=r.take(sha256.Size)
  size:=int64(r.uv())
  var u,etag []byte
  if flags&nsFlagUUID!=0{u=r.take(16)}else{u=r.lenBytes()}
  if flags&nsFlagETag!=0{etag=r.take(16)}else{etag=r.lenBytes()}
  var vid []byte
  binaryID:=false
  switch{
  case flags&nsFlagVersionID==0:vid=u;binaryID=flags&nsFlagUUID!=0
  case flags&nsFlagIDUUID!=0:vid=r.take(16);binaryID=true
  default:vid=r.lenBytes()
  }
  if r.err!=nil||size<0{return nil,errNSCorrupt}
  if out!=nil{continue}
  if binaryID{
   if !hasUUID||!bytes.Equal(vid,wantUUID[:]){continue}
  }else if !bytes.Equal(vid,[]byte(want)){continue}
  out=&historyVersionEntry{versionID:want,size:size,contentType:ctype.value(),archivedAt:archived,reason:reason.value(),seq:seq}
  copy(out.manifestSHA256[:],digest)
  if flags&nsFlagUUID!=0{var scratch [36]byte;out.manifestUUID=string(nsAppendUUID(scratch[:0],u))}else{out.manifestUUID=string(u)}
  if flags&nsFlagETag!=0{var scratch [32]byte;hex.Encode(scratch[:],etag);out.etag=string(scratch[:])}else{out.etag=string(etag)}
 }
 if len(r.b)!=0{return nil,errNSCorrupt}
 return out,nil
}

func (s *Store) ma1295Find(bucket,key,id string)(*historyVersionEntry,error){
 s.mu.Lock()
 defer s.mu.Unlock()
 if _,ok:=s.buckets[bucket];!ok{return nil,errNoSuchBucket}
 ns:=&s.ns
 if ns.damaged!=nil{return nil,ns.damaged}
 ck:=nsKey(bucket,key)
 scan:=func(list []*historyVersionEntry)(*historyVersionEntry,error){
  for _,row:=range list{if row.versionID==id{return row,nil}}
  return nil,errNoSuchVersion
 }
 if l,ok:=ns.histMut.find(ck);ok{return scan(l)}
 if ns.histFrozen!=nil{if l,ok:=ns.histFrozen.find(ck);ok{return scan(l)}}
 payload,ok,e:=ns.hist.get(ck)
 if e!=nil{return nil,ns.fail(e)}
 if !ok{return nil,errNoSuchVersion}
 row,e:=ma1295ReadHistoryVersion(payload,ns.hist.g.strs,id)
 if e!=nil{return nil,ns.fail(e)}
 if row==nil{return nil,errNoSuchVersion}
 return row,nil
}

func TestMA1295SingleRetainedLookup(t *testing.T){
 g1CDCSpecific(t,"layout")
 for _,versions:=range []int{12,112}{
  t.Run(fmt.Sprint(versions),func(t *testing.T){
   root,s:=pruneFixture(t,[]string{"a/short","tenant/deeper/path/file","z/unrelated"},versions)
   target:="tenant/deeper/path/file"
   for _,phase:=range []string{"live","reopen"}{
    if phase=="reopen"{
      mustOK(t,s.nsConsolidate(true));mustOK(t,s.Close())
      var e error;s,e=OpenStore(root);mustOK(t,e)
      s.mu.Lock();_,ok:=s.ns.histMut.find(nsKey("b",target));_,base,e:=s.ns.hist.get(nsKey("b",target));s.mu.Unlock()
      mustOK(t,e);if ok||!base{t.Fatal("did not exercise persisted point row")}
    }
    versionsList,_,e:=s.ListVersions("b",target);mustOK(t,e)
    if len(versionsList)!=versions{t.Fatal("wrong history count",len(versionsList))}
    for _,tc:=range []struct{name,id string}{
      {"oldest",versionsList[0].versionID},{"middle",versionsList[versions/2].versionID},
      {"newest",versionsList[versions-1].versionID},{"absent","00000000-0000-4000-8000-000000000000"},
    }{
      expected,lookupErr:=s.findHistoryVersion("b",target,tc.id)
      if tc.name=="absent"{if !errors.Is(lookupErr,errNoSuchVersion){t.Fatal(lookupErr)}}else{mustOK(t,lookupErr)}
      for pair:=range 5{for slot:=range 2{
        mode:=(pair+slot)%2
        runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a)
        start:=time.Now()
        var got *historyVersionEntry;var gotErr error
        for j:=range 30{
          if mode==0{got,gotErr=s.findHistoryVersion("b",target,tc.id)}else{got,gotErr=s.ma1295Find("b",target,tc.id)}
          if !errors.Is(gotErr,lookupErr){t.Fatal(j,gotErr,lookupErr)}
        }
        elapsed:=time.Since(start);runtime.ReadMemStats(&b)
        if !reflect.DeepEqual(got,expected){t.Fatal("version lookup changed",distVersion(versions,phase,tc.name),mode)}
        if got!=nil {
          own,e:=s.readVerifiedManifest(got.manifestUUID,got.manifestSHA256);mustOK(t,e)
          orig,e:=s.readVerifiedManifest(expected.manifestUUID,expected.manifestSHA256);mustOK(t,e)
          if !reflect.DeepEqual(own,orig){t.Fatal("manifest changed",tc.name)}
        }
        t.Logf("versions=%d phase=%s lane=%s pair=%d mode=%d wall=%d alloc=%d mallocs=%d",
         versions,phase,tc.name,pair,mode,elapsed.Nanoseconds(),b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs)
      }}
    }
   }
   mustOK(t,s.Close())
  })
 }
}
func distVersion(n int,phase,lane string)string{return fmt.Sprintf("%d/%s/%s",n,phase,lane)}
