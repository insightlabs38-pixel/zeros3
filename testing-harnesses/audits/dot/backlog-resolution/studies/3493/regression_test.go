package main
import("bytes";"crypto/sha256";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeTrainingCut3493(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type ref struct{Name string;ManifestSHA string `json:"manifest_sha"`;StateSHA string `json:"state_sha"`;Step uint64;TensorCount int `json:"tensor_count"`}
 var refs []ref;b,e:=os.ReadFile("/tmp/zs-resume/studies/3492/out/producer.json");must(e);must(json.Unmarshal(b,&refs))
 root:="/workspace/scratch/59970b1bf780/zs-training3492-a";s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
 var tree string;var gen uint64
 for _,x:=range refs{d:=filepath.Join(root,x.Name);r,e:=s.CheckpointSave(d,tree,gen,nil,false,true);must(e);a,e:=s.CheckpointVerifyTrainingCut(r.Root.Tree,r.Root.Gen);must(e);if a.ManifestSHA256!=x.ManifestSHA||a.Manifest.Step!=x.Step||len(a.Manifest.Tensors)!=x.TensorCount||a.Manifest.Files[0].SHA256!=x.StateSHA||a.Commitment!=fmt.Sprintf("%x",r.Root.Commitment())||a.TensorBytes<=0||a.FileBytes<=a.TensorBytes{t.Fatal("actual producer receipt",a)}
  if gen!=0{z,e:=s.CheckpointVerifyTrainingCut(tree,gen);must(e);if z.Generation!=gen||z.ManifestSHA256==a.ManifestSHA256{t.Fatal("old exact generation",z)}}
  tree,gen=r.Root.Tree,r.Root.Gen;t.Logf("actual %s gen=%d raw=%d tensor=%d manifest=%s",x.Name,gen,a.FileBytes,a.TensorBytes,a.ManifestSHA256)
 }
 good:=filepath.Join(root,"17-4");original,e:=os.ReadFile(filepath.Join(good,"training-cut.json"));must(e);state,e:=os.ReadFile(filepath.Join(good,"state.safetensors"));must(e)
 for _,kind:=range []string{"missing-rng","empty-sampler","wrong-phase","truncate-inventory","wrong-digest","wrong-shape","unbound-file","duplicate-tensor","unknown-field","trailing","mixed-generation"}{
  d:=t.TempDir();var m TrainingCutManifest;must(json.Unmarshal(original,&m));switch kind{case "missing-rng":m.RNG=nil;case "empty-sampler":m.Sampler=[]byte("{}");case "wrong-phase":m.Phase="partial";case "truncate-inventory":m.Tensors=m.Tensors[1:];case "wrong-digest":m.Tensors[0].SHA256=fmt.Sprintf("%x",sha256.Sum256([]byte("other")));case "wrong-shape":m.Tensors[0].Shape=[]int64{999};case "unbound-file":m.Files=nil;case "duplicate-tensor":m.Tensors=append(m.Tensors,m.Tensors[0])}
  b,e:=json.Marshal(m);must(e);if kind=="unknown-field"{b=append(bytes.Clone(b[:len(b)-1]),[]byte(",\"unknown\":1}")...)};if kind=="trailing"{b=append(b,[]byte("\n{}")...)}
  in:=state;if kind=="mixed-generation"{in,e=os.ReadFile(filepath.Join(root,"17-5/state.safetensors"));must(e)}
  must(os.WriteFile(filepath.Join(d,"training-cut.json"),b,0o600));must(os.WriteFile(filepath.Join(d,"state.safetensors"),in,0o600))
  r,e:=s.CheckpointSave(d,"",0,nil,false,true);must(e);if a,e:=s.CheckpointVerifyTrainingCut(r.Root.Tree,r.Root.Gen);e==nil{t.Fatal("invalid cut accepted",kind,a)}
 }
 z,e:=s.Verify(true);must(e);if !z.OK(){t.Fatal(z.Issues)}
}
