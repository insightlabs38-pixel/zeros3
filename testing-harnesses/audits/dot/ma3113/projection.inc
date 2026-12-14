var ma3113Arm atomic.Uint32

func ma3113Borrow(entries []*historyVersionEntry,keep *int,cutoff *time.Time)[]*historyVersionEntry{
    eligible:=len(entries)
    if keep!=nil {eligible=max(0,eligible-*keep)}
    if eligible==0{return nil}
    bySeq:=func(a,b *historyVersionEntry)int{return cmp.Compare(a.seq,b.seq)}
    if !slices.IsSortedFunc(entries,bySeq){
        sorted:=append([]*historyVersionEntry(nil),entries...)
        slices.SortFunc(sorted,bySeq)
        out:=sorted[:0]
        for _,e:=range sorted[:eligible]{if cutoff==nil||e.archivedAt.Before(*cutoff){out=append(out,e)}}
        if len(out)==0{return nil}
        return out
    }
    prefix:=entries[:eligible:eligible]
    if cutoff==nil{return prefix}
    i:=0
    for i<len(prefix)&&prefix[i].archivedAt.Before(*cutoff){i++}
    if i==len(prefix){return prefix}
    var out []*historyVersionEntry
    for _,e:=range prefix[i+1:]{
        if e.archivedAt.Before(*cutoff){
            if out==nil {out=append(out,prefix[:i]...)}
            out=append(out,e)
        }
    }
    if out!=nil{return out}
    if i==0{return nil}
    return prefix[:i:i]
}

type ma3113HistoryRow struct {key string; versions []*historyVersionEntry}
func(s *Store)ma3113HistoryRows(bucket,prefix,only string)([]ma3113HistoryRow,error){
    if only!=""{
        if !strings.HasPrefix(only,prefix){return nil,nil}
        s.mu.Lock()
        l,err:=s.histFind(bucket,only)
        s.mu.Unlock()
        if len(l)==0{return nil,err}
        return []ma3113HistoryRow{{key:only,versions:l}},err
    }
    lo:=nsKey(bucket,prefix)
    s.mu.Lock()
    v,release,err:=s.nsHistoryView(lo)
    s.mu.Unlock()
    if err!=nil{return nil,err}
    defer release()
    var out []ma3113HistoryRow
    for v.next()&&bytes.HasPrefix(v.key,[]byte(lo)){
        l,err:=v.value()
        if err!=nil{return nil,s.nsFailed(err)}
        out=append(out,ma3113HistoryRow{key:string(v.key[len(bucket)+1:]),versions:l})
    }
    return out,s.nsFailed(v.err)
}
