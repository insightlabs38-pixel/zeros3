from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func scanSegmentFile(')
b=s.index('// recoverSegments runs at open',a)
q=s[a:b]
q='var ma1647Experiment int\n\n'+q
old='''		sc.entries = append(sc.entries, e)
		sc.valid += rh + int64(e.stored)'''
new=old+'''
		if ma1647Experiment&2 != 0 && len(sc.entries)==128 {
			avg:=max(1,(sc.valid-packHeaderSize)/128)
			hint:=int(min(int64(8192),(sc.size-packHeaderSize)/avg))
			if hint>2*cap(sc.entries){
				sc.entries=slices.Grow(sc.entries,hint-len(sc.entries))
			}
		}
'''
assert q.count(old)==1;q=q.replace(old,new)
old='''		seen := make(map[[32]byte]struct{}, len(sc.entries))
		for i, e := range sc.entries {
			if _, dup := seen[e.sha]; dup {'''
new='''		hint:=len(sc.entries)
		if ma1647Experiment&1!=0{
			hint=min(hint,2*set.hits)
		}
		seen := make(map[[32]byte]struct{}, hint)
		for i, e := range sc.entries {
			if ma1647Experiment&1!=0{
				w,b:=set.slot(&e.sha)
				if set.again[w]&b==0{continue}
			}
			if _, dup := seen[e.sha]; dup {'''
assert q.count(old)==1;q=q.replace(old,new)
s=s[:a]+q+s[b:]
p.write_text(s)
