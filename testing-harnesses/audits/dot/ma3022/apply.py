from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
m="var ma3014Fused atomic.Bool"
assert s.count(m)==1;s=s.replace(m,m+"\nvar ma3022SingleDigest atomic.Bool")
a=s.index("func ma3014FusedBuild(");b=s.index("// stringMapsEqual reports",a)
q=s[a:b]
def sub(old,new):
 global q
 assert q.count(old)==1,(old,q.count(old))
 q=q.replace(old,new,1)
sub("var off int64\n\tfor i := range n {","""var off int64
	onlyOne:=ma3022SingleDigest.Load() && sameChunks && n>=128
	var first string
	if onlyOne {first=a.Chunks[0].SHA256}
	for i:=range n {""")
sub("off += x.Length","if onlyOne && x.SHA256!=first {onlyOne=false}\n\t\toff += x.Length")
sub('if sameChunks {\n\t\tset := make(map[string]struct{}, len(a.Chunks))','''if sameChunks {
		if onlyOne {
			uniqueA,uniqueB,shared=1,1,1
		} else {
		set := make(map[string]struct{}, len(a.Chunks))''')
sub("uniqueA, uniqueB, shared = len(set), len(set), len(set)","uniqueA, uniqueB, shared = len(set), len(set), len(set)\n\t\t}")
Path(sys.argv[2]).write_text(s[:a]+q+s[b:])
