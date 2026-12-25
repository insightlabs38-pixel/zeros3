package main
import(
 "bytes"
 "fmt"
 "os"
 "path/filepath"
 "testing"
)
func TestBacklogDatasetGroup1034Integration(t *testing.T){
 root:=os.Getenv("ZEROS3_BACKLOG_1034_ROOT")
 raw,err:=os.ReadFile(filepath.Join(root,"stem918-corpus","test_data.h5"));mustOK(t,err)
 s:=newTestStore(t);mustOK(t,s.CreateBucket("b"));cfg:=df145Serve(t,s)
 var refs []datasetRef;want:=map[string][]byte{}
 for i:=0;i<8;i++{
  key:=fmt.Sprintf("src-%02d",i);off:=i*197123;body:=raw[off:off+(512<<10)]
  // Each source remains a complete ordinary object with its original metadata.
  _,err:=s.PutObject("b",key,body,"application/x-hdf5",map[string]string{"case":key});mustOK(t,err)
  url:="s3://b/"+key
  names:=[]string{key+"/left",key+"/right",key+"/whole"}
  refs=append(refs,datasetRef{key:names[0],url:url,off:1000,n:123456},datasetRef{key:names[1],url:url,off:300001,n:12221},datasetRef{key:names[2],url:url,n:-1})
  want[names[0]]=body[1000:124456];want[names[1]]=body[300001:312222];want[names[2]]=body
 }
 refs=append(refs,datasetRef{key:"literal",n:-1,data:[]byte("opaque")});want["literal"]=[]byte("opaque")
 al,err:=datasetAlign(cfg,refs);mustOK(t,err);if al.Objects!=8||al.Bytes!=8*(512<<10){t.Fatalf("alignment summary %+v",al)}
 for i:=range 8{key:=fmt.Sprintf("src-%02d",i);_,body,e:=s.GetObject("b",key);mustOK(t,e);if !bytes.Equal(body,want[key+"/whole"]){t.Fatal("source identity")};_,m,e:=s.HeadObject("b",key);mustOK(t,e);if m.ContentType!="application/x-hdf5"||len(m.Metadata)!=1||m.Metadata[0].Value!=key{t.Fatal("source metadata")}}
 again,err:=datasetAlign(cfg,refs);mustOK(t,err);if again.Reused!=again.Bytes{t.Fatalf("repeat alignment reuse %+v",again)}
 res,err:=datasetZarr(cfg,refs,"b","view/",2);mustOK(t,err);if res.Objects!=len(want){t.Fatalf("view summary %+v",res)}
 for key,b:=range want{_,x,e:=s.GetObject("b","view/"+key);mustOK(t,e);if !bytes.Equal(x,b){t.Fatal("exact local view",key)}}
 vr,e:=s.Verify(true);if e!=nil||!vr.OK(){t.Fatal("native deep",e,vr.Issues)}
}
