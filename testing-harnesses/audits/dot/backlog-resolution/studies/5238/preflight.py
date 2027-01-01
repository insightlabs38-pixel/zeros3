from pathlib import Path
import sys
p=Path(sys.argv[1]);p.mkdir(exist_ok=True)
s=Path('studies/5238/native.inc').read_text().split('// OCDBTPlan reads a selected external')[0]
imports='package main\nimport("bytes";"cmp";"crypto/sha256";"encoding/binary";"errors";"fmt";"hash/crc32";"io";"math";"os/exec";"path";"slices";"strconv";"strings";"unicode/utf8")\n'
shim='''
var castagnoliTable=crc32.MakeTable(crc32.Castagnoli)
type ocShimFH struct{hasFCS bool;fcs uint64}
func repZSDefaultLimits()int{return 0}
func repZSfhdLen(d byte)int{n:=1+[4]int{0,1,2,4}[d&3]+[4]int{0,2,4,8}[d>>6];if d&32==0{n++}else if d>>6==0{n++};return n}
func repZSparseFrameHeader(b []byte,_ int)(ocShimFH,error){d:=b[0];at:=1+[4]int{0,1,2,4}[d&3];if d&32==0{at++};n:=[4]int{0,2,4,8}[d>>6];if n==0&&d&32!=0{n=1};if n==0{return ocShimFH{},nil};if at+n>len(b){return ocShimFH{},io.ErrUnexpectedEOF};var v uint64;for i:=0;i<n;i++{v|=uint64(b[at+i])<<uint(8*i)};if n==2{v+=256};return ocShimFH{true,v},nil}
func pqUnzstdCheck(b []byte,want int,_ []byte,_ bool)([]byte,error){c:=exec.Command("zstd","-dc","--no-progress");c.Stdin=bytes.NewReader(b);r,e:=c.StdoutPipe();if e!=nil{return nil,e};if e=c.Start();e!=nil{return nil,e};p,e:=io.ReadAll(io.LimitReader(r,int64(want)+1));if len(p)>want{c.Process.Kill();c.Wait();return nil,fmt.Errorf("decode cap")};return p,errors.Join(e,c.Wait())}
'''
owner=Path('owner251/zeros3.go').read_text();frame=owner[owner.index('func imgZstdFrame('):owner.index('// ---- states',owner.index('func imgZstdFrame('))]
(p/'main.go').write_text(imports+s+shim+frame)
r=Path('studies/5238/regression_test.go').read_text().split('func TestOCDBTActual5238')[0]
r=r.replace('"fmt"','').replace('"os/exec"','').replace('"slices"','').replace('"path/filepath"','"path/filepath"\n"io/fs"')
r+='''func TestPortableActual(t *testing.T){all:=expectedOC5238Rows(t);roots:=map[string]string{"uncompressed":os.Getenv("ZS_UNCOMP5238"),"compressed":os.Getenv("ZS_COMP5238")};for _,x:=range all{root:=filepath.Join(roots[x.Label],x.Mode);files:=map[string][]byte{};e:=filepath.WalkDir(root,func(p string,d fs.DirEntry,e error)error{if e!=nil{return e};if d.IsDir(){return nil};rel,e:=filepath.Rel(root,p);if e!=nil{return e};b,e:=os.ReadFile(p);if e!=nil{return e};files[filepath.ToSlash(rel)]=b;return nil});if e!=nil{t.Fatal(e)}
 a:=ocPlanAccess{open:func(p string)(io.ReaderAt,int64,error){b,ok:=files[p];if !ok{return nil,0,os.ErrNotExist};return bytes.NewReader(b),int64(len(b)),nil},list:func()([]string,error){v:=[]string{};for p:=range files{v=append(v,p)};return v,nil}}
 p,e:=ocPlanRun(a,OCDBTPlanOptions{Generation:x.Generation,HashValues:true});if e!=nil{t.Fatal(x.Label,x.Mode,x.Generation,e)};compareOC5238(t,p,x);t.Logf("portable %s %s gen=%d rows=%d exact=true",x.Label,x.Mode,x.Generation,len(p.Rows))}}
'''
(p/'main_test.go').write_text(r)
