from pathlib import Path
import sys
p,q,test=map(Path,sys.argv[1:]);s=p.read_text()
a=s.index("func (s *Store) remoteOffload(")
b=s.index("\n}\n",a)+3
stock=s[a:b]
o="\towners := map[int32]map[string]struct{}{}\n\trr, err := s.computeReachabilityObserved(false, func(scope rootScope, bucket, key string, chunks []chunkRef) {"
n="""    // Arrival grouping does not use prune cohorts. Keep the observer so
    // the reachability walk, metadata checks and authority folding are unchanged.
    skipCohorts := opt.ignoreCohorts || opt.online && remoteBundleHold > 0
    owners := map[int32]map[string]struct{}{}
    rr, err := s.computeReachabilityObserved(false, func(scope rootScope, bucket, key string, chunks []chunkRef) {
        if skipCohorts {return}"""
assert stock.count(o)==1
m=stock.replace(o,n)
o="cohort: remoteCohort(owners[int32(i)], opt.ignoreCohorts)"
assert m.count(o)==1
m=m.replace(o,"cohort: remoteCohort(owners[int32(i)], skipCohorts)")
q.write_text(s[:a]+m+s[b:])
test.write_text('package main\nimport ("cmp";"context";"errors";"fmt";"os";"slices")\n'+stock.replace("remoteOffload(","ma4976StockOffload(",1)+"\n")
