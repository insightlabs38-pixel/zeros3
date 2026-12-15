from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('type repPlainWin struct {')
j=s.index('type repAppendWriter struct',i)
p=s[i:j]
x='''	narrow bool // request-scoped explicit plaintext extents
}'''
assert p.count(x)==1
p=p.replace(x,x.replace('\n}','\n	trialAhead int64\n}'))
x='''		if !p.narrow {
			end = min(p.size, max(to, hi+repPlainAhead))
		}'''
assert p.count(x)==1
p=p.replace(x,'''		if !p.narrow {
			ahead:=int64(repPlainAhead)
			if p.trialAhead>0{ahead=p.trialAhead}
			end=min(p.size,max(to,hi+ahead))
		}''')
s=s[:i]+p+s[j:]
x='func (z *dfSeek) deflate('
assert s.count(x)==1
s=s.replace(x,'var ma3710Mode int\n\n'+x,1)
x='''	pw.narrow = buckets && b-a <= 64<<10'''
assert s.count(x)==1
s=s.replace(x,x+'''
	pw.trialAhead=0
	if b-a<=16<<10&&pw.body!=nil&&!pw.narrow {
		if ma3710Mode==1{pw.narrow=true}
		if ma3710Mode==2{pw.trialAhead=64<<10}
	}''')
b.write_text(s)
