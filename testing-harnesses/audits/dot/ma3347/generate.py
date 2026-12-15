"""MA3347 standalone lab copies the incumbent plan for same-process parity."""
from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func (s *Store) PlanHistoryPrune(')
j=s.index('\n// buildPruneFrames',i)
v=s[i:j].replace('PlanHistoryPrune(','ma3347PlanHistoryPrune(',1)
start=v.index('	snap, err := s.historyRows(')
end=v.index('	res.HistoricalSelected =',start)
v=v[:start]+'''    type selection struct {
        key string
        entries []*historyVersionEntry
    }
    var kept []selection
    keys, examined, total:=0,0,0
    err := s.ma3347HistoryRows(opt.Bucket,opt.Prefix,opt.Key,func(key []byte,rows []*historyVersionEntry){
        keys++
        examined+=len(rows)
        if opt.KeepLast!=nil&&*opt.KeepLast>=len(rows){return}
        selected:=selectPruneVersions(rows,opt.KeepLast,cutoff)
        if len(selected)!=0{
            kept=append(kept,selection{string(key),selected})
            total+=len(selected)
        }
    })
    if err!=nil{return res,err}
    res.KeysMatched,res.HistoricalExamined=keys,examined
    res.Versions=make([]historyPruneVersion,0,total)
    for _,group:=range kept{
        for _,e:=range group.entries{
            res.Versions=append(res.Versions,historyPruneVersion{
                Bucket:opt.Bucket,Key:group.key,VersionID:e.versionID,Size:e.size,
                ArchivedAt:e.archivedAt.UTC(),Reason:e.reason,seq:e.seq,manSHA:e.manifestSHA256,
            })
            res.SelectedLogicalBytes+=e.size
        }
    }
'''+v[end:]
s+='\n'+v+'''
// ma3347HistoryRows uses the same authorized immutable namespace view and
// late-read errors. A callback must not retain or modify the current key.
func (s *Store) ma3347HistoryRows(bucket,prefix,only string,add func([]byte,[]*historyVersionEntry))error{
    if only!=""{
        if !strings.HasPrefix(only,prefix){return nil}
        s.mu.Lock()
        l,err:=s.histFind(bucket,only)
        s.mu.Unlock()
        if err==nil&&len(l)>0{add([]byte(only),l)}
        return err
    }
    lo:=nsKey(bucket,prefix)
    s.mu.Lock()
    v,release,err:=s.nsHistoryView(lo)
    s.mu.Unlock()
    if err!=nil{return err}
    defer release()
    cutoff:=[]byte(lo)
    for v.next()&&bytes.HasPrefix(v.key,cutoff){
        l,err:=v.value()
        if err!=nil{return s.nsFailed(err)}
        add(v.key[len(bucket)+1:],l)
    }
    return s.nsFailed(v.err)
}
'''
b.write_text(s)
