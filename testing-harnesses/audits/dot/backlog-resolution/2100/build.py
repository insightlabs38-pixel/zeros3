from pathlib import Path
import subprocess
d=Path(__file__).parent;a=Path('/tmp/zs-base219/zeros3.go').read_text()
m=a[a.index('type arrayMatcher struct'):a.index('// ---- metadata',a.index('type arrayMatcher struct'))]
constants='''const (arrayZstdWindow=1<<22;arrayZstdMaxMatch=131074;arrayZstdHashBits=16;arrayZstdDepth=8)
type counts struct{Calls,Words,Bytes,Visits,Early,Boundary int64}
'''
m=m.replace('const (\n\tarrayZstdHashBits = 16\n\tarrayZstdDepth    = 8\n)\n','')
m=m.replace('mask int\n}', 'mask int\n stats counts\n}',1)
m=m.replace('length := func(c int) int {\n\t\tk := 0','length := func(c int) int {\n m.stats.Calls++\n\t\tk := 0')
m=m.replace('for k+8 <= limit {','for k+8 <= limit {\n m.stats.Words++',1)
m=m.replace('for k < limit && p[c+k] == p[i+k] {\n\t\t\tk++\n\t\t}', 'for k<limit{m.stats.Bytes++;if p[c+k]!=p[i+k]{break};k++}',1)
m=m.replace('for d := 0; d < arrayZstdDepth && c >= 0 && i-c <= m.mask && c < i; d++ {','for d := 0; d < arrayZstdDepth && c >= 0 && i-c <= m.mask && c < i; d++ {\n m.stats.Visits++',1)
stock=m.replace('newArrayMatcher','newOld').replace('arrayMatcher','oldMatcher')
opt=m.replace('''		if binary.LittleEndian.Uint32(p[c:]) == want {
			if k := length(c);''','''		if n>0 && limit<=n+2 {m.stats.Early++;break}
		if binary.LittleEndian.Uint32(p[c:]) == want {
			if n>0 && p[c+n+2]!=p[i+n+2]{m.stats.Boundary++}else{
			if k := length(c);''',1).replace('''				src, n = c, k
			}
		}
		next''','''				src, n = c, k
			}
			}
		}
		next''',1).replace('newArrayMatcher','newOpt').replace('arrayMatcher','optMatcher')
main='''func main(){
 var m struct{Files []struct{File string;Size int}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/2093/numeric-manifest.json");if e!=nil{panic(e)};if e=json.Unmarshal(b,&m);e!=nil{panic(e)}
 for _,f:=range m.Files{p,e:=os.ReadFile(filepath.Join("/tmp/zs-resume/studies/2093/numeric",f.File));if e!=nil{panic(e)}
 if len(p)<4{continue};a,b:=newOld(p),newOpt(p)
 for i:=0;i+4<=len(p);i++{if i%13==0{rep:=1;if i>16{rep=1+i%16};lit:=max(0,i-11);end:=min(len(p),i+300+(i%211));s,n:=a.find(i,end,lit,rep);ss,nn:=b.find(i,end,lit,rep);if s!=ss||n!=nn{panic("exact matcher difference")}};a.insert(i);b.insert(i)}
 fmt.Printf("%s %d old=%+v opt=%+v\\n",f.File,len(p),a.stats,b.stats)
 }
}
'''
(d/'count.go').write_text('package main\nimport("encoding/binary";"math/bits";"encoding/json";"fmt";"os";"path/filepath")\n'+constants+stock+opt+main)
subprocess.run(['gofmt','-w',str(d/'count.go')],check=True)
