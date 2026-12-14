from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
start=s.index("func (s *Store) computeStats(")
i=s.index("\n\tall, err := s.snapshotNamespace()",start)
j=s.index("\n\t// One scan serves both halves",i)
assert s[i:j].count("s.bucketNames()")==1
new='''
    res := StatsResult{ScopeBucket: sel.bucket, ScopePrefix: sel.prefix, ScopeKey: sel.key}
    bucketSet:=map[string]bool{}
    s.mu.Lock()
    if err:=s.ns.damaged;err!=nil{
        s.mu.Unlock()
        return StatsResult{},err
    }
    for name:=range s.buckets {bucketSet[name]=true}
    s.mu.Unlock()
'''
s=s[:i]+new+s[j:]
start=s.index("func (s *Store) computeStats(")
end=s.index("\nfunc ",start+10)
body=s[start:end]
needle="\t\tif m == nil {"
assert body.count(needle)==1
body=body.replace(needle,"\t\t// Preserve the union with buckets represented by visible object rows.\n\t\tbucketSet[bucket]=true\n"+needle)
needle="\tif scanErr != nil {\n\t\treturn StatsResult{}, scanErr\n\t}"
assert body.count(needle)==1
body=body.replace(needle,needle+'''
    if sel.bucket=="" {
        res.BucketCount=len(bucketSet)
    }else if bucketSet[sel.bucket]{
        res.BucketCount=1
    }
''')
b.write_text(s[:start]+body+s[end:])
