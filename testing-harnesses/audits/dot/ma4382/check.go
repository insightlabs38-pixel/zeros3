package main
import("bytes";"fmt";"net/http";"net/http/httptest";"reflect";"testing")
func TestMA4382ActualPackReport(t *testing.T){
 s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)}
 defer s.Close();if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
 creds:=Credentials{AccessKeyID:"MA4382",SecretAccessKey:"fixture-local"}
 ts:=httptest.NewServer(NewServer(s,creds,"us-east-1"));defer ts.Close()
 cfg:=syncClientConfig{Endpoint:ts.URL,Bucket:"b",Creds:creds,HTTPClient:ts.Client(),Region:"us-east-1"}
 vals:=[][]byte{}
 for j:=range 12{
  data:=bytes.Repeat([]byte(fmt.Sprintf("directory physical record %02d/",j)),3400)
  r,b,e:=cfg.signAndDo(t.Context(),http.MethodPut,fmt.Sprintf("/b/o-%02d",j),data,nil)
  if e!=nil||r.StatusCode!=200{t.Fatal("upload",e,string(b))}
  vals=append(vals,data);s.sealSegments()
 }
 st:=s.packSnap()
 if len(st.packs)<8{t.Fatal("did not produce real pack inventory",len(st.packs))}
 rr,e:=s.reachabilityScan(false,nil);if e!=nil||!rr.OK(){t.Fatal("reachability",e)}
 c:=usageCountsFull(st,rr.liveSet())
 for _,pct:=range []int{0,25,75,100}{
  v:=&packState{packs:st.packs,levels:st.levels,gone:make([]uint64,(len(st.packs)+63)/64+1)}
  for j:=range v.packs{if (j*37)%100<pct{v.gone[j>>6]|=uint64(1)<<uint(j&63)}}
  // Reproduction doesn't retire anything: compare generated snapshot
  // masks against real resident metadata and real independent liveness.
  v.gone[len(v.gone)-1]=^uint64(0)
  a,b:=usagesFromCountsFull(v,c),usagesFromCounts(v,c)
  if !reflect.DeepEqual(a,b){t.Fatal("placement input changed",pct,len(a),len(b))}
  t.Logf("MA4382 exact physical roster pct=%d packs=%d present=%d",pct,len(st.packs),len(b))
 }
 for j,w:=range vals{
  r,b,e:=cfg.signAndDo(t.Context(),http.MethodGet,fmt.Sprintf("/b/o-%02d",j),nil,nil)
  if e!=nil||r.StatusCode!=200||!bytes.Equal(b,w){t.Fatal("signed body",j,e)}
 }
}
