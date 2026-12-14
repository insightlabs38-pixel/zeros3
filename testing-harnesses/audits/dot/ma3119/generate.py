from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='type ma3113HistoryRow struct {key string; versions []*historyVersionEntry}'
assert s.count(a)==1
s=s.replace(a, a[:-1]+'; examined int}')
a='func(s *Store)ma3113HistoryRows(bucket,prefix,only string)([]ma3113HistoryRow,error){'
assert s.count(a)==1
s=s.replace(a,'func(s *Store)ma3113HistoryRows(bucket,prefix,only string,keep *int)([]ma3113HistoryRow,error){')
a='''    for v.next()&&bytes.HasPrefix(v.key,[]byte(lo)){
        l,err:=v.value()'''
b='''    var scratch [36]byte
    cursor:=scratch[:0]
    protect:=ma3113Arm.Load()&4!=0 && keep!=nil
    for v.next()&&bytes.HasPrefix(v.key,[]byte(lo)){
        if protect && v.from<0{
            n,w:=binary.Uvarint(v.payload)
            if w>0&&n>0&&n<=uint64(len(v.payload))&&n<=uint64(*keep){
                var err error
                cursor,err=historyRoots(v.payload,cursor,v.base.t.g.strs,func([]byte,[32]byte){})
                if err!=nil{return nil,s.nsFailed(err)}
                out=append(out,ma3113HistoryRow{key:string(v.key[len(bucket)+1:]),examined:int(n)})
                continue
            }
        }
        l,err:=v.value()'''
assert s.count(a)==1
s=s.replace(a,b)
a='rows,err:=s.ma3113HistoryRows(opt.Bucket,opt.Prefix,opt.Key)'
assert s.count(a)==1
s=s.replace(a,'rows,err:=s.ma3113HistoryRows(opt.Bucket,opt.Prefix,opt.Key,opt.KeepLast)')
a='res.HistoricalExamined+=len(rows[i].versions)'
assert s.count(a)==1
s=s.replace(a,'res.HistoricalExamined+=len(rows[i].versions)+rows[i].examined')
Path(sys.argv[2]).write_text(s)
