from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a,b=s.index('func (s *Store) queryChunkRootMembership('),s.index('// readVerifiedManifestRows')
old=s[a:b]
new=old.replace('func (s *Store) queryChunkRootMembership(', 'func (s *Store) ma2996StreamMembership(',1)
i,j=new.index('\t// Root identities'),new.index('\tfor i, o := range curObjs {',new.index('\t// Root identities'))
new=new[:i]+'''
	gotFor := func(i int32) []int32 {
		if !readable[i] {return nil}
		return hits[i]
	}
	counter := ma2996Counter{own: own, counts: counts, elsewhere: elsewhere, first: make(map[rootRef]int)}
	var partHits [][]int32
	previous := func(i int) []int32 {
		if i < 0 {return partHits[-i-1]}
		return hits[i]
	}
	emit := func(got []int32, i int, ref rootRef) {
		counter.add(ref, i, got, previous)
	}
'''+new[j:]
for roster, name in [('current[i]','current'),('history[i]','historical'),('snapshot[nSnap]','snapshot')]:
    old_emit='emit(got, rootRef{"'+name+'"'
    assert new.count(old_emit)==1
    new=new.replace(old_emit,'emit(got, int('+roster+'), rootRef{"'+name+'"')
m='emit(got, rootRef{"multipart",'
assert new.count(m)==1
new=new.replace(m,'''if len(got) > 1 {
					slices.Sort(got)
					got=slices.Compact(got)
				}
				partHits=append(partHits,got)
				emit(got, -len(partHits), rootRef{"multipart",''',1)
i=new.index('\townID, ownHit')
new=new[:i]+'\treturn counts, elsewhere, nil\n}\n\n'
new+='''
type ma2996Counter struct {
	own rootRef
	counts []int
	elsewhere []bool
	first map[rootRef]int
	added map[rootRef]map[int32]struct{}
}

func (c *ma2996Counter) add(ref rootRef, i int, got []int32, previous func(int) []int32) {
	first, dup := c.first[ref]
	other := ref != c.own
	if !dup {
		c.first[ref] = i
		for _, j := range got {
			c.counts[j]++
			c.elsewhere[j] = c.elsewhere[j] || other
		}
		return
	}
	if first == i {return}
	base := previous(first)
	extra := c.added[ref]
	for _, j := range got {
		if _, ok := slices.BinarySearch(base, j); ok {continue}
		if _, ok := extra[j]; ok {continue}
		if extra == nil {
			if c.added == nil {c.added = make(map[rootRef]map[int32]struct{})}
			extra = make(map[int32]struct{})
			c.added[ref]=extra
		}
		extra[j]=struct{}{}
		c.counts[j]++
		c.elsewhere[j]=c.elsewhere[j] || other
	}
}

'''
pos=old.index('{\n')
switch=old[:pos+2]+'''
	if ma2996Stream.Load() {return s.ma2996StreamMembership(own,q)}
	return s.ma2996SortMembership(own,q)
}

var ma2996Stream atomic.Bool

'''
old=old.replace('func (s *Store) queryChunkRootMembership(', 'func (s *Store) ma2996SortMembership(',1)
Path(sys.argv[2]).write_text(s[:a]+switch+old+new+s[b:])
