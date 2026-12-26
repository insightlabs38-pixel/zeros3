from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) captureSideNow(');b=s.index('\nfunc (x *captureSide) size(',a)
f=s[a:b]
old='''if k := m.rootKind(); k != nil && heads[m.ID] == nil {
					r, err := s.typedRoot(k, m.ID, 0)
					if err != nil {
						return fmt.Errorf("member %s: %w", m.Name, err)
					}
					heads[m.ID] = r
				}
				x.open[i] = s.vols.writers[m.ID] != nil || s.vols.trees[m.ID] != nil'''
new='''if k := m.rootKind(); k != nil {
                    key := rootTxnKey(k,m.ID)
                    if heads[key] == nil {
					    r, err := s.typedRoot(k, m.ID, 0)
					    if err != nil { return fmt.Errorf("member %s: %w", m.Name, err) }
					    heads[key] = r
                    }
                    x.open[i] = k == volumeKind && s.vols.writers[m.ID] != nil || k == fileTreeKind && s.vols.trees[m.ID] != nil
				}'''
assert f.count(old)==1
f=f.replace(old,new)
old='''r := heads[m.ID]
			if r == nil {
				continue
			}'''
new='''k := m.rootKind()
            if k == nil {continue}
            r := heads[rootTxnKey(k,m.ID)]
			if r == nil {
				continue
			}'''
assert f.count(old)==1
s=s[:a]+f.replace(old,new)+s[b:]
a=s.index('func (s *Store) captureFork(');b=s.index('\n// put is the record',a);f=s[a:b]
old='made := map[string]int{} // a root\'s place in t.Roots'
new='''type sourceKey struct { root string; generation uint64 }
    made := map[sourceKey]int{} // a typed source generation's place in t.Roots'''
assert f.count(old)==1;f=f.replace(old,new)
old='''k, ok := made[m.ID]
		if !ok {
			k = len(t.Roots)
			made[m.ID] = k'''
new='''key := sourceKey{rootTxnKey(m.rootKind(),m.ID),m.Generation}
        k, ok := made[key]
		if !ok {
			k = len(t.Roots)
			made[key] = k'''
assert f.count(old)==1
s=s[:a]+f.replace(old,new)+s[b:]
Path(sys.argv[2]).write_text(s)
