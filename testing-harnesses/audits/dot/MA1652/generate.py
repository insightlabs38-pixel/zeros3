from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func scanSegmentFile(');b=s.index('// recoverSegments runs at open',a)
q=s[a:b]
old='''	if set.hits > 0 {
		seen := make(map[[32]byte]struct{}, len(sc.entries))
		for i, e := range sc.entries {
			if _, dup := seen[e.sha]; dup {
				sc.entries, sc.valid = sc.entries[:i], int64(e.off)-rh
				break
			}
			seen[e.sha] = struct{}{}
		}
	}
	return sc, nil
}

'''
new='''	if duplicate := firstSegmentRepeat(sc.entries,&set); duplicate>=0 {
		sc.valid = int64(sc.entries[duplicate].off)-rh
		sc.entries = sc.entries[:duplicate]
	}
	return sc,nil
}

// A repeated digest necessarily shares a repeated bit. Compare full digests
// for every such candidate and retain the original physical order.
func firstSegmentRepeat(entries []packEntry,set *packDigestSet)int{
	if set.hits==0{return -1}
	n:=len(entries)
	if set.hits<=n/2{n=2*set.hits}
	seen:=make(map[[32]byte]struct{},n)
	for i:=range entries {
		sum:=&entries[i].sha
		w,b:=set.slot(sum)
		if set.again[w]&b==0{continue}
		if _,duplicate:=seen[*sum];duplicate{return i}
		seen[*sum]=struct{}{}
	}
	return -1
}

'''
assert q.count(old)==1
s=s[:a]+q.replace(old,new)+s[b:]
p.write_text(s)
