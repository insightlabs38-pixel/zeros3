package main

import (
 "archive/tar"
 "bytes"
 "compress/gzip"
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "sort"
 "strings"
 "testing"
)
type lr871Row struct{key string; entry objectEntry}
func lr871Load(t *testing.T,path string) []lr871Row {
 t.Helper()
 f,e:=os.Open(path);mustOK(t,e);defer f.Close()
 z,e:=gzip.NewReader(f);mustOK(t,e);defer z.Close()
 r:=tar.NewReader(z);seen:=map[string]bool{}
 var out []lr871Row
 for {
  hdr,e:=r.Next();if e==io.EOF{break};mustOK(t,e)
  if hdr.Typeflag!=tar.TypeReg&&hdr.Typeflag!=tar.TypeRegA{continue}
  _,key,ok:=strings.Cut(hdr.Name,"/");if !ok||key==""{continue}
  if seen[key]{t.Fatal("duplicate archive row",key)}
  seen[key]=true
  h:=sha256.New()
  n,e:=io.Copy(h,r);mustOK(t,e);if n!=hdr.Size{t.Fatal("partial member",key,n,hdr.Size)}
  var sum [32]byte
  h.Sum(sum[:0])
  idInput:=sha256.New()
  io.WriteString(idInput,key);idInput.Write([]byte{0});idInput.Write(sum[:])
  tag:=idInput.Sum(nil)
  rh:=hex.EncodeToString(tag[:16]);uuid:=rh[:8]+"-"+rh[8:12]+"-"+rh[12:16]+"-"+rh[16:20]+"-"+rh[20:]
  out=append(out,lr871Row{key,objectEntry{manifestUUID:uuid,manifestSHA256:sum,etag:hex.EncodeToString(sum[:16]),size:n,contentType:"application/octet-stream"}})
 }
 sort.Slice(out,func(i,j int)bool{return out[i].key<out[j].key})
 return out
}
func lr871Bundle(t *testing.T,rows []lr871Row,key [32]byte)(map[[32]byte][]byte,[32]byte) {
 t.Helper()
 data:=map[[32]byte][]byte{}
 b:=newMetadataTree(key,func(sum [32]byte,p []byte)error{
  if _,found:=data[sum];found{return fmt.Errorf("repeated page")}
  data[sum]=bytes.Clone(p);return nil
 })
 for _,r:=range rows{mustOK(t,b.add([]byte(r.key),&r.entry))}
 root,e:=b.finish();mustOK(t,e)
 var idx int
 n,pages,e:=walkMetadataTree(root.sum,func(sum [32]byte)([]byte,error){
  p,ok:=data[sum];if !ok{return nil,fmt.Errorf("missing fixture page")};return p,nil
 },func(k []byte,obj *objectEntry)error{
  if idx>=len(rows){return fmt.Errorf("extra row")}
  r:=rows[idx]
  if string(k)!=r.key||obj.manifestUUID!=r.entry.manifestUUID||obj.manifestSHA256!=r.entry.manifestSHA256||obj.size!=r.entry.size||obj.etag!=r.entry.etag||obj.contentType!=r.entry.contentType||obj.seq!=0{return fmt.Errorf("wrong row %d",idx)}
  idx++;return nil
 })
 mustOK(t,e)
 if n!=uint64(len(rows))||idx!=len(rows)||pages!=len(data){t.Fatal("incomplete proof",n,idx,pages,len(data))}
 return data,root.sum
}
func TestLR871ReleaseMetadataOverlap(t *testing.T) {
 parent:=os.Getenv("LR871_ROOT")
 for _,f:= range []struct{name,a,b string}{
  {"curl","lr735/fixture/curl-8.23.0.tar.gz","lr735/fixture/curl-8.24.0.tar.gz"},
  {"libarchive","lr803/fixture/libarchive-3.8.8.tar.gz","lr803/fixture/libarchive-3.8.9.tar.gz"},
  {"cmake","lr735/fixture/cmake-4.3.5.tar.gz","lr735/fixture/cmake-4.3.6.tar.gz"},
 }{
  t.Run(f.name,func(t *testing.T){
   a,b:=lr871Load(t,filepath.Join(parent,f.a)),lr871Load(t,filepath.Join(parent,f.b))
   if len(a)<1000||len(b)<1000{t.Fatal("unexercised family")}
   m:=map[string][32]byte{};for _,r:=range a{m[r.key]=r.entry.manifestSHA256}
   same:=0
   for _,r:=range b{if x,ok:=m[r.key];ok&&x==r.entry.manifestSHA256{same++}}
   for i:=0;i<2;i++{
    key:=sha256.Sum256([]byte(fmt.Sprintf("LR871 boundary seed %d",i)))
    ma,ra:=lr871Bundle(t,a,key);mb,rb:=lr871Bundle(t,b,key)
    leaf,branch,total,shared,bytesA,bytesB:=0,0,0,0,0,0
    for sum,p:=range ma{
     bytesA+=len(p)
     if q,ok:=mb[sum];ok{
      if !bytes.Equal(p,q){t.Fatal("same digest differs")}
      if p[4]==0{leaf++}else{branch++}
      shared+=len(p)
     }
    }
    for _,p:=range mb{bytesB+=len(p)}
    total=bytesA+bytesB
    t.Logf("LR871 family=%s seed=%d rows_old=%d rows_new=%d rows_same=%d pages_old=%d pages_new=%d shared_leaf=%d shared_branch=%d bytes_old=%d bytes_new=%d independent_bytes=%d shared_bytes=%d root_old=%x root_new=%x",f.name,i,len(a),len(b),same,len(ma),len(mb),leaf,branch,bytesA,bytesB,total,shared,ra,rb)
   }
  })
 }
}
