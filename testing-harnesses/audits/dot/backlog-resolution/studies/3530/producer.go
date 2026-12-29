package main
import("bytes";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"io";"os";"path/filepath";"time";"github.com/sylabs/sif/v2/pkg/sif")
type Item struct{ID,Group,Link uint32;LinkGroup bool;Type int32;Name string;Offset,Size int64;SHA256 string;FSType,PartType int32;Arch string}
type Receipt struct{Profile,ID,Version,Arch,SHA256 string;Size,Free,Total,DescriptorOffset,DescriptorSize,DataOffset,DataSize int64;Items []Item}
func must(e error){if e!=nil{panic(e)}}
func main(){base:=os.Args[1];d:=filepath.Join(base,"zs-sif3530");epoch:=time.Unix(1610000000,0);var receipts []Receipt
 for _,profile:=range []string{"system","data","deleted"}{for _,suffix:=range []string{"a","b"}{var files []*os.File
  input:=func(dt sif.DataType,name string,r io.Reader,opts ...sif.DescriptorInputOpt)sif.DescriptorInput{opts=append(opts,sif.OptObjectName(name),sif.OptObjectTime(epoch));i,e:=sif.NewDescriptorInput(dt,r,opts...);must(e);return i}
  part:=func(name,p,arch string,fs sif.FSType,pt sif.PartType,group uint32,align int)sif.DescriptorInput{f,e:=os.Open(p);must(e);files=append(files,f);return input(sif.DataPartition,name,f,sif.OptPartitionMetadata(fs,pt,arch),sif.OptGroupID(group),sif.OptObjectAlignment(align))}
  orig:=filepath.Join(base,"zs-squashfs3511/orig-gzip128k-a.sqfs");hold:=filepath.Join(base,"zs-squashfs3511/hold-zstd64k-a.sqfs");erofs:=filepath.Join(base,"zs-erofs3448/hybrid3495-original-a.img")
  var ds []sif.DescriptorInput
  switch profile{case "system":ds=[]sif.DescriptorInput{
   input(sif.DataGenericJSON,"metadata",bytes.NewReader([]byte("{\"fixture\":\"actual-root\",\"version\":1}\n")),sif.OptGroupID(1)),
   part("root.sqfs",orig,"amd64",sif.FsSquash,sif.PartPrimSys,1,4096),
   input(sif.DataGeneric,"notes",bytes.NewReader([]byte("actual immutable data\n")),sif.OptGroupID(1),sif.OptLinkedID(2))}
  case "data":ds=[]sif.DescriptorInput{part("science.sqfs",hold,"amd64",sif.FsSquash,sif.PartData,2,65536),part("filesystem.raw",erofs,"amd64",sif.FsRaw,sif.PartData,3,4096),input(sif.DataGenericJSON,"catalog",bytes.NewReader([]byte("{\"roots\":[1,2]}\n")),sif.OptGroupID(2),sif.OptLinkedGroupID(3))}
  case "deleted":ds=[]sif.DescriptorInput{part("root.sqfs",orig,"amd64",sif.FsSquash,sif.PartPrimSys,1,4096),input(sif.DataGeneric,"obsolete",bytes.NewReader(bytes.Repeat([]byte{0x71},11775)),sif.OptGroupID(1)),part("data.sqfs",hold,"amd64",sif.FsSquash,sif.PartData,2,8192),input(sif.DataGenericJSON,"kept",bytes.NewReader([]byte("{\"kept\":true}\n")),sif.OptGroupID(2),sif.OptLinkedID(3))}
  }
  p:=filepath.Join(d,profile+"-"+suffix+".sif");os.Remove(p);img,e:=sif.CreateContainerAtPath(p,sif.OptCreateWithID("12345678-1234-5678-9abc-def012345678"),sif.OptCreateWithTime(epoch),sif.OptCreateWithDescriptorCapacity(16),sif.OptCreateWithDescriptors(ds...));must(e);for _,f:=range files{must(f.Close())}
  if profile=="deleted"{must(img.DeleteObject(2,sif.OptDeleteWithTime(epoch),sif.OptDeleteZero(false),sif.OptDeleteCompact(false)))}
  must(img.UnloadContainer());img,e=sif.LoadContainerFromPath(p);must(e);descs,e:=img.GetDescriptors();must(e);r:=Receipt{Profile:profile,ID:img.ID(),Version:img.Version(),Arch:img.PrimaryArch(),Free:img.DescriptorsFree(),Total:img.DescriptorsTotal(),DescriptorOffset:img.DescriptorsOffset(),DescriptorSize:img.DescriptorsSize(),DataOffset:img.DataOffset(),DataSize:img.DataSize()}
  for _,x:=range descs{h:=sha256.New();n,e:=io.Copy(h,x.GetReader());must(e);if n!=x.Size(){panic("size")};link,group:=x.LinkedID();it:=Item{ID:x.ID(),Group:x.GroupID(),Link:link,LinkGroup:group,Type:int32(x.DataType()),Name:x.Name(),Offset:x.Offset(),Size:x.Size(),SHA256:hex.EncodeToString(h.Sum(nil))};if x.DataType()==sif.DataPartition{fs,pt,ar,e:=x.PartitionMetadata();must(e);it.FSType,it.PartType,it.Arch=int32(fs),int32(pt),ar};r.Items=append(r.Items,it)}
  must(img.UnloadContainer());f,e:=os.Open(p);must(e);h:=sha256.New();r.Size,e=io.Copy(h,f);must(e);must(f.Close());r.SHA256=hex.EncodeToString(h.Sum(nil));if suffix=="a"{receipts=append(receipts,r)}else if receipts[len(receipts)-1].SHA256!=r.SHA256{panic("nondeterministic official producer")}
 }}
 b,e:=json.MarshalIndent(receipts,"","  ");must(e);fmt.Println(string(b))
}
