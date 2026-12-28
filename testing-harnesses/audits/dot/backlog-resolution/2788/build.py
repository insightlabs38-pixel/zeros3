from pathlib import Path
import difflib
s=Path('/tmp/zs-base235/zeros3.go').read_text()
a=s.index('func (s *Store) computeStats(')
b=s.index('\n// =============================================================================',a)
Path('studies/2788/stock_oracle_test.go').write_text('package main\n\nimport ("fmt";"path/filepath")\n'+s[a:b].replace('func (s *Store) computeStats(', 'func (s *Store) stockStats2788(',1))
x=s
def once(old,new,start=0):
 global x
 at=x.index(old,start)
 x=x[:at]+new+x[at+len(old):]
once('type reachOpts struct {','''type reachOpts struct {
	// currentBuckets is an optional stats projection of the same captured current
	// view. Include empty buckets under Store.mu, then every decoded row's bucket.
	// It is used only for non-marked current scans.
	currentBuckets map[string]bool''')
a=x.index('func (s *Store) reachabilityScanOpts(')
once('''			view, release, err = s.nsObjectView("")
			s.mu.Unlock()''','''			view, release, err = s.nsObjectView("")
			for name := range s.buckets {
				if o.currentBuckets != nil {
					o.currentBuckets[name] = true
				} else {
					break
				}
			}
			s.mu.Unlock()''',a)
# Avoid scanning any buckets outside the stats path.
once('''			for name := range s.buckets {
				if o.currentBuckets != nil {
					o.currentBuckets[name] = true
				} else {
					break
				}
			}''','''			if o.currentBuckets != nil {
				for name := range s.buckets {
					o.currentBuckets[name] = true
				}
			}''',a)
once('''			roots.root(scopeCurrent, false, view.key, "", e.manifestUUID, e.manifestSHA256, e.size)''','''			if o.currentBuckets != nil {
				bucket, _, _ := bytes.Cut(view.key, []byte{0})
				if !o.currentBuckets[string(bucket)] {
					o.currentBuckets[string(bucket)] = true
				}
			}
			roots.root(scopeCurrent, false, view.key, "", e.manifestUUID, e.manifestSHA256, e.size)''',a)
a=x.index('func (s *Store) computeStats(')
old='''	bucketSet := map[string]bool{}
	if err := s.statsCurrentBuckets(bucketSet); err != nil {
		return StatsResult{}, err
	}
	// A bucket can be visible with zero objects; make sure it still
	// counts toward bucket_count even though it contributes no
	// namespaceObject rows above.
	for _, name := range s.bucketNames() {
		bucketSet[name] = true
	}

	res := StatsResult{ScopeBucket: sel.bucket, ScopePrefix: sel.prefix, ScopeKey: sel.key}
	if sel.bucket == "" {
		res.BucketCount = len(bucketSet)
	} else if bucketSet[sel.bucket] {
		res.BucketCount = 1
	}'''
once(old,'''	bucketSet := map[string]bool{}
	res := StatsResult{ScopeBucket: sel.bucket, ScopePrefix: sel.prefix, ScopeKey: sel.key}''',a)
once('reachOpts{dependencies: true, cur:', 'reachOpts{dependencies: true, currentBuckets: bucketSet, cur:',a)
once('''	if scanErr != nil {
		return StatsResult{}, scanErr
	}

	count, bytes, err := s.statsHistoryTotals(sel)''','''	if scanErr != nil {
		return StatsResult{}, scanErr
	}
	if sel.bucket == "" {
		res.BucketCount = len(bucketSet)
	} else if bucketSet[sel.bucket] {
		res.BucketCount = 1
	}

	count, bytes, err := s.statsHistoryTotals(sel)''',a)
Path('studies/2788/native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),x.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
