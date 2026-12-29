// SPDX-License-Identifier: 0BSD
// Whole-block inverse of xz v5.8.1 liblzma simple/x86.c (Igor Pavlov,
// Lasse Collin). Adapted to a standalone bounded Go byte-slice decoder.
package main
import("crypto/sha256";"encoding/binary";"encoding/json";"fmt";"os";"path/filepath")
func bcjInverse(p []byte,start uint32){
 if len(p)<5{return};mask,previous:=uint32(0),^uint32(4);if start-previous>5{previous=start-5};bitnum:=[5]uint32{0,1,2,2,3};isSign:=func(b byte)bool{return b==0||b==255}
 for i:=0;i<=len(p)-5;{
  if p[i]!=0xe8&&p[i]!=0xe9{i++;continue};offset:=start+uint32(i)-previous;previous=start+uint32(i)
  if offset>5{mask=0}else{for j:=uint32(0);j<offset;j++{mask=(mask&0x77)<<1}}
  top:=p[i+4];if !isSign(top)||mask>>1>4||mask>>1==3{i++;mask|=1;if isSign(top){mask|=0x10};continue}
  src:=binary.LittleEndian.Uint32(p[i+1:]);var dst uint32
  for{dst=src-(start+uint32(i)+5);if mask==0{break};n:=bitnum[mask>>1];if !isSign(byte(dst>>(24-8*n))){break};src=dst^((uint32(1)<<(32-8*n))-1)}
  sign:=byte(^(((dst>>24)&1)-1));binary.LittleEndian.PutUint32(p[i+1:],dst&0xffffff|uint32(sign)<<24);i+=5;mask=0
 }
}
func main(){
 type Row struct{Name string;Start uint32 `json:"start_offset"`;Size int;Filtered string `json:"filtered_sha"`;Raw string `json:"raw_sha"`;Changed int `json:"changed_bytes"`}
 var m struct{Rows []Row;Actual,Controls int};b,e:=os.ReadFile(os.Args[1]);if e!=nil{panic(e)};if e=json.Unmarshal(b,&m);e!=nil{panic(e)};var total,changed int
 for _,r:=range m.Rows{p,e:=os.ReadFile(filepath.Join(os.Args[2],r.Name+".filtered"));if e!=nil{panic(e)};if len(p)!=r.Size||fmt.Sprintf("%x",sha256.Sum256(p))!=r.Filtered{panic("producer identity")};bcjInverse(p,r.Start);if fmt.Sprintf("%x",sha256.Sum256(p))!=r.Raw{panic(fmt.Sprintf("inverse mismatch %s",r.Name))};total+=len(p);changed+=r.Changed};fmt.Printf("actual=%d controls=%d decoded_bytes=%d changed_bytes=%d all exact\n",m.Actual,m.Controls,total,changed)
}
