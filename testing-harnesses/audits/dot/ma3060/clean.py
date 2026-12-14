from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
p=s.index("func xdResidReach(");q=s.index("// xdBaseAt",p)
r=s[p:q]
needle='''	n := min(len(t), len(b))
	best, bestScore, score := 0, 0, 0'''
assert r.count(needle)==1
r=r.replace(needle,'''	n := min(len(t), len(b))
	if !back && n>=1024 {
		return xdResidForwardBound(t[:n],b[:n])
	}
	best, bestScore, score := 0, 0, 0''',1)
r+='''// xdResidForwardBound cannot skip a better prefix: even an all-match
// tail cannot exceed score plus its remaining length. Ties keep the
// earlier prefix, as in the original scan.
func xdResidForwardBound(t,b []byte) int {
	best,bestScore,score:=0,0,0
	for i,v:=range t {
		if v==b[i] {
			score++
			if score>bestScore { best,bestScore=i+1,score }
		} else {
			score--
			if score+len(t)-i-1<=bestScore { break }
		}
	}
	return best
}

'''
b.write_text(s[:p]+r+s[q:])
