from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3624/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
i=s.index('func ma3624ProjectHistory(');j=s.index('func ma3624StockHistory(',i)
v=s[i:j]
p='func ma3624ProjectHistory(g *nsGen,payload []byte,bucket,key string,keep *int,cutoff *time.Time)([]historyPruneVersion,int,error){'
assert v.count(p)==1
v=v.replace(p,'func ma3630ProjectInto(out []historyPruneVersion,g *nsGen,payload []byte,bucket,key string,keep *int,cutoff *time.Time)([]historyPruneVersion,int,error){',1)
old='''	var out []historyPruneVersion
	if cutoff==nil&&limit>0{out=make([]historyPruneVersion,0,limit)}'''
assert v.count(old)==1
v=v.replace(old,'\tinitial:=len(out)',1)
old='if unordered{return ma3624StockHistory(g,payload,bucket,key,keep,cutoff)}'
assert v.count(old)==1
v=v.replace(old,'''if unordered{
		got,count,err:=ma3624StockHistory(g,payload,bucket,key,keep,cutoff)
		if err!=nil{return nil,0,err}
		return append(out[:initial],got...),count,nil
	}''',1)
s=s[:j]+v+s[j:]
i=s.index('func (s *Store) PlanHistoryPrune(')
j=s.index('// buildPruneFrames',i)
v=s[i:j]
old='\tsnap, err := s.historyRows(opt.Bucket, opt.Prefix, opt.Key)'
assert v.count(old)==1
v=v.replace(old,'''	if ma3630Project.Load() && opt.Key=="" {return s.ma3630PinnedPlan(res,cutoff)}
'''+old,1)
s=s[:i]+v+s[j:]
helper='''var ma3630Project atomic.Bool

func (s *Store) ma3630PinnedPlan(res HistoryPruneResult,cutoff *time.Time)(HistoryPruneResult,error){
	base:=res
	lo:=nsKey(res.Bucket,res.Prefix)
	s.mu.Lock()
	v,release,err:=s.nsHistoryView(lo)
	var gen *nsGen
	if s.ns.hist!=nil{gen=s.ns.hist.g}
	s.mu.Unlock()
	if err!=nil{return base,err}
	defer release()
	for v.next()&&bytes.HasPrefix(v.key,[]byte(lo)){
		key:=string(v.key[len(res.Bucket)+1:])
		var examined int
		if v.from<0&&gen!=nil{
			res.Versions,examined,err=ma3630ProjectInto(res.Versions,gen,v.payload,res.Bucket,key,res.KeepLast,cutoff)
			if err!=nil{return base,s.nsFailed(err)}
		}else{
			rows,e:=v.value()
			if e!=nil{return base,s.nsFailed(e)}
			examined=len(rows)
			for _,row:=range selectPruneVersions(rows,res.KeepLast,cutoff){
				res.Versions=append(res.Versions,historyPruneVersion{Bucket:res.Bucket,Key:key,VersionID:row.versionID,Size:row.size,ArchivedAt:row.archivedAt.UTC(),Reason:row.reason,seq:row.seq,manSHA:row.manifestSHA256})
			}
		}
		res.KeysMatched++
		res.HistoricalExamined+=examined
	}
	if err=s.nsFailed(v.err);err!=nil{return base,err}
	res.HistoricalSelected=len(res.Versions)
	res.HistoricalRetained=res.HistoricalExamined-res.HistoricalSelected
	for _,row:=range res.Versions{res.SelectedLogicalBytes+=row.Size}
	return res,nil
}

'''
b.write_text(s.replace('// buildPruneFrames groups',helper+'// buildPruneFrames groups',1))
