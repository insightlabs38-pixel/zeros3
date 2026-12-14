from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
p=s.index("func (s *Store) looseDead(")
s=s[:p]+"""type ma2983Sample struct {
	cpu atomic.Int64
	wall atomic.Int64
	calls atomic.Int64
}
var ma2983Measure atomic.Bool
var ma2983Stats [4]ma2983Sample
var ma2983Eligible atomic.Int64
func ma2983CPU() int64{
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF,&r)
	return r.Utime.Nano()+r.Stime.Nano()
}
func ma2983Timer(i int) func() {
	if !ma2983Measure.Load(){return func(){}}
	w,c:=time.Now(),ma2983CPU()
	return func(){
		m:=&ma2983Stats[i]
		m.cpu.Add(ma2983CPU()-c)
		m.wall.Add(time.Since(w).Nanoseconds())
		m.calls.Add(1)
	}
}

"""+s[p:]
for i,name in enumerate(("looseList","looseDead","checkChunksProven","graphMark")):
    token="func (s *Store) "+name+"("
    k=s.index("\n",s.index(token))
    assert s[k-1]=="{"
    s=s[:k]+f"\n\tdefer ma2983Timer({i})()"+s[k:]
fast=[x for x in s.splitlines() if x.lstrip().startswith("fast := ma2978FastPaths.Load()")]
assert len(fast)==1
s=s.replace(fast[0],fast[0]+"\n if fast && ma2983Measure.Load(){ma2983Eligible.Add(1)}",1)
Path(sys.argv[2]).write_text(s)
