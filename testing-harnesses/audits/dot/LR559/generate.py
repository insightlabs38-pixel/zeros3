from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (store *Store) gcOffline(');b=s.index('\n\tvar unreachableChunkPaths',a)
q=s[a:b];mark='	live := rr.liveSet()'
assert q.count(mark)==1
q=q.replace(mark,'''	return store.auditGCReport(apply,rr,nil)
}

// In this test-only adapter pass precomputed pack accounting only in one
// sealed, exclusive, read-only observation. Never cache it after the suite.
func (store *Store) auditGCReport(apply bool,rr reachabilityResult, usage func() []packUsage) (GCResult,error) {
	live := rr.liveSet()''')
s=s[:a]+q+s[b:]
a=s.index('func (store *Store) auditGCReport');b=s.index('	res.PackSummary = summarizePacks(usages)',a)
q=s[a:b];old='usages := store.packUsagesLive(live)'
assert q.count(old)==1
q=q.replace(old,'''var usages []packUsage
	if usage!=nil {usages=usage()}else{usages=store.packUsagesLive(live)}''')
s=s[:a]+q+s[b:]
a=s.index('func (s *Store) tierStatus(');b=s.index('	held := map[string]int{}',a)
q=s[a:b];assert q.count('usages := s.packUsages(rr.live())')==1
q=q.replace('res := TierStatusResult{','''return s.auditTierStatus(rr,nil)
}

func (s *Store) auditTierStatus(rr reachabilityResult, usage func() []packUsage) (TierStatusResult,error) {
	res := TierStatusResult{''')
q=q.replace('s.scanChunkFiles(rr.ReferencedChunks)','walkFileBytes(filepath.Join(s.root,"chunks"),func(string)bool{return false})')
q=q.replace('usages := s.packUsages(rr.live())','var usages []packUsage\n if usage!=nil {usages=usage()}else{usages=s.packUsagesLive(rr.liveSet())}')
p.write_text(s[:a]+q+s[b:])
