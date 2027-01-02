from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
needle='func (g *bagGroup) read() error {'
assert s.count(needle)==1;s=s.replace(needle,needle+'''
 start5550:=time.Now()
 defer func(){qpObs5550Mu.Lock();qpObs5550Read=append(qpObs5550Read,time.Since(start5550).Nanoseconds());qpObs5550Mu.Unlock()}()
''')
a=s.index('func (d *bagDrain) again(');b=s.index('\n// bagGroup is',a);f=s[a:b]
needle='''	u := bagGroupsOf(t.m, t.st, t.aggs, t.size, t.level+1)'''
assert f.count(needle)==1
f=f.replace(needle,''' start5550:=time.Now();before5550:=t.m.written;rows5550,bytes5550,pages5550:=p.out.rows,p.out.bytes,len(p.out.pages)
 defer func(){qpObs5550Mu.Lock();qpObs5550=append(qpObs5550,qpSpillObs5550{t.level,d.i,rows5550,bytes5550,pages5550,t.m.written-before5550,time.Since(start5550).Nanoseconds()});qpObs5550Mu.Unlock()}()
'''+needle)
s=s[:a]+f+s[b:]+'''
type qpSpillObs5550 struct{Level,Part int;Rows,Bytes int64;Pages int;Written,NS int64}
var qpObs5550Mu sync.Mutex
var qpObs5550 []qpSpillObs5550
var qpObs5550Read []int64
'''
p.write_text(s)
