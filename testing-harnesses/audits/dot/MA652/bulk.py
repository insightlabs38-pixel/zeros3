from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
i=s.index('func (c *remoteDiskCache) evictTo(')
j=s.index('// forget deletes',i)
x=s[i:j]
a='''	for c.used > target {
		victim, oldest := "", int64(math.MaxInt64)
		if trackVictims652 != nil { trackVictims652(len(c.files)) }
		for n, f := range c.files {
			if n != keep && f.last < oldest {
				victim, oldest = n, f.last
			}
		}
'''
b='''	type candidate struct { name string; last int64 }
	var byAge []candidate
	sorted, victims := false, 0
	for c.used > target {
		victim := ""
		if !sorted && victims >= 8 && len(c.files) >= 256 {
			// Pay the list and sort only once an actual bulk eviction
			// crossed the small linear-scan regime.
			byAge = make([]candidate, 0, len(c.files)-1)
			if trackVictims652 != nil { trackVictims652(len(c.files)) }
			for n, f := range c.files {
				if n != keep {
					byAge = append(byAge,candidate{n,f.last})
				}
			}
			slices.SortFunc(byAge,func(a,b candidate)int { return cmp.Compare(a.last,b.last) })
			sorted = true
		}
		if sorted {
			if len(byAge)>0 {
				victim, byAge = byAge[0].name, byAge[1:]
			}
		} else {
			oldest := int64(math.MaxInt64)
			if trackVictims652 != nil { trackVictims652(len(c.files)) }
			for n, f := range c.files {
				if n != keep && f.last < oldest {
					victim, oldest = n, f.last
				}
			}
		}
'''
assert x.count(a)==1
x=x.replace(a,b)
a='''		delete(c.files, victim)
		c.stats.DiskEvictions.Add(1)'''
assert x.count(a)==1
x=x.replace(a,a+'\n\t\tvictims++')
Path(argv[2]).write_text(s[:i]+x+s[j:])
