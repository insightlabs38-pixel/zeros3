package main
import("bytes";"context";"crypto/sha256";"encoding/json";"fmt";"os";"testing")
func TestExactActualDenseAndBoundedSparse3585(t *testing.T){
 ctx:=context.Background()
 var rows []struct{Name,Source string;Block uint32;Wire,Logical int64;WireSHA string `json:"wire_sha"`;CRCIncluded bool `json:"crc_included"`}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/3582/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,&rows);e!=nil{t.Fatal(e)}
 for _,x:=range rows{
  f,e:=os.Open(x.Source);if e!=nil{t.Fatal(e)};r:=&VolumeReader{x.Logical,f,[]VolumeExtent{{0,x.Logical,false}}}
  var a,b bytes.Buffer;z,e:=r.WriteAndroidSparse(ctx,&a,x.Block,x.CRCIncluded);if e!=nil||z.WireBytes!=x.Wire||fmt.Sprintf("%x",sha256.Sum256(a.Bytes()))!=x.WireSHA{t.Fatal(x.Name,z,e)}
  z2,e:=r.writeAndroidSparse(ctx,&b,x.Block,x.CRCIncluded,1);if e!=nil||!bytes.Equal(a.Bytes(),b.Bytes())||!z2.Rescanned{t.Fatal("fallback",x.Name,z2,e)}
  f.Close();t.Logf("actual %s exact wire=%d dense source reads=%d/%d",x.Name,z.WireBytes,z.SourceReadBytes,z2.SourceReadBytes)
 }
 // Crossing output/native extent boundaries and ignoring allocated zero spans.
 p:=make([]byte,12288);for i:=4096;i<8192;i++{p[i]=byte(i%7+1)};r:=&VolumeReader{int64(len(p)),bytes.NewReader(p),[]VolumeExtent{{4096,4096,false},{8192,4096,true}}};dense:=&VolumeReader{int64(len(p)),bytes.NewReader(p),[]VolumeExtent{{0,12288,false}}}
 for _,bs:=range []uint32{4,512,3072,4096,6144,12288}{var a,b bytes.Buffer;z,e:=r.WriteAndroidSparse(ctx,&a,bs,true);if e!=nil{t.Fatal(bs,e)};q,e:=dense.WriteAndroidSparse(ctx,&b,bs,true);if e!=nil||!bytes.Equal(a.Bytes(),b.Bytes())||z.CRC32!=q.CRC32||z.SourceReadBytes>q.SourceReadBytes{t.Fatal(bs,z,q,e)}}
 h:=&VolumeReader{4<<40,nil,nil};var a bytes.Buffer;z,e:=h.WriteAndroidSparse(ctx,&a,4096,true);if e!=nil||z.WireBytes!=56||z.CRC32!=0xefb5af2e||z.SourceReadBytes!=0{t.Fatal(z,e)}
}
