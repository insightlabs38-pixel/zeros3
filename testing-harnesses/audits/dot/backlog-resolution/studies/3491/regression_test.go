package main
import("crypto/sha256";"encoding/json";"fmt";"io";"os";"path/filepath";"slices";"testing")
func TestBacklogNativeTrainingProtection3491(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type receipt struct{Seed,Cut int;Bytes int64;SHA256 string;Tensors map[string]string}
 var rows []receipt;b,e:=os.ReadFile("/tmp/zs-resume/studies/3490/out/producer.json");must(e);must(json.Unmarshal(b,&rows))
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
 root:="/workspace/scratch/59970b1bf780/zs-training3490-a";var prior []string
 for _,x:=range rows{src:=filepath.Join(root,fmt.Sprintf("%d-%d",x.Seed,x.Cut),"state.safetensors")
  d:=t.TempDir();st,e:=protectFile(src,8,2,"",[]string{d},false);must(e);if st.Bytes!=x.Bytes||st.SHA256!=x.SHA256{t.Fatal("producer source binding",st,x)}
  files,e:=filepath.Glob(filepath.Join(d,"*"));must(e);slices.Sort(files);if len(files)!=10{t.Fatal(files)};var physical int64;for _,p:=range files{a,e:=os.Stat(p);must(e);physical+=a.Size()}
  out:=filepath.Join(t.TempDir(),"state.safetensors");cases:=0
  for i:=0;i<len(files);i++{for j:=i+1;j<len(files);j++{var survivors []string;for n,p:=range files{if n!=i&&n!=j{survivors=append(survivors,p)}}
   r,e:=recoverFile(nil,survivors,out);must(e);if r.SHA256!=x.SHA256||r.Bytes!=x.Bytes{t.Fatal("recovered receipt",r)};f,e:=os.Open(out);must(e);h:=sha256.New();n,e:=io.Copy(h,f);must(e);must(f.Close());if n!=x.Bytes||fmt.Sprintf("%x",h.Sum(nil))!=x.SHA256{t.Fatal("exact actual wire",i,j)};cases++;if i!=8||j!=9{must(os.Remove(out))}
  }}
  // All surviving data columns alone are valid. A foreign-generation parity must not be accepted.
  if x.Cut==5{mixed:=append(slices.Clone(files[:7]),prior[8]);if r,e:=recoverFile(nil,mixed,"");e==nil{t.Fatal("mixed optimizer generations accepted",r)}}
  if x.Cut==4{prior=files}
  if _,e:=recoverFile(nil,files[:7],"");e==nil{t.Fatal("three absent columns unexpectedly complete")}
  ck,e:=s.CheckpointSave(filepath.Dir(out),"",0,nil,false,true);must(e);if !ck.Status.Complete{t.Fatal("native checkpoint incomplete",ck)}
  rd,e:=s.CheckpointOpen(ck.Root.Tree,ck.Root.Gen);must(e);tensors:=rd.Tensors();if len(tensors)!=len(x.Tensors){t.Fatal("tensor inventory",len(tensors),len(x.Tensors))}
  for i:=range tensors{z:=&tensors[i];h:=sha256.New();must(rd.Write(h,z,nil,nil));if fmt.Sprintf("%x",h.Sum(nil))!=x.Tensors[z.Name]{t.Fatal("tensor mismatch",z.Name)}};must(rd.Close())
  t.Logf("actual seed=%d step=%d checkpoint=%d protected=%d all %d pair losses exact, %d native tensors exact",x.Seed,x.Cut,x.Bytes,physical,cases,len(tensors))
 }
 z,e:=s.Verify(true);must(e);if !z.OK(){t.Fatal(z.Issues)}
}
