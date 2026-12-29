package main
import("bytes";"crypto/sha256";"encoding/json";"fmt";"io";"os";"path/filepath";"testing")
func TestBacklogNativeActualVolumeHistory3790(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/3789/out/producer.json");must(e)
 var rows []struct{Cut,Bytes int;SHA string}
 must(json.Unmarshal(b,&rows));if len(rows)!=17{t.Fatal("actual history count")}
 for _,block:=range []int{4096,16384,65536}{t.Run(fmt.Sprint(block),func(t *testing.T){
  dir:=t.TempDir();s,e:=OpenStore(dir);must(e)
  var roots []*VolumeRoot;var old []byte
  for _,x:=range rows{
   raw,e:=os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-chain3789-a",fmt.Sprintf("cut%02d.sqlite",x.Cut)));must(e)
   if len(raw)!=x.Bytes||fmt.Sprintf("%x",sha256.Sum256(raw))!=x.SHA{t.Fatal("actual producer identity")}
   if x.Cut==0{r,e:=s.VolumeImport(bytes.NewReader(raw),int64(len(raw)),VolumeGeometry{Block:block});must(e);roots=append(roots,r)}else{
    pr:=roots[len(roots)-1];w,e:=s.VolumeOpenWriter(pr.Volume,pr.Gen);must(e);must(w.Resize(int64(len(raw))))
    var changed int
    for off:=0;off<len(raw);off+=block{end:=min(off+block,len(raw));if end<=len(old)&&bytes.Equal(raw[off:end],old[off:end]){continue};n,e:=w.WriteAt(raw[off:end],int64(off));must(e);if n!=end-off{t.Fatal("short write")};changed+=n}
    r,e:=w.Commit();must(e);must(w.Close());roots=append(roots,r);t.Logf("actual cut=%d block=%d changed=%d logical=%d",x.Cut,block,changed,len(raw))
   };old=raw
  }
  check:=func(st *Store,r *VolumeRoot,want string){q,e:=st.VolumeOpenReader(r.Volume,r.Gen);must(e);h:=sha256.New();n,e:=io.Copy(h,io.NewSectionReader(q,0,q.Size()));must(e);must(q.Close());if n!=r.Size||fmt.Sprintf("%x",h.Sum(nil))!=want{t.Fatal("exact accumulated source generation")}}
  for i,r:=range roots{check(s,r,rows[i].SHA)}
  z,e:=s.Verify(true);must(e);if !z.OK(){t.Fatal(z.Issues)}
  // Latest chosen cut15 is not a periodic anchor. Export one independent
  // complete bundle, and exact older base+relative bundles in same volume.
  want:=roots[15];type receipt struct{anchor int;full,delta []byte}
  var outputs []receipt
  var latest bytes.Buffer;_,e=s.VolumeBundleExport(want.Volume,want.Gen,0,&latest);must(e)
  outputs=append(outputs,receipt{-1,bytes.Clone(latest.Bytes()),nil})
  for _,a:=range []int{0,8,12}{
   var full,delta bytes.Buffer;pr:=roots[a]
   _,e=s.VolumeBundleExport(pr.Volume,pr.Gen,0,&full);must(e)
   _,e=s.VolumeBundleExport(want.Volume,want.Gen,pr.Gen,&delta);must(e)
   outputs=append(outputs,receipt{a,bytes.Clone(full.Bytes()),bytes.Clone(delta.Bytes())})
   t.Logf("native block=%d cut15 full=%d anchor%d full=%d delta=%d",block,latest.Len(),a,full.Len(),delta.Len())
  }
  must(s.Close());must(os.RemoveAll(dir))
  for _,o:=range outputs{
   dst,e:=OpenStore(t.TempDir());must(e);r,e:=dst.VolumeBundleImport(bytes.NewReader(o.full),false);must(e)
   if o.anchor>=0{check(dst,r.Root,rows[o.anchor].SHA);r,e=dst.VolumeBundleImport(bytes.NewReader(o.delta),false);must(e)}
   if r.Root.commit!=want.commit||r.Root.Gen!=want.Gen||r.Root.Volume!=want.Volume{t.Fatal("recipient exact root")}
   check(dst,r.Root,rows[15].SHA);z,e:=dst.Verify(true);must(e);if !z.OK(){t.Fatal(z.Issues)}
   path:=dst.root;must(dst.Close());dst,e=OpenStore(path);must(e);check(dst,r.Root,rows[15].SHA);must(dst.Close())
  }
 })}
}
