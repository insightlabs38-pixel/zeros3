from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func (s *Store) eligibleMultipartExpiry(');j=s.index('\nfunc ',i+6)
v=s[i:j]; p='s.mu.Lock()\n\tdefer s.mu.Unlock()'
q='if len(eligible) == limit {'
o='\treturn eligible\n}'
assert v.count(p)==v.count(q)==v.count(o)==1
v=v.replace(p,'''s.mu.Lock()
	locked:=time.Now()
	prioritize:=ma3550Age.Load() && limit>0 && len(s.uploads)<=4096''').replace(q,'if len(eligible) == limit && !prioritize {')
v=v.replace(o,'''	ma3550LockedNS.Add(time.Since(locked).Nanoseconds())
	s.mu.Unlock()
	if prioritize && len(eligible)>limit{
		ma3550Sorted.Add(1)
		slices.SortFunc(eligible,func(a,b *multipartUpload)int {
			if a.createdAt.Before(b.createdAt){return -1}
			if a.createdAt.After(b.createdAt){return 1}
			return strings.Compare(a.uploadID,b.uploadID)
		})
		return eligible[:limit]
	}
	return eligible
}''')
h='var ma3550Age atomic.Bool\nvar ma3550LockedNS,ma3550Sorted atomic.Int64\n\n'
b.write_text(s[:i]+h+v+s[j:])
