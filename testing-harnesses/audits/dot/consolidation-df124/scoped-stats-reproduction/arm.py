"""Avoid result materialization; retain all original pinned value validation."""
from pathlib import Path
import sys
p=Path(sys.argv[1]);mode=sys.argv[2];s=p.read_text()
i=s.index('func (s *Store) computeStats(')
j=s.index('// A bucket can be visible',i)
prefix=s[i:j]
a='''	if sel.bucket == "" {
		if err := s.statsCurrentBuckets(bucketSet); err != nil {
			return StatsResult{}, err
		}
	} else {
		all, err := s.snapshotNamespace()
		if err != nil {
			return StatsResult{}, err
		}
		for _, o := range all {
			bucketSet[o.bucket] = true
		}
	}'''
b='''	if err := s.statsCurrentBuckets(bucketSet); err != nil {
		return StatsResult{}, err
	}'''
assert prefix.count(a)==1
s=s[:i]+prefix.replace(a,b)+s[j:]
if mode=="both":
 a='func (s *Store) statsWholeHistoryTotals() (n, b int64, err error) {'
 b='func (s *Store) statsHistoryTotals(sel statsScope) (n, b int64, err error) {'
 assert s.count(a)==1
 s=s.replace(a,b)
 a='''		n += int64(len(list))
		for _, e := range list {'''
 b='''		if sel.bucket != "" {
			bucket, key, _ := strings.Cut(string(v.key), "\\x00")
			if !sel.matches(bucket, key) {
				continue
			}
		}
		n += int64(len(list))
		for _, e := range list {'''
 assert s.count(a)==1
 s=s.replace(a,b)
 i=s.index('\n\tif sel.bucket == "" {\n\t\tcount, bytes, err := s.statsWholeHistoryTotals()',s.index('func (s *Store) computeStats('))
 j=s.index('\n\tfor _, up := range s.snapshotUploads()',i)
 s=s[:i]+'''
	count, bytes, err := s.statsHistoryTotals(sel)
	if err != nil {
		return StatsResult{}, err
	}
	res.HistoricalVersionCount, res.HistoricalVersionLogicalBytes = count, bytes
'''.rstrip()+s[j:]
elif mode!="bucket": raise ValueError(mode)
p.write_text(s)
