from pathlib import Path
import sys
p,q,t=map(Path,sys.argv[1:])
s=p.read_text()
a=s.index('func (s *Store) verifyWholeObjects(')
b=s.index('// wholeCollect appends',a)
old=s[a:b]
new=old
def replace(x,y):
 global new
 assert new.count(x)==1
 new=new.replace(x,y,1)
replace('''	found := make([][]VerifyIssue, len(uuids))
	if testHook''','''	// Most verified stores have no issue to hold. Both worker phases use
	// disjoint indexed slots after synchronized first allocation.
	var found [][]VerifyIssue
	var foundOnce sync.Once
	ensureFound := func() { found = make([][]VerifyIssue, len(uuids)) }
	if testHook''')
replace('''			parts[b] = s.wholeCollect(rr, bad, uuids[k], k, &refBuf, &found[k], parts[b])''','''			var issues []VerifyIssue
			parts[b] = s.wholeCollect(rr, bad, uuids[k], k, &refBuf, &issues, parts[b])
			if len(issues) != 0 {
				foundOnce.Do(ensureFound)
				found[k] = issues
			}''')
replace('''			found[k] = append(found[k], VerifyIssue{''','''			foundOnce.Do(ensureFound)
			found[k] = append(found[k], VerifyIssue{''')
q.write_text(s[:a]+new+s[b:])
t.write_text('package main\nimport("maps";"slices")\n'+old.replace('func (s *Store) verifyWholeObjects(', 'func ma2544OldWhole(s *Store,',1))
