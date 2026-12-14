from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
start=s.index("func (s *Store) computeStats(")
i=s.index("\n\tall, err := s.snapshotNamespace()",start)
j=s.index("\n\t// One scan serves both halves",i)
old=s[i:j]
res="res := StatsResult{ScopeBucket: sel.bucket, ScopePrefix: sel.prefix, ScopeKey: sel.key}"
assert old.count(res)==1 and old.count("s.bucketNames()")==1
old=old.replace("\t"+res+"\n","")
new='''
    res := StatsResult{ScopeBucket: sel.bucket, ScopePrefix: sel.prefix, ScopeKey: sel.key}
    if ma3236Fast.Load() {
        s.mu.Lock()
        if err:=s.ns.damaged;err!=nil{
            s.mu.Unlock()
            return StatsResult{},err
        }
        if sel.bucket=="" {
            res.BucketCount=len(s.buckets)
        }else if _,ok:=s.buckets[sel.bucket];ok{
            res.BucketCount=1
        }
        s.mu.Unlock()
    } else {
'''+old+'''    }
'''
s=s[:start]+"var ma3236Fast atomic.Bool\n\n"+s[start:i]+new+s[j:]
b.write_text(s)
