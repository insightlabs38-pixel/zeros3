package main
import("bytes";"crypto/sha256";"encoding";"encoding/binary";"encoding/json";"fmt";"hash";"io";"os";"path/filepath")
func resume5158(state []byte,prefixSum []byte)(hash.Hash,error){
 h:=sha256.New()
 u,ok:=h.(encoding.BinaryUnmarshaler);if !ok{return nil,fmt.Errorf("SHA state unavailable")}
 if e:=u.UnmarshalBinary(state);e!=nil{return nil,e}
 if !bytes.Equal(h.Sum(nil),prefixSum){return nil,fmt.Errorf("prefix digest differs")}
 return h,nil
}
func main(){
 must:=func(e error){if e!=nil{panic(e)}}
 src,pins:=os.Args[1],os.Args[2];b,e:=os.ReadFile(pins);must(e);var pp []pin5153;must(json.Unmarshal(b,&pp))
 enc:=json.NewEncoder(os.Stdout)
 for _,p:=range pp{
  f,e:=os.Open(filepath.Join(src,p.File));must(e);whole:=sha256.New();_,e=io.Copy(whole,f);must(e);if fmt.Sprintf("%x",whole.Sum(nil))!=p.SHA{panic("wrong prior file")}
  n,footer,e:=footer5153(f);must(e)
  h:=sha256.New();nn,e:=io.CopyN(h,io.NewSectionReader(f,0,n),n);must(e);if nn!=n{panic("prefix")}
  digest:=h.Sum(nil);m,ok:=h.(encoding.BinaryMarshaler);if !ok{panic("no marshaler")};state,e:=m.MarshalBinary();must(e)
  // A test-only new binding; never publish a synthetic claim.
  next:=fmt.Sprintf("%x",sha256.Sum256([]byte("test-only-prefix-state:"+p.Commit)));footer2,e:=rebind5153(footer,p,next,p.Gen+1);must(e)
  trailer:=append(binary.LittleEndian.AppendUint32(nil,uint32(len(footer2))),"PAR1"...)
  resumed,e:=resume5158(state,digest);must(e);resumed.Write(footer2);resumed.Write(trailer)
  oracle:=sha256.New();_,e=io.CopyN(oracle,io.NewSectionReader(f,0,n),n);must(e);oracle.Write(footer2);oracle.Write(trailer)
  if !bytes.Equal(resumed.Sum(nil),oracle.Sum(nil)){panic("different full object digest")}
  // Metadata corruption must not be treated as a verified prefix checkpoint.
  damaged:=bytes.Clone(state);damaged[0]^=1;if _,e:=resume5158(damaged,digest);e==nil{panic("corrupt magic accepted")}
  damaged=bytes.Clone(state);damaged[4]^=1;if _,e:=resume5158(damaged,digest);e==nil{panic("corrupt chaining state accepted")}
  if _,e:=resume5158(state[:len(state)-1],digest);e==nil{panic("truncated state accepted")}
  if _,e:=resume5158(state,make([]byte,32));e==nil{panic("wrong trusted prefix digest accepted")}
  must(f.Close())
  must(enc.Encode(map[string]any{"file":p.File,"prefix_bytes":n,"prefix_digest":fmt.Sprintf("%x",digest),"prefix_remainder":n%64,"state_bytes":len(state),"old_footer_bytes":len(footer),"new_footer_bytes":len(footer2),"expected_whole_sha":fmt.Sprintf("%x",oracle.Sum(nil)),"exact":true,"negative_controls":4,"synthetic_receipt_only":true}))
 }
}
