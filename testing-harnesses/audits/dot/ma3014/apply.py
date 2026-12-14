from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func buildObjectDiff(");b=s.index("// stringMapsEqual reports",a)
old=s[a:b]
p=old.index("{\n")
front=old[:p+2]+"""	if ma3014Fused.Load(){return ma3014FusedBuild(a,b)}
	return ma3014StockDiff(a,b)
}
var ma3014Fused atomic.Bool

"""
stock=old.replace("func buildObjectDiff(","func ma3014StockDiff(",1)
alt=old.replace("func buildObjectDiff(","func ma3014FusedBuild(",1)
i=alt.index("\tconst inA")
j=alt.index("\n\tresult := objectDiffResult",i)
body=alt[i:j]
body=body.replace("\tuniqueB := 0\n","",1).replace("\tuniqueA, shared := 0, 0\n\tvar aReuse, bReuse int64\n","",1)
alt=alt[:i]+"""	n:=min(len(a.Chunks),len(b.Chunks))
	sameChunks:= len(a.Chunks)==len(b.Chunks) && a.Size==b.Size
	diverged:= len(a.Chunks)!=len(b.Chunks)
	var off int64
	for i:=range n {
		x,y:=a.Chunks[i],b.Chunks[i]
		if x.SHA256!=y.SHA256 {diverged=true;sameChunks=false;break}
		if x!=y {sameChunks=false}
		off+=x.Length
	}
	var uniqueA,uniqueB,shared int
	var aReuse,bReuse int64
	if sameChunks {
		set:=make(map[string]struct{},len(a.Chunks))
		for _,c:=range a.Chunks {set[c.SHA256]=struct{}{}}
		uniqueA,uniqueB,shared=len(set),len(set),len(set)
		aReuse,bReuse=off,off
	} else {
"""+body+"\n\t}\n"+alt[j:]
i=alt.index('\tsameChunks := len(a.Chunks)')
j=alt.index('\tidA, idB :=',i)
alt=alt[:i]+alt[j:]
i=alt.index('\tn := len(a.Chunks)')
j=alt.index('\tresult.HasDivergence',i)
alt=alt[:i]+alt[j:]
Path(sys.argv[2]).write_text(s[:a]+front+stock+alt+s[b:])
