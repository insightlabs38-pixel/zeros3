from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
m="var ma3014Fused atomic.Bool"
assert s.count(m)==1
s=s.replace(m,m+"\nvar ma3016Adaptive atomic.Bool")
start=s.index("func ma3014FusedBuild(")
i=s.index("\t\tset := make(map[string]struct{}, len(a.Chunks))",start)
j=s.index("\n\t\taReuse, bReuse = off, off",i)
s=s[:i]+'''		distinct := 0
		if ma3016Adaptive.Load() {
			distinct=ma3016CountDistinct(a.Chunks)
		} else {
			set:=make(map[string]struct{},len(a.Chunks))
			for _,c:=range a.Chunks{set[c.SHA256]=struct{}{}}
			distinct=len(set)
		}
		uniqueA,uniqueB,shared=distinct,distinct,distinct'''+s[j:]
i=s.index("// stringMapsEqual reports")
s=s[:i]+'''
func ma3016CountDistinct(rows []syncChunkDescriptor) int {
	n:=len(rows)
	initial:=min(n,256)
	set:=make(map[string]struct{},initial)
	for _,r:=range rows[:initial]{set[r.SHA256]=struct{}{}}
	reserved:=n<=1024
	if !reserved && len(set)>=192{
		full:=make(map[string]struct{},n)
		for k:=range set{full[k]=struct{}{}}
		set,reserved=full,true
	}
	for _,r:=range rows[initial:]{
		set[r.SHA256]=struct{}{}
		if !reserved && len(set)==1024 {
			full:=make(map[string]struct{},n)
			for k:=range set{full[k]=struct{}{}}
			set,reserved=full,true
		}
	}
	return len(set)
}

'''+s[i:]
Path(sys.argv[2]).write_text(s)
