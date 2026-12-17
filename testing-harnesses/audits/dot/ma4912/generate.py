from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:]);s=p.read_text()
start=s.index("func (s *Store) computeStats")
end=s.index("func (",start+1)
a=s[start:end]
i=a.index("\tall, err :=")
j=a.index("\t// A bucket",i)
orig=a[i:j]
a=a[:i]+'''	bucketSet := map[string]bool{}
	if statsViewMA4912.Load()&1 != 0 {
		if err := s.statsCurrentBucketsMA4912(bucketSet); err != nil {return StatsResult{},err}
	} else {
		all, err := s.snapshotNamespace()
		if err != nil {return StatsResult{},err}
		for _, o := range all {bucketSet[o.bucket] = true}
	}
'''+a[j:]
assert "s.snapshotNamespace()" in orig and "bucketSet[o.bucket]" in orig
i=a.index("\thist, err :=");j=a.index("\tfor _, up :=",i)
orig=a[i:j]
a=a[:i]+'''	if statsViewMA4912.Load()&2 != 0 {
		count, bytes, err := s.statsHistoryTotalsMA4912(sel)
		if err != nil {return StatsResult{},err}
		res.HistoricalVersionCount, res.HistoricalVersionLogicalBytes = count, bytes
	} else {
'''+orig+'''	}
'''+a[j:]
s=s[:start]+a+s[end:]
s+="""

var statsViewMA4912 atomic.Int64

// Same captured namespace, value validation, iteration and release points
// as snapshotNamespace. Only the per-row result slice is unnecessary here.
func (s *Store) statsCurrentBucketsMA4912(out map[string]bool) error {
    s.mu.Lock()
    v,release,err:=s.nsObjectView("")
    s.mu.Unlock()
    if err!=nil{return err}
    defer release()
    for v.next(){
        if _,err:=v.value();err!=nil{return s.nsFailed(err)}
        bucket,_,_:=bytes.Cut(v.key, []byte{0})
        if !out[string(bucket)] {out[string(bucket)]=true}
    }
    return s.nsFailed(v.err)
}

func (s *Store) statsHistoryTotalsMA4912(sel statsScope) (n,b int64,err error) {
    s.mu.Lock()
    v,release,err:=s.nsHistoryView("")
    s.mu.Unlock()
    if err!=nil{return 0,0,err}
    defer release()
    for v.next(){
        list,err:=v.value()
        if err!=nil{return 0,0,s.nsFailed(err)}
        bucket,key,_:=bytes.Cut(v.key, []byte{0})
        if !sel.matches(string(bucket),string(key)){continue}
        n+=int64(len(list))
        for _,e:=range list{b+=e.size}
    }
    return n,b,s.nsFailed(v.err)
}
"""
q.write_text(s)
