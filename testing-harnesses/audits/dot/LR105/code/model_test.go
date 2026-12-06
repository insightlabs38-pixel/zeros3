package main

import (
 "bytes"
 "compress/flate"
 "encoding/binary"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "testing"
)
type recRef104 struct{ sum [32]byte; size uint32 }

func copyRefs104(t *testing.T, records [][]chunkRef)[][]recRef104{
 out:=make([][]recRef104,len(records))
 for i,l:=range records{
  out[i]=make([]recRef104,len(l))
  for j,r:=range l{
   d,e:=decodeHexSHA256(r.SHA256);if e!=nil{t.Fatal(e)}
   out[i][j]=recRef104{d,uint32(r.Length)}
  }
 }
 return out
}
func compareRefs104(t *testing.T,tuples [][]recRef104,ref [][]chunkRef){
 if len(tuples)!=len(ref){t.Fatal("recipe count changed")}
 for i,r:=range ref{
  if len(r)!=len(tuples[i]){t.Fatal("ref count changed")}
  for j,e:=range r{
   v:=tuples[i][j]
   if e.Length!=int64(v.size)||e.SHA256!=hex.EncodeToString(v.sum[:]){t.Fatal("changed digest or length")}
  }
 }
}
func coded104(t *testing.T,input [][]recRef104,group int)[]byte{
 var b []byte
 for from:=0;from<len(input);from+=group{
  chunks:=input[from:min(from+group,len(input))]
  index:=map[recRef104]int{};var table []recRef104
  for _,line:=range chunks{for _,r:=range line{if _,ok:=index[r];!ok{index[r]=len(table);table=append(table,r)}}}
  b=binary.AppendUvarint(b,uint64(len(chunks)));b=binary.AppendUvarint(b,uint64(len(table)))
  for _,r:=range table{b=append(b,r.sum[:]...);b=binary.AppendUvarint(b,uint64(r.size))}
  for _,line:=range chunks{b=binary.AppendUvarint(b,uint64(len(line)));for _,r:=range line{b=binary.AppendUvarint(b,uint64(index[r]))}}
 }
 return b
}
func uncoded104(t *testing.T,b []byte)[][]recRef104{
 var out [][]recRef104
 u:=func()int{
  v,n:=binary.Uvarint(b);if n<=0||v>1<<24{t.Fatal("bad model integer")}
  b=b[n:];return int(v)
 }
 for len(b)>0{
  lines,items:=u(),u()
  table:=make([]recRef104,items)
  for i:=range table{if len(b)<32{t.Fatal("short model digest")};copy(table[i].sum[:],b[:32]);b=b[32:];table[i].size=uint32(u())}
  for range lines{
   list:=make([]recRef104,u())
   for j:=range list{idx:=u();if idx>=len(table){t.Fatal("bad model ordinal")};list[j]=table[idx]}
   out=append(out,list)
  }
 }
 return out
}
func compress104(t *testing.T,src []byte)int{
 var raw bytes.Buffer
 w,e:=flate.NewWriter(&raw,flate.BestSpeed);if e!=nil{t.Fatal(e)}
 if _,e=w.Write(src);e!=nil{t.Fatal(e)}
 if e=w.Close();e!=nil{t.Fatal(e)}
 n:=raw.Len()
 rd:=flate.NewReader(&raw)
 got,e:=io.ReadAll(rd);rd.Close()
 if e!=nil||!bytes.Equal(src,got){t.Fatal("codec modeling changed bytes")}
 return n
}
func measureRecipe104(t *testing.T,kind string,pool []ingestResult,n int){
 rows:=make([][]chunkRef,n);for i:=range rows{rows[i]=pool[i%len(pool)].chunks}
 raw,e:=json.Marshal(rows);if e!=nil{t.Fatal(e)}
 var parsed [][]chunkRef
 if e=json.Unmarshal(raw,&parsed);e!=nil{t.Fatal(e)}
 ints:=copyRefs104(t,rows)
 compareRefs104(t,ints,parsed)
 fmt.Printf("LR104MODEL %s %d json %d %d\n",kind,n,len(raw),compress104(t,raw))
 var dense []byte
 for _,line:=range ints {dense=binary.AppendUvarint(dense,uint64(len(line)));for _,v:=range line{dense=append(dense,v.sum[:]...);dense=binary.AppendUvarint(dense,uint64(v.size))}}
 rest:=dense
 var decoded [][]recRef104
 for len(rest)>0{
  cnt,k:=binary.Uvarint(rest);if k<=0{t.Fatal("short dense count")};rest=rest[k:]
  row:=make([]recRef104,int(cnt))
  for j:=range row{if len(rest)<32{t.Fatal("short dense digest")};copy(row[j].sum[:],rest[:32]);rest=rest[32:];ln,m:=binary.Uvarint(rest);if m<=0{t.Fatal("short dense length")};row[j].size=uint32(ln);rest=rest[m:]}
  decoded=append(decoded,row)
 }
 compareRefs104(t,decoded,rows)
 fmt.Printf("LR104MODEL %s %d dense %d %d\n",kind,n,len(dense),compress104(t,dense))
 for _,group:=range []int{4,16,72}{
  got:=coded104(t,ints,group);compareRefs104(t,uncoded104(t,got),rows)
  fmt.Printf("LR104MODEL %s %d dict%d %d %d\n",kind,n,group,len(got),compress104(t,got))
 }
}
