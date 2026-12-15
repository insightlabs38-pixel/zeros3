from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3622/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
p='''	return ma3622CollectOwnedHistory(snap, opt.KeepLast, cutoff, res), nil'''
assert s.count(p)==1
s=s.replace(p,'''	if ma3654PlannerMode!=0 {
		return ma3654SelectedKeys(snap,opt.KeepLast,cutoff,res),nil
	}
'''+p,1)
helper='''var ma3654PlannerMode int

func ma3654SelectedKeys(snap map[string][]*historyVersionEntry,keep *int,cutoff *time.Time,res HistoryPruneResult)HistoryPruneResult{
	type picked struct{ key string; rows []*historyVersionEntry }
	var groups []picked
	total:=0
	for key,rows:=range snap{
		res.KeysMatched++
		res.HistoricalExamined+=len(rows)
		selected:=selectPruneVersions(rows,keep,cutoff)
		if len(selected)>0 {groups=append(groups,picked{key,selected});total+=len(selected)}
	}
	res.Versions=make([]historyPruneVersion,0,total)
	emit:=func(g picked){
		for _,e:=range g.rows{
			res.Versions=append(res.Versions,historyPruneVersion{Bucket:res.Bucket,Key:g.key,VersionID:e.versionID,Size:e.size,ArchivedAt:e.archivedAt.UTC(),Reason:e.reason,seq:e.seq,manSHA:e.manifestSHA256})
			res.SelectedLogicalBytes+=e.size
		}
	}
	if ma3654PlannerMode==2&&len(groups)>=64{
		index:=make([]int,len(groups))
		for i:=range index{index[i]=i}
		slices.SortFunc(index,func(a,b int)int{return cmp.Compare(groups[a].key,groups[b].key)})
		for _,i:=range index{emit(groups[i])}
	}else{
		slices.SortFunc(groups,func(a,b picked)int{return cmp.Compare(a.key,b.key)})
		for _,g:=range groups{emit(g)}
	}
	res.HistoricalSelected=len(res.Versions)
	res.HistoricalRetained=res.HistoricalExamined-res.HistoricalSelected
	return res
}

'''
q='// buildPruneFrames groups'
assert s.count(q)==1
b.write_text(s.replace(q,helper+q,1))
