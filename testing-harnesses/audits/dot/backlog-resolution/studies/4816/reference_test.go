package main
import("bytes";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"os";"path/filepath";"sort";"testing")
func pg4816Replay(blob,base,target []byte)error{
 h,more,e:=xdParseHeader(blob);if e!=nil||more||h.total!=int64(len(blob))||h.sha!=sha256.Sum256(target)||h.size!=int64(len(target)){return fmt.Errorf("native header %v",e)}
 for _,r:=range h.bases{if r.SHA!=sha256.Sum256(base)||r.Size!=int64(len(base)){return fmt.Errorf("base identity")}}
 var out []byte;dict:=func(segs []xdDictSeg)([]byte,error){var p []byte;for _,s:=range segs{if s.base!=0||s.off<0||s.n<0||s.off+s.n>int64(len(base)){return nil,fmt.Errorf("dict extent")};p=append(p,base[s.off:s.off+s.n]...)};return p,nil}
 for i,f:=range h.frames{ops,e:=xdDecodeFrameWith(&h,i,blob[f.poff:f.poff+f.plen],dict);if e!=nil{return e};for _,o:=range ops{if int64(len(out))!=o.tpos{return fmt.Errorf("position")};if o.base<0{out=append(out,o.lit...);continue};if o.base!=0||o.off<0||o.off+o.n>int64(len(base)){return fmt.Errorf("base extent")};b:=base[o.off:o.off+o.n];if o.res!=nil{for j,v:=range b{out=append(out,v+o.res[j])}}else{out=append(out,b...)}}}
 if !bytes.Equal(out,target){return fmt.Errorf("replay")};return nil
}
func TestPostgresActualXDEnvelope4816(t *testing.T){
 for _,src:=range []struct{Root,Manifest,Label string}{{os.Getenv("ZS4792_ROOT"),"/tmp/zs-resume/studies/4792/out/source.json","design"},{os.Getenv("ZS4813_ROOT"),"/tmp/zs-resume/studies/4813/out/source.json","holdout"}}{
 var m []struct{Stage string;Files []struct{File,SourceSHA string}};p,e:=os.ReadFile(src.Manifest);if e!=nil{t.Fatal(e)};if e=json.Unmarshal(p,&m);e!=nil{t.Fatal(e)};prev:=map[string][]byte{};changed,sample:=0,0;var sums [4]int;var wins [3]int
 for _,a:=range m{now:=map[string][]byte{};sort.Slice(a.Files,func(i,j int)bool{return a.Files[i].File<a.Files[j].File});for _,f:=range a.Files{if filepath.Ext(f.File)!=".bin"{continue};p,e:=os.ReadFile(filepath.Join(src.Root,a.Stage,f.File));if e!=nil{t.Fatal(e)};h:=sha256.Sum256(p);if hex.EncodeToString(h[:])!=f.SourceSHA{t.Fatal("source")};now[f.File]=p;old:=prev[f.File];for i:=0;i+8192<=min(len(old),len(p));i+=8192{base,target:=old[i:i+8192],p[i:i+8192];if bytes.Equal(base,target){continue};changed++;if changed%3!=0{continue};sample++;b:=xdSrc{sha:sha256.Sum256(base),data:base};s:=sha256.Sum256(target);plain:=min(len(target),len(xdDeflate(target,6)))+37;sums[0]+=plain
  raw:=[][]byte{base};idx,e:=dwDcoreBuildIndex(raw,dwDcoreDefaultParams());if e!=nil{t.Fatal(e)};ops:=xdFromDw(idx.Match(target))
  a,_,e:=xdEncodeOpsSum([]xdSrc{b},ops,target,s,8192);if e!=nil{t.Fatal(e)};if e=pg4816Replay(a,base,target);e!=nil{t.Fatal("v1",e)}
  ext,_,e:=xdEncodeOpsPol([]xdSrc{b},ops,target,s,xdEncOpts{span:8192,coding:true,dict:true,resid:true,demote:true});if e!=nil{t.Fatal(e)};if e=pg4816Replay(ext,base,target);e!=nil{t.Fatal("extended",e)}
  // Independent same-position nomination: long exact runs bound unchanged
  // anchors, with all unmatched bytes represented literally.
  var same []xdOp;at:=0;for j:=0;j<len(target);{if target[j]!=base[j]{j++;continue};k:=j;for k<len(target)&&base[k]==target[k]{k++};if k-j>=16{if j>at{same=append(same,xdOp{tpos:int64(at),n:int64(j-at),base:-1,lit:target[at:j]})};same=append(same,xdOp{tpos:int64(j),n:int64(k-j),base:0,off:int64(j)});at=k};j=k};if at<len(target){same=append(same,xdOp{tpos:int64(at),base:-1,n:int64(len(target)-at),lit:target[at:]})}
  se,_,e:=xdEncodeOpsPol([]xdSrc{b},same,target,s,xdEncOpts{span:8192,coding:true,dict:true,resid:true,demote:true});if e!=nil{t.Fatal(e)};if e=pg4816Replay(se,base,target);e!=nil{t.Fatal("same-position",e)}
  for j,z:=range [][]byte{a,ext,se}{n:=len(z);sums[j+1]+=n;if n<plain{wins[j]++}}
 }};prev=now};if sample<100{t.Fatal("insufficient original page pairs",sample)};t.Logf("%s changed original pairs=%d sampled=%d independent/XD1/extended/same-position bytes=%v wins=%v",src.Label,changed,sample,sums,wins)
 }
}
