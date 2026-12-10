from pathlib import Path
import re
from subprocess import run
p=Path(__file__).resolve().parent
root=p.parent
f=p/'src'/'zeros3.go'
f.write_bytes((root/'df6566/pristine/zeros3.go').read_bytes())
h=re.split(r'(?m)(?=^@@ )',(root/'ma866/df63-sst-range-parse-once.patch').read_text())
assert len(h)==5 and 'rgProducerSource' in h[1]
run(['patch','--batch','--fuzz=0','-p1','-d',str(p/'src')],input=h[0]+''.join(h[2:]),text=True,check=True)
s=f.read_text()
a=s.index('func repSSdecodeParsedRange(')
b=s.index('\n\treturn st, nil',a)
# The preparation and first prefix walk are both before the first successful return.
q=s[a:b]
o='func repSSdecodeParsedRange(w io.Writer, rec *repSSRecipe, get repSSGetter, off, n int64, lim repSSLimits) (repSSRangeStats, error) {'
assert q.count(o)==1
q=q.replace(o,o+'''
 return lr415SavedRange(w,rec,get,off,n,lim,nil,nil)
}
func lr415SavedRange(w io.Writer,rec *repSSRecipe,get repSSGetter,off,n int64,lim repSSLimits,starts,entries []int64)(repSSRangeStats,error){
''',1)
o='''	starts := make([]int64, len(rec.Blocks)+1)
	for i := range rec.Blocks {
		starts[i+1] = starts[i] + int64(rec.Blocks[i].CSize) + repSStrailerLen
	}'''
assert q.count(o)==1
q=q.replace(o,'''if len(starts)!=len(rec.Blocks)+1{
 '''+o.replace('starts :=','starts =')+'''
 }
''',1)
o='''		var r0 int64
		for i := 0; i < first; i++ {
			r0 += int64(rec.Blocks[i].Entries)
		}'''
assert q.count(o)==1
q=q.replace(o,'''        var r0 int64
        if len(entries)==len(rec.Blocks)+1{r0=entries[first]}else{
         for i:=0;i<first;i++{r0+=int64(rec.Blocks[i].Entries)}
        }''',1)
f.write_text(s[:a]+q+s[b:])
