package main
import("bytes";"encoding/binary";"encoding/hex";"errors";"fmt";"os";"strconv")
type pin5153 struct{File,SHA,Commit,Schema,Fields string;Gen uint64}
func parse5153(b []byte)(*tcFields,error){
 if len(b)==0||len(b)>pqFooterMax{return nil,errors.New("footer size")}
 r:=&tcReader{b:b,most:1<<22};m:=r.fields(0)
 if r.err!=nil||len(r.b)!=0||!bytes.Equal(tcAppendFields(nil,m),b){return nil,errors.New("not exact canonical native footer")}
 seen:=map[int16]bool{};for _,f:=range *m{if seen[f.id]{return nil,errors.New("duplicate top level")};seen[f.id]=true}
 if m.index(8)>=0{return nil,errors.New("encrypted metadata")}
 c,ok:=tcGet[[]byte](m,6);if !ok||string(c)!="ZeroS3 typed-parquet version 1"{return nil,errors.New("foreign producer")}
 return m,nil
}
func values5153(m *tcFields)(map[string]*tcFields,error){
 l,ok:=tcGet[*tcList](m,5);if !ok{return nil,errors.New("missing key values")}
 kv,ok:=tcStructs(l);if !ok{return nil,errors.New("not key values")}
 out:=map[string]*tcFields{}
 for _,f:=range kv{k,ok:=tcGet[[]byte](f,1);v,ok2:=tcGet[[]byte](f,2);if !ok||!ok2||v==nil||out[string(k)]!=nil||len(*f)!=2{return nil,errors.New("duplicate or malformed metadata key")};out[string(k)]=f}
 return out,nil
}
func rebind5153(raw []byte,old pin5153,newCommit string,newGen uint64)([]byte,error){
 m,e:=parse5153(raw);if e!=nil{return nil,e};kv,e:=values5153(m);if e!=nil{return nil,e}
 for k,v:=range map[string]string{"zeros3.commitment":old.Commit,"zeros3.generation":strconv.FormatUint(old.Gen,10),"zeros3.schema_hash":old.Schema,"zeros3.fields":old.Fields,"zeros3.state_encoding":"0 missing;1 null;2 present"}{
  if kv[k]==nil{return nil,errors.New("required key absent")};b,ok:=tcGet[[]byte](kv[k],2);if !ok||string(b)!=v{return nil,fmt.Errorf("old receipt differs: %s",k)}
 }
 for _,v:=range []string{old.Commit,old.Schema,newCommit}{d,e:=hex.DecodeString(v);if e!=nil||len(d)!=32{return nil,errors.New("not a digest")}}
 if newGen==0{return nil,errors.New("generation")}
 kv["zeros3.commitment"].set(2,tcBinary,[]byte(newCommit));kv["zeros3.generation"].set(2,tcBinary,[]byte(strconv.FormatUint(newGen,10)))
 return tcAppendFields(nil,m),nil
}
func footer5153(f *os.File)(int64,[]byte,error){
 st,e:=f.Stat();if e!=nil{return 0,nil,e};n:=st.Size();if n<12{return 0,nil,errors.New("too short")}
 var h [4]byte;var tail [8]byte
 if _,e=f.ReadAt(h[:],0);e!=nil||string(h[:])!="PAR1"{return 0,nil,errors.New("header")}
 if _,e=f.ReadAt(tail[:],n-8);e!=nil||string(tail[4:])!="PAR1"{return 0,nil,errors.New("trailer")}
 lenF:=int64(binary.LittleEndian.Uint32(tail[:4]));if lenF<1||lenF>pqFooterMax||lenF>n-12{return 0,nil,errors.New("footer length")}
 at:=n-8-lenF;b:=make([]byte,lenF);_,e=f.ReadAt(b,at);return at,b,e
}
