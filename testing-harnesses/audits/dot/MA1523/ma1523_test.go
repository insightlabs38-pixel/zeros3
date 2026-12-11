package main

import (
 "bytes"
 "context"
 "crypto/sha256"
 "encoding/hex"
 "hash"
 "io"
 "os"
 "path/filepath"
 "testing"
 "time"
)

type ma1523ReaderAt struct{ source io.ReaderAt; calls, bytes int64 }
func (m *ma1523ReaderAt) ReadAt(p []byte, off int64)(int,error){
 m.calls++
 n,e:=m.source.ReadAt(p,off)
 m.bytes+=int64(n)
 return n,e
}

type ma1523Capture struct{
 h hash.Hash
 remain int64
 body [32]byte
 footer [packFooterSize]byte
 footerN int
}
func (c *ma1523Capture) Write(p []byte)(int,error){
 n:=len(p)
 take:=int(min(c.remain,int64(n)))
 if take!=0 { c.h.Write(p[:take]);c.remain-=int64(take) }
 if c.remain==0 && c.footerN==0 { c.h.Sum(c.body[:0]) }
 if take!=n {
  c.footerN+=copy(c.footer[c.footerN:],p[take:])
  c.h.Write(p[take:])
 }
 return n,nil
}

func ma1523Pack(t *testing.T,body []byte)(*os.File,int64,string){
 t.Helper()
 s,e:=OpenStore(t.TempDir());mustOK(t,e)
 b,e:=s.newPackBuilder(tierCold,nil,64);mustOK(t,e)
 for at,j:=0,0;at<len(body);j++{
  end:=min(at+(72<<10)+j%9*9123,len(body))
  v:=body[at:end];at=end
  b.addEncoded(sha256.Sum256(v),len(v),v,packCodecRaw)
 }
 path,_,e:=b.Finish();mustOK(t,e);mustOK(t,s.Close())
 f,e:=os.Open(path);mustOK(t,e);t.Cleanup(func(){f.Close()})
 st,e:=f.Stat();mustOK(t,e)
 return f,st.Size(),hex.EncodeToString(b.sum[:])
}

func TestMA1523UploadSourcePass(t *testing.T){
 root:=os.Getenv("MA1523_WORKSPACE")
 r:=newDF22Remote(t)
 oldPart:=remotePartBytes;remotePartBytes=9<<20;t.Cleanup(func(){remotePartBytes=oldPart})
 dir:=t.TempDir()
 df22Init(t,dir,r,"audit/upload-pass")
 rs,e:=remoteStoreFor(dir);mustOK(t,e)
 ctx:=context.Background()
 for _, fixture:=range []struct{name,path string; bigger bool}{
  {"git","ma1510/corpus/git-2.51.3.tar.xz",false},
  {"ffmpeg","ma1510/corpus/ffmpeg-7.1.6.tar.xz",true},
 }{
  in,e:=os.ReadFile(filepath.Join(root,fixture.path));mustOK(t,e)
  f,size,id:=ma1523Pack(t,in)
  if (size>remotePartBytes)!=fixture.bigger { t.Fatal("fixture does not cover intended upload path",fixture.name,size,remotePartBytes) }
  key:="packs/"+id+packFileSuffix
  identity,e:=readPackIndexIdentity(f,size);mustOK(t,e)
  var footer [packFooterSize]byte
  _,e=f.ReadAt(footer[:],size-packFooterSize);mustOK(t,e)
  wantIndex,e:=buildRemoteReadIndex(f,size,id,0);mustOK(t,e)
  var expect []byte
  for pair:=0;pair<3;pair++{for j:=0;j<2;j++ {
   arm:=(pair+j)%2
   m:=&ma1523ReaderAt{source:f}
   section:=io.NewSectionReader(m,0,size)
   st:=time.Now()
   h:=sha256.New()
   if arm==0 {
    _,e=io.Copy(h,section);mustOK(t,e)
    _,e=section.Seek(0,io.SeekStart);mustOK(t,e)
    mustOK(t,rs.upload(ctx,key,section,size))
   } else {
    cap:=&ma1523Capture{h:h,remain:size-packFooterSize}
    mustOK(t,rs.upload(ctx,key,io.TeeReader(section,cap),size))
    if cap.remain!=0||cap.footerN!=packFooterSize||cap.footer!=footer||cap.body!=identity.bodySHA||hex.EncodeToString(cap.body[:])!=id{
     t.Fatal("uploaded pack identity differs", fixture.name)
    }
   }
   wall:=time.Since(st)
   got:=h.Sum(nil)
   if expect==nil{expect=got}
   if !bytes.Equal(got,expect)||m.bytes!=int64(2-arm)*size{t.Fatal("source digest or byte count differs",fixture.name,arm,m.bytes,size)}
   uploadBytes,uploadCalls:=m.bytes,m.calls
   n,e:=rs.head(ctx,key);mustOK(t,e)
   if n!=size{t.Fatal("stored size differs",n,size)}
   var remote hash.Hash
   mustOK(t,rs.stream(ctx,key,size,func()io.Writer{remote=sha256.New();return remote}))
   if !bytes.Equal(got,remote.Sum(nil)){t.Fatal("signed readback digest differs",fixture.name)}
   local,e:=readPackIndexIdentity(m,size);mustOK(t,e)
   idx,e:=buildRemoteReadIndex(m,size,id,0);mustOK(t,e)
   if identity!=local||!bytes.Equal(idx,wantIndex){t.Fatal("local sidecar inputs differ",fixture.name)}
   t.Logf("MA1523 exact fixture=%s pack=%d multipart=%t pair=%d arm=%d local_upload_bytes=%d local_upload_calls=%d local_total_bytes=%d readback=%d upload_ns=%d digest=%x",fixture.name,size,fixture.bigger,pair,arm,uploadBytes,uploadCalls,m.bytes,size,wall.Nanoseconds(),got)
  }}
 }
}
