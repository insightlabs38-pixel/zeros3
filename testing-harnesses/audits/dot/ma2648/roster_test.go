package main

import(
 "bytes"
 "encoding/binary"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "os"
 "reflect"
 "runtime"
 "slices"
 "testing"
 "time"
)

type ma48Chunk struct {SHA string `json:"sha256"`; Length uint32 `json:"length"`}
type ma48Row struct{Key string `json:"key"`; Version string `json:"version_id"`; Metadata map[string]string `json:"metadata"`; Chunks []ma48Chunk `json:"chunks,omitempty"`; Roster int `json:"roster,omitempty"`}
type ma48Packet struct{Version int `json:"version"`;Items []ma48Row `json:"items"`;Rosters [][]ma48Chunk `json:"rosters,omitempty"`}
type ma48Hint struct{N int;Ends [3]ma48Chunk}

func ma48Group(base ma48Packet)([]byte,int,int,error){
 const minRefs=32
 room:=0
 for _,item:=range base.Items{if len(item.Chunks)>=minRefs{room++}}
 if room<2{v,e:=json.Marshal(base);return v,0,0,e}
 // A small candidate mask limits exact-key examination but is never
 // treated as an equality proof. Four entries bound skewed buckets.
 const maxPeers=4
 candidates:=make(map[ma48Hint][]int,room)
 byPrevious:=map[int]int{}
 var copyRows []ma48Row
 var rosters [][]ma48Chunk
 probes:=0
 for i,row:=range base.Items{
  list:=row.Chunks
  if len(list)<minRefs{continue}
  k:=ma48Hint{len(list),[3]ma48Chunk{list[0],list[len(list)/2],list[len(list)-1]}}
  peers:=candidates[k]
  found:=-1
  for _,prior:=range peers{
   probes++
   if slices.Equal(base.Items[prior].Chunks,list){found=prior;break}
  }
  if found<0{
   if len(peers)<maxPeers{candidates[k]=append(peers,i)}
   continue
  }
  if copyRows==nil{copyRows=slices.Clone(base.Items)}
  ref,ok:=byPrevious[found]
  if !ok{
   rosters=append(rosters,base.Items[found].Chunks)
   ref=len(rosters)
   byPrevious[found]=ref
   copyRows[found].Chunks=nil;copyRows[found].Roster=ref
  }
  copyRows[i].Chunks=nil;copyRows[i].Roster=ref
 }
 if len(rosters)!=0{base.Items=copyRows;base.Rosters=rosters}
 v,e:=json.Marshal(base)
 return v,len(rosters),probes,e
}
func ma48Refs(t *testing.T,n string)[]ma48Chunk{
 b,e:=os.ReadFile(os.Getenv("MA2648_"+n))
 if e!=nil||len(b)%36!=0||len(b)==0{t.Fatal("wrong captured refs",n,e)}
 a:=make([]ma48Chunk,0,len(b)/36)
 for i:=0;i<len(b);i+=36{
  a=append(a,ma48Chunk{hex.EncodeToString(b[i:i+32]),binary.LittleEndian.Uint32(b[i+32:i+36])})
 }
 return a
}
func TestMA2648CheapSourceRosterGate(t *testing.T){
 a,b,c,d:=ma48Refs(t,"cmake5"),ma48Refs(t,"cmake6"),ma48Refs(t,"curl23"),ma48Refs(t,"curl24")
 var aliases,near,tiny,overlap [][]ma48Chunk
 for range 12 {aliases=append(aliases,slices.Clone(b))}
 for i:=range 32{
  different:=slices.Clone(b);different[1].SHA=fmt.Sprintf("%064x",100+i)
  near=append(near,different)
 }
 for i:=range 200{tiny=append(tiny,[]ma48Chunk{{fmt.Sprintf("%064x",i),4096}})}
 for i:=range 4{overlap=append(overlap,b[i*8:420+i*8])}
 cases:=[]struct{name string; lists [][]ma48Chunk}{
  {"distinct_releases",[][]ma48Chunk{a,b,c,d}},{"aliases",aliases},{"mixed",[][]ma48Chunk{a,b,c,d,a,b,c,d}},
  {"same_sample_but_not_equal",near},{"unique_tiny",tiny},{"partial_overlap",overlap},
 }
 for _,z:=range cases{
  p:=ma48Packet{Version:3}
  for i,list:=range z.lists{p.Items=append(p.Items,ma48Row{Key:fmt.Sprintf("archive/%03d",i),Version:fmt.Sprint(i+100),Metadata:map[string]string{"cohort":z.name},Chunks:list})}
  stock,e:=json.Marshal(p);if e!=nil{t.Fatal(e)}
  for rep:=range 9{for j:=range 3{
   arm:=(rep+j)%3
   var left,right runtime.MemStats
   var got []byte; var count,scans int
   runtime.ReadMemStats(&left);start:=time.Now()
   if arm==2{got,count,scans,e=ma48Group(p)}else{got,e=json.Marshal(p)}
   ns:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&right)
   if e!=nil{t.Fatal(e)}
   if arm!=2&&!bytes.Equal(got,stock){t.Fatal("stock changed")}
   var round ma48Packet
   if e=json.Unmarshal(got,&round);e!=nil{t.Fatal(e)}
   for i:=range round.Items{
    v:=&round.Items[i]
    if v.Roster<0||v.Roster>len(round.Rosters){t.Fatal("out of bounds")}
    if v.Roster!=0{v.Chunks, v.Roster=round.Rosters[v.Roster-1],0}
   }
   round.Rosters=nil
   if !reflect.DeepEqual(p,round)||scans>len(p.Items)*4{t.Fatal("not exact or unbounded",z.name)}
   t.Logf("MA2648 cohort=%s rep=%d arm=%d bytes=%d alloc=%d ns=%d rosters=%d comparisons=%d",z.name,rep,arm,len(got),right.TotalAlloc-left.TotalAlloc,ns,count,scans)
  }}
 }
}
