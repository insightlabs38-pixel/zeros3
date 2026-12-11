from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func scanSegmentFile(');b=s.index('// recoverSegments runs at open',a)
q=s[a:b]
old='''		seen := make(map[[32]byte]struct{}, len(sc.entries))
		for i, e := range sc.entries {
			if _, dup := seen[e.sha]; dup {'''
new='''		hint:=len(sc.entries)
		if ma1649Trial && set.hits<hint/2{hint=2*set.hits}
		seen := make(map[[32]byte]struct{},hint)
		for i,e:=range sc.entries {
			if ma1649Trial {
				w,b:=set.slot(&e.sha)
				if set.again[w]&b==0{continue}
			}
			if _,dup:=seen[e.sha];dup {'''
assert q.count(old)==1
s=s[:a]+'var ma1649Trial bool\n\n'+q.replace(old,new)+s[b:]
p.write_text(s)
