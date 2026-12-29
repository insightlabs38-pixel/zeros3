package main
import("bytes";"crypto/sha256";"encoding/binary";"encoding/json";"fmt";"os";"path/filepath";"testing")
func backlogLZMA2Default3522(b []byte,want,dict int)([]byte,error){
 out:=make([]byte,want);pos,base:=0,0;var m lzrcModel;needDict,needProps,needState:=true,true,true
 for len(b)>0{ctl:=b[0];b=b[1:];if ctl==0{if len(b)!=0||pos!=want{return nil,fmt.Errorf("LZMA2 logical extent")};return out,nil}
  if ctl==1||ctl==2{if len(b)<2{return nil,fmt.Errorf("short raw chunk")};if ctl==1{base=pos;needDict=false;needProps=true}else if needDict{return nil,fmt.Errorf("missing dictionary reset")};n:=int(binary.BigEndian.Uint16(b))+1;b=b[2:];if n>len(b)||n>want-pos{return nil,fmt.Errorf("raw chunk extent")};copy(out[pos:pos+n],b[:n]);pos+=n;b=b[n:];needState=true;continue}
  if ctl<128||len(b)<4{return nil,fmt.Errorf("compressed control")};if ctl>=224{base=pos;needDict=false;needProps=true;needState=true};if needDict{return nil,fmt.Errorf("missing dictionary reset")}
  n:=(int(ctl&31)<<16|int(binary.BigEndian.Uint16(b)))+1;cl:=int(binary.BigEndian.Uint16(b[2:]))+1;b=b[4:]
  if ctl>=192{if len(b)==0||b[0]!=0x5d{return nil,fmt.Errorf("unsupported LZMA2 properties")};b=b[1:];needProps=false;needState=true}
  if ctl>=160{m.reset();needState=false};if needProps||needState||cl<5||cl>len(b)||n>want-pos||b[0]!=0{return nil,fmt.Errorf("compressed state or extent")}
  if e:=backlogLZRCWindow3522(out[base:pos+n],pos-base,b[1:cl],&m,dict);e!=nil{return nil,e};pos+=n;b=b[cl:]
 };return nil,fmt.Errorf("missing end control")
}
func TestBacklogNativeLZMA2Stage3522(t *testing.T){
 type row struct{XZSHA string `json:"xz_sha"`;XZSize int `json:"xz_size"`;RawSize int `json:"raw_size"`;FilteredSHA string `json:"filtered_sha"`;Dictionary int}
 var ref struct{Profiles []struct{Profile string;Rows []row}};b,e:=os.ReadFile("/tmp/zs-resume/studies/3519/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,&ref);e!=nil{t.Fatal(e)}
 base:="/workspace/scratch/59970b1bf780/zs-squashfs3511";magic:=[]byte{0xfd,0x37,0x7a,0x58,0x5a,0}
 for _,p:=range ref.Profiles{raw,e:=os.ReadFile(filepath.Join(base,p.Profile+"-a.sqfs"));if e!=nil{t.Fatal(e)};for _,x:=range p.Rows{var b []byte;for at:=0;at<len(raw);{j:=bytes.Index(raw[at:],magic);if j<0{break};j+=at;if x.XZSize<=len(raw)-j&&fmt.Sprintf("%x",sha256.Sum256(raw[j:j+x.XZSize]))==x.XZSHA{b=raw[j:j+x.XZSize];break};at=j+1};if b==nil{t.Fatal("actual stream missing",x.XZSHA)}
   // Find the LZMA2 payload using its own self-delimiting controls.
   start:=12+(int(b[12])+1)*4;i:=start;for{ctl:=b[i];i++;if ctl==0{break};if ctl==1||ctl==2{n:=int(binary.BigEndian.Uint16(b[i:]))+1;i+=2+n}else{cl:=int(binary.BigEndian.Uint16(b[i+2:]))+1;i+=4;if ctl>=192{i++};i+=cl}}
   out,e:=backlogLZMA2Default3522(b[start:i],x.RawSize,x.Dictionary);if e!=nil||len(out)!=x.RawSize||fmt.Sprintf("%x",sha256.Sum256(out))!=x.FilteredSHA{t.Fatal("actual default-props LZMA2 stage",p.Profile,x.XZSHA,e)}
  };t.Logf("actual %s: %d exact independently decoded raw LZMA2 stages, dictionary and continuation checked",p.Profile,len(p.Rows))
 }
}
