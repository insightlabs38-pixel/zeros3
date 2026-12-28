from pathlib import Path
import sys,subprocess
s=Path(sys.argv[1]).read_text()
a='''// apply takes one whole line, without its newline, at offset off.
func (s *consumeState) apply(off int64, line []byte) error {'''
helper='''// consumeValueIn is consumeValue for an already fully validated JSON line.
func consumeValueIn(b []byte,path []string)(string,bool){v:=streamJSONIn(b,path);if v==nil{return "",false};return string(v),true}
// consumeMembersIn collects the last matching top-level value for each requested path
// from an already validated JSON line. Non-plain names use the existing exact parser.
func consumeMembersIn(b []byte,paths [4][]string)(out [4][]byte,fast bool){
 for _,p:=range paths{if len(p)>0&&!streamPlain([]byte(p[0])){return out,false}}
 i:=streamSpace(b,0);if i>=len(b)||b[i]!='{'{return out,true};i=streamSpace(b,i+1)
 for i<len(b)&&b[i]=='"'{end:=streamValueEnd(b,i);key:=b[i+1:end-1];if !streamPlain(key){return out,false};i=streamSpace(b,end);i=streamSpace(b,i+1);end=streamValueEnd(b,i)
  for j,p:=range paths{if len(p)>0&&string(key)==p[0]{out[j]=b[i:end]}}
  i=streamSpace(b,end);if i<len(b)&&b[i]==','{i=streamSpace(b,i+1)}
 };return out,true
}
'''
assert s.count(a)==1;s=s.replace(a,helper+'\n'+a)
a='\tkey, ok := consumeValue(line, s.path[0])'
b='''\tpaths:=[4][]string{s.path[0],s.path[1],s.path[2],s.del}
\tselected,fast:=consumeMembersIn(line,paths)
\tfield:=func(i int)(string,bool){if !fast{return consumeValueIn(line,paths[i])};if selected[i]==nil{return "",false};v:=streamJSONIn(selected[i],paths[i][1:]);if v==nil{return "",false};return string(v),true}
\tkey, ok := field(0)'''
assert s.count(a)==1;s=s.replace(a,b)
for x,i in [('s.path[1]',1),('s.path[2]',2),('s.del',3)]:
 a=f'consumeValue(line, {x})';assert s.count(a)==1;s=s.replace(a,f'field({i})')
p=Path('/workspace/scratch/59970b1bf780/zs-2783-candidate.go');p.write_text(s);subprocess.run(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt','-w',str(p)],check=True);r=subprocess.run(['diff','-u','--label','a/zeros3.go','--label','b/zeros3.go',sys.argv[1],str(p)],capture_output=True);assert r.returncode==1;Path('studies/2783/native.patch').write_bytes(r.stdout)
