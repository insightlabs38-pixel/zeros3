package main
import("bytes";"context";"crypto/sha256";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeMeshoptQuaternion4177(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var rows []struct{Name,Prefilter,Wasm,Reference,PrefilterSHA,WasmSHA,ReferenceSHA string;Count int;Bits int}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4176/out/holdout-manifest.json");must(e);must(json.Unmarshal(b,&rows));if len(rows)!=468{t.Fatal("actual derived holdout")}
 items,distinct:=0,0
 for _,q:=range rows{
  read:=func(p,h string)[]byte{b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4176_FIXTURES"),p));must(e);if fmt.Sprintf("%x",sha256.Sum256(b))!=h||len(b)!=q.Count*8{t.Fatal(q.Name,p)};return b}
  raw,w,r:=read(q.Prefilter,q.PrefilterSHA),read(q.Wasm,q.WasmSHA),read(q.Reference,q.ReferenceSHA)
  b:=make([]byte,len(raw));must(meshoptQuaternionFloat32(ctx,b,raw));if !bytes.Equal(b,w){t.Fatal("alternate WASM exact",q.Name)}
  v,e:=DecodeExactMeshoptPostfilter(ctx,raw,8,"QUATERNION",sha256.Sum256(w),4<<20);must(e);if !bytes.Equal(v,w){t.Fatal("exact expected WASM",q.Name)}
  v,e=DecodeExactMeshoptPostfilter(ctx,raw,8,"QUATERNION",sha256.Sum256(r),4<<20);must(e);if !bytes.Equal(v,r){t.Fatal("exact expected scalar",q.Name)}
  if !bytes.Equal(w,r){distinct++}
  if v,e:=DecodeExactMeshoptPostfilter(ctx,raw,8,"QUATERNION",[32]byte{1},4<<20);e==nil||v!=nil{t.Fatal("unverified variant",q.Name)}
  items+=q.Count
 }
 if items!=113364||distinct!=38{t.Fatal("holdout accounting",items,distinct)}
 t.Logf("actual-derived independent original rotations views=%d elements=%d distinct scalar/SIMD outputs=%d, both independently expected identities exact",len(rows),items,distinct)
 c,cancel:=context.WithCancel(ctx);cancel();if v,e:=DecodeExactMeshoptPostfilter(c,make([]byte,8),8,"QUATERNION",[32]byte{1},64);e==nil||v!=nil{t.Fatal("cancelled")}
}
