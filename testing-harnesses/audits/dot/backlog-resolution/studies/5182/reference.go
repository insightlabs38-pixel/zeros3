package main
import("bytes";"crypto/sha256";"encoding";"encoding/hex";"encoding/json";"fmt";"os";"path/filepath";"runtime")
type Receipt struct{Source string;Offset,Aligned int;Prefix,Whole string;AlignedState,FullState []byte}
func must(e error){if e!=nil{panic(e)}}
func main(){
 if len(os.Args)!=5{panic("mode source1 source2 receipt")}
 mode:=os.Args[1];paths:=os.Args[2:4];out:=os.Args[4]
 if mode=="write"{
  var receipts []Receipt
  for _,p:=range paths{
   b,e:=os.ReadFile(p);must(e)
   for _,n:=range []int{1,63,64,65,4095,4096,4097,1048575}{
    if n>len(b){continue};at:=n/sha256.BlockSize*sha256.BlockSize
    a:=sha256.New();a.Write(b[:at]);as,e:=a.(encoding.BinaryMarshaler).MarshalBinary();must(e)
    f:=sha256.New();f.Write(b[:n]);fs,e:=f.(encoding.BinaryMarshaler).MarshalBinary();must(e)
    prefix:=hex.EncodeToString(f.Sum(nil));suffix:=[]byte("actual derived footer replacement proof")
    h:=sha256.New();h.Write(b[:n]);h.Write(suffix)
    receipts=append(receipts,Receipt{filepath.Base(p),n,at,prefix,hex.EncodeToString(h.Sum(nil)),as,fs})
   }
  }
  b,e:=json.Marshal(receipts);must(e);must(os.WriteFile(out,b,0600));fmt.Printf("writer=%s receipts=%d\n",runtime.Version(),len(receipts));return
 }
 b,e:=os.ReadFile(out);must(e);var rs []Receipt;must(json.Unmarshal(b,&rs))
 for _,r:=range rs{
  var raw []byte
  for _,p:=range paths{if filepath.Base(p)==r.Source{raw,e=os.ReadFile(p);must(e)}}
  if raw==nil||r.Aligned!=r.Offset/sha256.BlockSize*sha256.BlockSize||r.Offset-r.Aligned>=sha256.BlockSize{panic("receipt")}
  a:=sha256.New();must(a.(encoding.BinaryUnmarshaler).UnmarshalBinary(r.AlignedState))
  direct:=sha256.Sum256(raw[:r.Aligned]);if !bytes.Equal(a.Sum(nil),direct[:]){panic("aligned state")}
  a.Write(raw[r.Aligned:r.Offset]);if hex.EncodeToString(a.Sum(nil))!=r.Prefix{panic("aligned prefix")}
  f:=sha256.New();must(f.(encoding.BinaryUnmarshaler).UnmarshalBinary(r.FullState))
  if hex.EncodeToString(f.Sum(nil))!=r.Prefix{panic("full prefix")}
  suffix:=[]byte("actual derived footer replacement proof");a.Write(suffix);f.Write(suffix)
  if !bytes.Equal(a.Sum(nil),f.Sum(nil))||hex.EncodeToString(a.Sum(nil))!=r.Whole{panic("whole hash")}
  fmt.Printf("reader=%s source=%s offset=%d aligned=%d fetched_tail=%d state_bytes=%d exact=true\n",runtime.Version(),r.Source,r.Offset,r.Aligned,r.Offset-r.Aligned,len(r.AlignedState))
 }
}
