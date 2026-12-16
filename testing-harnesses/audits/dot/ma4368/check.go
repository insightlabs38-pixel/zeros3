package main
import("bytes";"fmt";"io";"os";"runtime";"testing")
func TestSQLite4368(t *testing.T){
 raw,err:=os.ReadFile(os.Getenv("MA4364_DB"));if err!=nil{t.Fatal(err)}
 src:=sqlite4364Src{}
 head,nodes,err:=sqliteEncode(bytes.NewReader(raw),int64(len(raw)),func(id [32]byte,b []byte,_ bool)error{src[id]=bytes.Clone(b);return nil})
 if err!=nil||len(nodes)<3{t.Fatal(err,len(nodes))}
 rep:=&repObject{Kind:repKindSQLite,Recipe:head,Size:int64(len(raw))}
 for _,id:=range nodes{rep.Members=append(rep.Members,repMember{Role:repStored,SHA:id,Size:int64(len(src[id]))})}
 c:=&repCall{Rep:rep,env:&repEnv{Src:src}}
 cases:=[][2]int64{{0,8},{4097,19},{64*4096-2,12},{128*4096+400,10*4096},{4096,63*4096},{0,int64(len(raw))}}
 for _,x:=range cases{
  a,b:=new(bytes.Buffer),new(bytes.Buffer)
  e,ee:=sqliteReadRange(c,x[0],x[1],a),sqliteScopedRange(c,x[0],x[1],b)
  if fmt.Sprint(e)!=fmt.Sprint(ee)||e!=nil||!bytes.Equal(a.Bytes(),b.Bytes())||!bytes.Equal(b.Bytes(),raw[x[0]:x[0]+x[1]]){t.Fatal("range differs",x,e,ee)}
 }
 for _,q:=range cases[:4]{for arm:=range 2{
  var a,b runtime.MemStats
  runtime.ReadMemStats(&a)
  for j:=range 96{
   _=j
   var e error
   if arm==0{e=sqliteReadRange(c,q[0],q[1],io.Discard)}else{e=sqliteScopedRange(c,q[0],q[1],io.Discard)}
   if e!=nil{t.Fatal(e)}
  }
  runtime.ReadMemStats(&b)
  t.Logf("scoped SQLite bytes=%d off=%d arm=%d alloc=%d calls=96",q[1],q[0],arm,b.TotalAlloc-a.TotalAlloc)
 }}
}
