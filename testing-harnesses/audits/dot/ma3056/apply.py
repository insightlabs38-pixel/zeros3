from pathlib import Path
import sys
a,z=map(Path,sys.argv[1:]);s=a.read_text()
p=s.index("func xdResidReach(");q=s.index("// xdBaseAt",p)
r=s[p:q]
old='''	n := min(len(t), len(b))
	best, bestScore, score := 0, 0, 0'''
new='''	n := min(len(t), len(b))
	if ma3056Bound && n>=1024 {
		return ma3056ReachBound(t,b,n,back)
	}
	best, bestScore, score := 0, 0, 0'''
assert r.count(old)==1
r=r.replace(old,new)
r+='''var ma3056Bound bool

func ma3056ReachBound(t,b []byte,n int,back bool) int {
	best, bestScore, score := 0,0,0
	for k:=1;k<=n;k++ {
		i,j:=k-1,k-1
		if back { i,j=len(t)-k,len(b)-k }
		if t[i]==b[j] {
			score++
			if score>bestScore {
				best,bestScore=k,score
			}
		} else {
			score--
			if score+n-k<=bestScore {break}
		}
	}
	return best
}

'''
z.write_text(s[:p]+r+s[q:])
