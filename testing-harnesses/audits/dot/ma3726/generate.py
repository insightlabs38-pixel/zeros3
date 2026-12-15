from pathlib import Path
import sys,subprocess
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3686/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
lo=s.index('func (s *Store) planPruneHistoryView')
hi=s.index('// buildPruneFrames',lo)
p=s[lo:hi]
x='''	reserved:=false
	for v.next()&&bytes.HasPrefix(v.key,[]byte(lo)){
		if cutoff==nil && !reserved && res.KeepLast!=nil {'''
assert p.count(x)==1
p=p.replace(x,'''	reserved:=false
	segmented := cutoff==nil && res.KeepLast!=nil && v.base.t!=nil && gen!=nil &&
		gen.cache!=nil && gen.cache.limit==0
	var chunks [][]historyPruneVersion
	emitted:=0
	for v.next()&&bytes.HasPrefix(v.key,[]byte(lo)){
		if segmented {
			if n,ok:=pruneHistoryRowCount(v);ok{
				need:=max(0,n-*res.KeepLast)
				if need<=1<<22 && emitted+len(res.Versions)+need>=512 &&
					need>cap(res.Versions)-len(res.Versions){
					if len(res.Versions)>0{
						emitted+=len(res.Versions)
						chunks=append(chunks,res.Versions)
					}
					res.Versions=make([]historyPruneVersion,0,max(need,1024))
				}
			}
		}
		if !segmented && cutoff==nil && !reserved && res.KeepLast!=nil {''')
x='''	if err=s.nsFailed(v.err);err!=nil{return base,err}
	res.HistoricalSelected=len(res.Versions)'''
assert p.count(x)==1
p=p.replace(x,'''	if err=s.nsFailed(v.err);err!=nil{return base,err}
	if len(chunks)!=0{
		out:=make([]historyPruneVersion,emitted+len(res.Versions))
		at:=0
		for _,chunk:=range chunks{at+=copy(out[at:],chunk)}
		copy(out[at:],res.Versions)
		res.Versions=out
	}
	res.HistoricalSelected=len(res.Versions)''')
b.write_text(s[:lo]+p+s[hi:])
