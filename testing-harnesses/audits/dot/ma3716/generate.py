from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3686/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
i=s.index('func (s *Store) planPruneHistoryView')
j=s.index('// buildPruneFrames',i)
p=s[i:j]
x='''	reserved:=false
	for v.next()&&bytes.HasPrefix(v.key,[]byte(lo)){
		if cutoff==nil && !reserved && res.KeepLast!=nil {'''
assert p.count(x)==1
p=p.replace(x,'''	reserved:=false
	var chunks [][]historyPruneVersion
	emitted:=0
	for v.next()&&bytes.HasPrefix(v.key,[]byte(lo)){
		if ma3716Mode>=2&&cutoff==nil&&res.KeepLast!=nil {
			if n,ok:=pruneHistoryRowCount(v);ok{
				need:=max(0,n-*res.KeepLast)
				if emitted+len(res.Versions)+need>=512&&need>cap(res.Versions)-len(res.Versions){
					if len(res.Versions)>0{
						emitted+=len(res.Versions)
						chunks=append(chunks,res.Versions)
					}
					minimum:=1024
					if ma3716Mode==3{minimum=4096}
					res.Versions=make([]historyPruneVersion,0,max(need,minimum))
				}
			}
		}
		if ma3716Mode==1&&cutoff==nil && !reserved && res.KeepLast!=nil {''')
x='''	if err=s.nsFailed(v.err);err!=nil{return base,err}
	res.HistoricalSelected=len(res.Versions)'''
assert p.count(x)==1
p=p.replace(x,'''	if err=s.nsFailed(v.err);err!=nil{return base,err}
	if len(chunks)!=0{
		out:=make([]historyPruneVersion,emitted+len(res.Versions))
		at:=0
		for _,c:=range chunks{at+=copy(out[at:],c)}
		copy(out[at:],res.Versions)
		res.Versions=out
	}
	res.HistoricalSelected=len(res.Versions)''')
b.write_text(s[:i]+'var ma3716Mode int\n\n'+p+s[j:])
