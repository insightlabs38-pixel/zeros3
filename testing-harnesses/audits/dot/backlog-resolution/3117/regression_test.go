package main
import("context";"crypto/sha256";"encoding/json";"encoding/hex";"encoding/binary";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeTIFFRawTags3117(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var rows []struct{File string;WireSHA string `json:"wire_sha"`;Tags []struct{ID,Type uint16;Count uint64;Offset,Bytes int64;SHA string};Nodata struct{TagPresent bool `json:"tag_present"`;TagHex *string `json:"tag_raw_hex"`;SampleFormat []uint64 `json:"sample_format"`;Bits []uint64;MissingBits string `json:"actual_gdal_missing_bits"`}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/3116/out/tags.json");must(e);must(json.Unmarshal(b,&rows))
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();root,e:=s.FileTreeCreate();must(e);w,e:=s.FileTreeOpen(root.Tree,root.Gen);must(e)
 for _,x:=range rows{b,e:=os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-tiff-nodata3114",x.File));must(e);if fmt.Sprintf("%x",sha256.Sum256(b))!=x.WireSHA{t.Fatal("source identity")};h,e:=w.OpenFile("/"+x.File,os.O_CREATE|os.O_WRONLY,0600);must(e);_,e=h.WriteAt(b,0);must(e);must(h.Close())}
 root,e=w.Commit();must(e);must(w.Close());total:=0
 for _,x:=range rows{v,e:=s.FileTreeOpenTIFFPhysical(context.Background(),root.Tree,root.Gen,"/"+x.File,10000,10,1000,1000,0);must(e)
 for _,z:=range x.Tags{q,e:=v.ReadRawTag(0,z.ID,z.Bytes);must(e);if !q.Present||q.Tag.ID!=z.ID||q.Tag.Type!=z.Type||q.Tag.Count!=z.Count||q.Tag.Offset!=z.Offset||q.Tag.Bytes!=z.Bytes||fmt.Sprintf("%x",sha256.Sum256(q.Data))!=z.SHA{t.Fatal("actual raw tag",x.File,z.ID)};if z.Bytes>0{if _,e=v.ReadRawTag(0,z.ID,z.Bytes-1);e==nil{t.Fatal("tag byte budget")};q.Data[0]^=1;q,e=v.ReadRawTag(0,z.ID,z.Bytes);must(e);if fmt.Sprintf("%x",sha256.Sum256(q.Data))!=z.SHA{t.Fatal("tag detach")}};total++}
 q,e:=v.ReadRawTag(0,65535,0);must(e);if q.Present{t.Fatal("absent tag")}
 n,e:=v.ReadGDALNoData(0,32);must(e);if n.Present!=x.Nodata.TagPresent{t.Fatal("declared nodata presence")}
 if n.Present{raw,e:=hex.DecodeString(*x.Nodata.TagHex);must(e);if n.Text!=string(raw[:len(raw)-1])||n.BitsPerSample!=x.Nodata.Bits[0]||n.SampleFormat!=x.Nodata.SampleFormat[0]{t.Fatal("declared nodata type/text")};if n.Text=="nan"{if !n.NaN||n.HasValueBits{t.Fatal("NaN payload must stay unspecified")}}else{p,e:=hex.DecodeString(x.Nodata.MissingBits);must(e);var want uint64;switch len(p){case 2:want=uint64(binary.LittleEndian.Uint16(p));case 4:want=uint64(binary.LittleEndian.Uint32(p));case 8:want=binary.LittleEndian.Uint64(p)};if !n.HasValueBits||n.NaN||n.ValueBits!=want{t.Fatal("actual declared numeric bits",x.File,n,want)}}}
 d:=v.Info().Directories[0];absent:=0;for i,b:=range d.Blocks{if !b.Present{p,e:=v.ReadRawBlock(0,i,0);must(e);if len(p)!=0{t.Fatal("physical omission synthesized")};absent++}};if absent!=5{t.Fatal("actual omission")};must(v.Close());if _,e=v.ReadRawTag(0,42113,32);e==nil{t.Fatal("closed view")}
 }
 if total!=69{t.Fatal("actual tag count",total)};t.Logf("actual TIFF raw tags=%d and typed GDAL_NODATA declarations five sources",total)
}
