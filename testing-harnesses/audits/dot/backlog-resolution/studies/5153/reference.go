package main
import("bytes";"crypto/sha256";"encoding/binary";"encoding/hex";"encoding/json";"errors";"fmt";"io";"os";"path/filepath";"strconv")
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
func main(){
 must:=func(e error){if e!=nil{panic(e)}}
 src,out,pins:=os.Args[1],os.Args[2],os.Args[3];b,e:=os.ReadFile(pins);must(e);var pp []pin5153;must(json.Unmarshal(b,&pp));must(os.MkdirAll(out,0700));enc:=json.NewEncoder(os.Stdout)
 for _,p:=range pp{
  f,e:=os.Open(filepath.Join(src,p.File));must(e);h:=sha256.New();_,e=io.Copy(h,f);must(e);if fmt.Sprintf("%x",h.Sum(nil))!=p.SHA{panic("fixture digest")}
  at,raw,e:=footer5153(f);must(e)
  // Synthetic receipt is explicitly test-only; no publication or actual new-root claim.
  newCommit:=fmt.Sprintf("%x",sha256.Sum256([]byte("test-only-rebind:"+p.Commit)));newGen:=p.Gen+1000000
  fresh,e:=rebind5153(raw,p,newCommit,newGen);must(e)
  np:=p;np.Commit,np.Gen=newCommit,newGen
  back,e:=rebind5153(fresh,np,p.Commit,p.Gen);must(e);if !bytes.Equal(back,raw){panic("non-reversible footer")}
  bad:=p;bad.Commit=newCommit;if _,e=rebind5153(raw,bad,newCommit,newGen);e==nil{panic("wrong commitment accepted")}
  bad=p;bad.Schema=newCommit;if _,e=rebind5153(raw,bad,newCommit,newGen);e==nil{panic("wrong schema accepted")}
  m,e:=parse5153(raw);must(e);kv,e:=values5153(m);must(e);l,_:=tcGet[*tcList](m,5);l.items=append(l.items,kv["zeros3.commitment"]);if _,e=rebind5153(tcAppendFields(nil,m),p,newCommit,newGen);e==nil{panic("duplicate accepted")}
  m,e=parse5153(raw);must(e);m.set(6,tcBinary,[]byte("foreign producer"));if _,e=rebind5153(tcAppendFields(nil,m),p,newCommit,newGen);e==nil{panic("foreign accepted")}
  if _,e=rebind5153(raw[:len(raw)-1],p,newCommit,newGen);e==nil{panic("truncated accepted")}
  o,e:=os.Create(filepath.Join(out,p.File));must(e);prefix:=sha256.New();n,e:=io.CopyN(io.MultiWriter(o,prefix),io.NewSectionReader(f,0,at),at);must(e);if n!=at{panic("short prefix")}
  _,e=o.Write(fresh);must(e);tail:=binary.LittleEndian.AppendUint32(nil,uint32(len(fresh)));_,e=o.Write(append(tail,"PAR1"...));must(e);must(o.Close());must(f.Close())
  must(enc.Encode(map[string]any{"file":p.File,"old_commit":p.Commit,"new_synthetic_commit":newCommit,"old_gen":p.Gen,"new_synthetic_gen":newGen,"schema":p.Schema,"prefix_bytes":at,"prefix_sha":fmt.Sprintf("%x",prefix.Sum(nil)),"old_footer_bytes":len(raw),"new_footer_bytes":len(fresh),"exact_roundtrip":true,"controls":5}))
 }
}
