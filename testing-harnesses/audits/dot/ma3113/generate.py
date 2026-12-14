from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
marker='func selectPruneVersions(entries []*historyVersionEntry, keepLast *int, cutoff *time.Time) []*historyVersionEntry {'
assert s.count(marker)==1
s=s.replace(marker,Path('ma3113/projection.inc').read_text()+'\n'+marker+'\n\tif ma3113Arm.Load()&1!=0{return ma3113Borrow(entries,keepLast,cutoff)}')
start=s.index('func (s *Store) PlanHistoryPrune(')
end=s.index('\n// buildPruneFrames',start)
orig=s[start:end]
idx=orig.index('\tsnap, err := s.historyRows')
tail=orig.index('\tres.HistoricalSelected',idx)
new=orig[:idx].replace('PlanHistoryPrune(', 'ma3113OrderedPlan(',1)+'''    rows,err:=s.ma3113HistoryRows(opt.Bucket,opt.Prefix,opt.Key)
    if err!=nil{return res,err}
    total:=0
    for i:=range rows{
        res.KeysMatched++
        res.HistoricalExamined+=len(rows[i].versions)
        rows[i].versions=selectPruneVersions(rows[i].versions,opt.KeepLast,cutoff)
        total+=len(rows[i].versions)
    }
    res.Versions=make([]historyPruneVersion,0,total)
    for _,row:=range rows{
        for _,e:=range row.versions{
            res.Versions=append(res.Versions,historyPruneVersion{
                Bucket:opt.Bucket,Key:row.key,VersionID:e.versionID,Size:e.size,
                ArchivedAt:e.archivedAt.UTC(),Reason:e.reason,seq:e.seq,manSHA:e.manifestSHA256,
            })
            res.SelectedLogicalBytes+=e.size
        }
    }
''' + orig[tail:]
a='func (s *Store) PlanHistoryPrune(opt historyPruneOptions) (HistoryPruneResult, error) {'
assert orig.count(a)==1
s=s[:start]+orig.replace(a,a+'\n\tif ma3113Arm.Load()&2!=0{return s.ma3113OrderedPlan(opt)}',1)+'\n'+new+s[end:]
Path(sys.argv[2]).write_text(s)
