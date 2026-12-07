import pathlib,sys
a,b=map(pathlib.Path,sys.argv[1:])
s=a.read_text()
for method in ('put','add'):
 i=s.index('func (t *digestTable) '+method+'(')
 j=s.index('\n}',i)+2
 part=s[i:j]
 old='''	if 2*(len(t.keys)+1) > len(t.slots) {
		t.grow()
	}
	for h := t.hash(&sum) & t.mask; ; h = (h + 1) & t.mask {'''
 new='''	hash := t.hash(&sum)
	for h := hash & t.mask; ; h = (h + 1) & t.mask {'''
 assert part.count(old)==1
 part=part.replace(old,new)
 p='''		if p == 0 {
			t.keys, t.lens'''
 q='''		if p == 0 {
			// A duplicate updates its existing slot even at the cutoff.
			if 2*(len(t.keys)+1) > len(t.slots) {
				t.grow()
				h = hash & t.mask
				for t.slots[h] != 0 {
					h = (h + 1) & t.mask
				}
			}
			t.keys, t.lens'''
 assert part.count(p)==1
 s=s[:i]+part.replace(p,q)+s[j:]
b.write_text(s)
