from pathlib import Path
import sys
owner,out=map(Path,sys.argv[1:])
s=owner.read_text()
a=s.index('func (s *Store) findHistoryVersion(')
b=s.index('func (s *Store) headReplicaVersion(',a)
old=s[a:b].replace(' findHistoryVersion(', ' ma3173StockFindHistoryVersion(',1)
marker='\tlist, err := s.histFind(bucket, key)'
assert old.count(marker)==1
old=old.replace(marker,'''    if ma3173BeforeRead!=nil{ma3173BeforeRead(s)}
'''+marker)
new='''var ma3173PinRead atomic.Bool
var ma3173BeforeRead func(*Store)

func (s *Store) findHistoryVersion(bucket, key, version string) (*historyVersionEntry, error) {
    if !ma3173PinRead.Load(){return s.ma3173StockFindHistoryVersion(bucket,key,version)}
    s.mu.Lock()
    if _,ok:=s.buckets[bucket];!ok{
        s.mu.Unlock()
        return nil,errNoSuchBucket
    }
    ns:=&s.ns
    if err:=ns.damaged;err!=nil{
        s.mu.Unlock()
        return nil,err
    }
    ck:=nsKey(bucket,key)
    list,ok:=ns.histMut.find(ck)
    if !ok&&ns.histFrozen!=nil{list,ok=ns.histFrozen.find(ck)}
    var base *nsTable
    if !ok&&ns.gen!=nil&&ns.hist!=nil{
        base=ns.hist
        base.g.acquire()
    }
    s.mu.Unlock()
    if base!=nil{
        if ma3173BeforeRead!=nil{ma3173BeforeRead(s)}
        payload,found,err:=base.get(ck)
        if found&&err==nil{list,err=base.g.decodeHistory(payload)}
        base.g.release()
        if err!=nil{return nil,s.nsFailed(err)}
    }
    for _,e:=range list{
        if e.versionID==version{return e,nil}
    }
    return nil,errNoSuchVersion
}

'''
out.write_text(s[:a]+old+new+s[b:])
