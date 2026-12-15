from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
q='	snap, err := s.historyRows(opt.Bucket, opt.Prefix, opt.Key)'
assert s.count(q)==1
s=s.replace(q,'''    if ma3327Stream.Load()&&opt.Key==""{
        return s.ma3327PruneRows(res,opt,cutoff)
    }
'''+q)
s+='''
var ma3327Stream atomic.Bool
var ma3327Cut atomic.Pointer[func()]

func (s *Store) ma3327PruneRows(res HistoryPruneResult,opt historyPruneOptions,cutoff *time.Time)(HistoryPruneResult,error){
    lo:=nsKey(opt.Bucket,opt.Prefix)
    s.mu.Lock()
    v,release,err:=s.nsHistoryView(lo)
    s.mu.Unlock()
    if err!=nil{return res,err}
    released:=false
    defer func(){if !released{release()}}()
    if h:=ma3327Cut.Load();h!=nil{(*h)()}
    type group struct{key string; rows []*historyVersionEntry}
    var groups []group
    k,n,total:=0,0,0
    for v.next()&&bytes.HasPrefix(v.key,[]byte(lo)){
        rows,e:=v.value()
        if e!=nil{return res,s.nsFailed(e)}
        k++
        n+=len(rows)
        selected:=selectPruneVersions(rows,opt.KeepLast,cutoff)
        if len(selected)>0{
            groups=append(groups,group{string(v.key[len(opt.Bucket)+1:]),selected})
            total+=len(selected)
        }
    }
    if err=s.nsFailed(v.err);err!=nil{return res,err}
    released=true
    release()
    res.KeysMatched=k
    res.HistoricalExamined=n
    res.Versions=make([]historyPruneVersion,0,total)
    for _,g:=range groups{
        for _,e:=range g.rows{
            res.Versions=append(res.Versions,historyPruneVersion{
                Bucket:opt.Bucket,Key:g.key,VersionID:e.versionID,Size:e.size,
                ArchivedAt:e.archivedAt.UTC(),Reason:e.reason,seq:e.seq,manSHA:e.manifestSHA256,
            })
            res.SelectedLogicalBytes+=e.size
        }
    }
    res.HistoricalSelected=total
    res.HistoricalRetained=n-total
    return res,nil
}
'''
b.write_text(s)
