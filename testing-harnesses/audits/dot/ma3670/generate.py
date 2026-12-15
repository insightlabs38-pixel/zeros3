from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3650/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
i=s.index('func (s *Store) planPruneHistoryView(')
j=s.index('// buildPruneFrames groups',i)
p=s[i:j]
x='''	defer release()
	for v.next()&&bytes.HasPrefix(v.key,[]byte(lo)){
		key:=string(v.key[len(res.Bucket)+1:])'''
assert p.count(x)==1
p=p.replace(x,'''	defer release()
	reserved:=false
	for v.next()&&bytes.HasPrefix(v.key,[]byte(lo)){
		if cutoff==nil && !reserved && res.KeepLast!=nil {
			if count,ok:=ma3670Count(v);ok&&len(res.Versions)+max(0,count-*res.KeepLast)>=512 {
				reserved=true
				room:=ma3670Reserve(v,lo,*res.KeepLast)
				if room>cap(res.Versions)-len(res.Versions) && room<=1<<22 {
					out:=make([]historyPruneVersion,len(res.Versions),len(res.Versions)+room)
					copy(out,res.Versions)
					res.Versions=out
				}
			}
		}
		key:=string(v.key[len(res.Bucket)+1:])''',1)
helpers='''// Counting is only a sizing hint. The main cursor still validates
// every row and reports the first authoritative decode failure.
func ma3670Count(v *nsView[[]*historyVersionEntry])(int,bool){
	if v.from>=0{return len(v.val),true}
	n,k:=binary.Uvarint(v.payload)
	return int(n),k>0&&n>0&&n<=uint64(len(v.payload))
}

func ma3670Reserve(v *nsView[[]*historyVersionEntry],lo string,keep int)int{
	var local [2][][]nsKV[[]*historyVersionEntry]
	layers:=local[:0]
	for _,l:=range v.layers { layers=append(layers,l.blocks) }
	from:=string(v.key)
	tail:=newNSView(v.base.t,from,v.dead,v.dec,layers...)
	total:=0
	for tail.next() && bytes.HasPrefix(tail.key,[]byte(lo)){
		count,ok:=ma3670Count(tail)
		if !ok {return 0}
		extra:=max(0,count-keep)
		if extra>1<<22-total{return 0}
		total+=extra
	}
	if tail.err!=nil{return 0}
	return total
}
'''
b.write_text(s[:i]+p+helpers+'\n'+s[j:])
