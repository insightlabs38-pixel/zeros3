from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func scanSegmentFile(');b=s.index('// recoverSegments runs at open',a)
q=s[a:b]
old='\tfor fill(int(rh)) {'
assert q.count(old)==1
q=q.replace(old,'''	const scanBlock = 1024
	var blocks [][]packEntry
	for fill(int(rh)) {''')
old='\t\tsc.entries = append(sc.entries, e)'
assert q.count(old)==1
q=q.replace(old,'''		if ma1650Trial && len(sc.entries)==scanBlock{
			blocks=append(blocks,sc.entries)
			sc.entries=make([]packEntry,0,scanBlock)
		}
		sc.entries = append(sc.entries, e)''')
old='\t// A pack index cannot repeat a digest'
assert q.count(old)==1
q=q.replace(old,'''	if len(blocks)!=0{
		all:=make([]packEntry,0,len(blocks)*scanBlock+len(sc.entries))
		for _,block:=range blocks{all=append(all,block...)}
		sc.entries=append(all,sc.entries...)
	}
	// A pack index cannot repeat a digest''')
s=s[:a]+'var ma1650Trial bool\n\n'+q+s[b:]
p.write_text(s)
