package main
import("crypto/sha256";"fmt";"os";"path/filepath")

type row struct{sha [32]byte;n uint32}
type hmap map[[32]byte]uint32
type recipe struct{ids,lens []uint32}
func doc(data []byte)[]row{
 r:=make([]row,0,len(data)/65536+1)
 for len(data)>0{n:=findCDCBoundary(data);r=append(r,row{sha256.Sum256(data[:n]),uint32(n)});data=data[n:]}
 return r
}
func (d *recipe) append(rs []row, ids hmap, hashes *[][32]byte){
 for _,v:=range rs{
  k,ok:=ids[v.sha]
  if !ok{k=uint32(len(*hashes));ids[v.sha]=k;*hashes=append(*hashes,v.sha)}
  d.ids=append(d.ids,k);d.lens=append(d.lens,v.n)
 }
}
func check(d recipe, want []row, hashes [][32]byte){
 if len(d.ids)!=len(want)||len(d.lens)!=len(want){panic("length changed")}
 for i,k:=range d.ids{if d.lens[i]!=want[i].n||hashes[k]!=want[i].sha{panic("row changed")}}
}
func ixWidth(n int)int{
 if n<=256{return 1};if n<=65536{return 2};return 4
}
func main(){
 var dict [][32]byte
 var lists [][]row
 mapGlobal:=make(hmap)
 var all int
 fmt.Printf("name\tbytes\trefs\tunique\tlocal_ideal\tbaseline\tnew_global\n")
 for _,f:=range os.Args[1:]{
  b,e:=os.ReadFile(f);if e!=nil{panic(e)}
  rs:=doc(b);lists=append(lists,rs);all+=len(rs)
  var hashes [][32]byte
  var l,g recipe
  l.append(rs,make(hmap),&hashes);check(l,rs,hashes)
  prev:=len(dict);g.append(rs,mapGlobal,&dict);check(g,rs,dict)
  fmt.Printf("%s\t%d\t%d\t%d\t%d\t%d\t%d\n",filepath.Base(filepath.Dir(f))+"/"+filepath.Base(f),len(b),len(rs),len(hashes),32*len(hashes)+(4+ixWidth(len(hashes)))*len(rs),36*len(rs),len(dict)-prev)
 }
 fmt.Printf("sum\trefs=%d\tunique=%d\tdirect=%d\tglobal_ideal=%d\n",all,len(dict),36*all,32*len(dict)+(4+ixWidth(len(dict)))*all)
}
