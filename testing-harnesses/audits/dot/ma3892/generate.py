from pathlib import Path
import sys
a,b,c=map(Path,sys.argv[1:])
s=a.read_text()
lo=s.index('func (s *Store) reconEstimate(');hi=s.index('// selectPacks adds',lo)
q=s[lo:hi];x='(now, planned float64) {'
assert q.count(x)==1
q=q.replace(x,x+'\n if ma3892Mode&1!=0{return s.ma3892Estimate(f,order)}')
x='''	count := func(where map[[32]byte][2]int64, got [][32]byte) int {
		ws := map[win]bool{}'''
assert q.count(x)==1
q=q.replace(x,'''    var memo map[win]bool
	count := func(where map[[32]byte][2]int64, got [][32]byte) int {
		ws:=memo
        if ws==nil {ws=map[win]bool{}}else{clear(ws)}''')
x='		return len(ws)'
assert q.count(x)==1
q=q.replace(x,'''        if ma3892Mode&2!=0 && len(ws)<=2048 {memo=ws}else{memo=nil}
'''+x)
b.write_text(s[:lo]+c.read_text()+'\n'+q+s[hi:])
