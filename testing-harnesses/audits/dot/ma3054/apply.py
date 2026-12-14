from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
x=s.index("type xdDictIndex struct");y=s.index("func (x *xdDictIndex) blocks",x)
r=s[x:y]
def edit(a,b):
 global r
 assert r.count(a)==1,(r.count(a),a[:80])
 r=r.replace(a,b)
edit("type xdDictIndex struct {","var ma3054DropCommon,ma3054LazyFilter bool\n\ntype xdDictIndex struct {")
edit('''x := &xdDictIndex{srcs: srcs, pos: map[uint64][]uint32{}, common: map[uint64]bool{}}
	filter := make([]uint64, 1<<18)''','''x := &xdDictIndex{srcs: srcs, pos: map[uint64][]uint32{}}
	if !ma3054DropCommon{x.common=map[uint64]bool{}}
	var filter []uint64
	if !ma3054LazyFilter{filter=make([]uint64,1<<18)}''')
edit("""		for _, r := range f.lits {
			for p := r[0]; p+xdDictGram <= r[1]; p++ {
				g := xdGram(f.prog[p:])
				x.pos[g] = nil""","""		for _, r := range f.lits {
			if filter==nil && r[1]-r[0]>=xdDictGram {filter=make([]uint64,1<<18)}
			for p := r[0]; p+xdDictGram <= r[1]; p++ {
				g := xdGram(f.prog[p:])
				x.pos[g] = nil""")
edit('''if !ok || x.common[g] {''','''if !ok || (!ma3054DropCommon&&x.common[g]) {''')
edit('''x.common[g], x.pos[g] = true, nil''','''if ma3054DropCommon{delete(x.pos,g)}else{x.common[g],x.pos[g]=true,nil}''')
edit('''|| x.common[g] || len(x.pos[g]) == 0''','''|| (!ma3054DropCommon&&x.common[g]) || len(x.pos[g]) == 0''')
b.write_text(s[:x]+r+s[y:])
