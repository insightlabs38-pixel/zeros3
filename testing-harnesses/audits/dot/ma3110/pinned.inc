var ma3110Pinned atomic.Bool
var ma3110BeforeBaseRead func(*nsTable)

func (s *Store) ma3110OldError(t *nsTable, err error) error {
    if errors.Is(err,errNSCorrupt) {
        s.mu.Lock()
        if s.ns.hist==t {s.ns.fail(err)}
        s.mu.Unlock()
    }
    return err
}

func (s *Store) ma3110PinnedVersion(bucket,key,version string)(*historyVersionEntry,error){
    s.mu.Lock()
    if _,ok:=s.buckets[bucket];!ok{s.mu.Unlock();return nil,errNoSuchBucket}
    ns:=&s.ns
    if ns.damaged!=nil{
        err:=ns.damaged
        s.mu.Unlock()
        return nil,err
    }
    ck:=nsKey(bucket,key)
    l,ok:=ns.histMut.find(ck)
    if !ok && ns.histFrozen!=nil{l,ok=ns.histFrozen.find(ck)}
    if ok {
        defer s.mu.Unlock()
        for _,e:=range l{if e.versionID==version{return e,nil}}
        return nil,errNoSuchVersion
    }
    table:=ns.hist
    if table==nil{s.mu.Unlock();return nil,errNoSuchVersion}
    g:=table.g
    g.acquire()
    s.mu.Unlock()
    defer g.release()
    if hook:=ma3110BeforeBaseRead;hook!=nil{hook(table)}
    p,ok,e:=table.get(ck)
    if e!=nil{return nil,s.ma3110OldError(table,e)}
    if !ok{return nil,errNoSuchVersion}
    v,e:=g.ma3108Version(p,version)
    return v,s.ma3110OldError(table,e)
}
