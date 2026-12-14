from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a,b=s.index("type authReachCtx struct"),s.index("// verifyBodiesDeep")
w=s[a:b]
def swap(old,new):
    global w
    assert w.count(old)==1,old
    w=w.replace(old,new,1)
swap("type authReachCtx struct {","""var ma2939Mode atomic.Uint32

type ma2939Path struct {
	prefix [authHardDepth+1][32]byte
	set map[[32]byte]bool
}

func (p *ma2939Path) contains(sha [32]byte, depth int) bool {
	if p.set != nil { return p.set[sha] }
	return slices.Contains(p.prefix[:depth-1], sha)
}

func ma2939NewPath(mode uint32) ma2939Path {
	var p ma2939Path
	if mode&2 == 0 { p.set = map[[32]byte]bool{} }
	return p
}

type authReachCtx struct {
	mode uint32
	done map[[32]byte]uint8""")
old="visited: map[[32]byte]bool{}, faulty: map[[32]byte]bool{}, live: map[[32]byte]bool{}, depth: map[[32]byte]int{}}"
new="""faulty: map[[32]byte]bool{}, mode: ma2939Mode.Load()}
	if a.mode&1 != 0 { a.done = map[[32]byte]uint8{} } else {
		a.visited, a.live, a.depth = map[[32]byte]bool{}, map[[32]byte]bool{}, map[[32]byte]int{}
	}"""
swap(old,new)
swap("""func (a *authReachCtx) mark(sha [32]byte, want func([]chunkRef), path map[[32]byte]bool, depth int) (int, error) {""","""func (a *authReachCtx) mark(sha [32]byte, want func([]chunkRef), path map[[32]byte]bool, depth int) (int, error) {
	p := ma2939Path{set:path}
	return a.markPath(sha,want,&p,depth)
}

func (a *authReachCtx) markPath(sha [32]byte, want func([]chunkRef), path *ma2939Path, depth int) (int, error) {""")
swap("a.mark(b.SHA, want, path, depth+1)","a.markPath(b.SHA, want, path, depth+1)")
swap("""	if a.visited[sha] {
		return a.depth[sha], nil
	}
	if path[sha] {""","""	if a.done != nil {
		if d,ok:=a.done[sha];ok { return int(d),nil }
	} else if a.visited[sha] {
		return a.depth[sha],nil
	}
	if path.contains(sha, depth) {""")
swap("""	path[sha] = true
	defer delete(path, sha)""","""	if path.set != nil {
		path.set[sha] = true
		defer delete(path.set,sha)
	} else {
		path.prefix[depth-1] = sha
	}""")
swap("""	a.visited[sha] = true
	a.live[sha] = true
	a.depth[sha] = int(rec.Depth)""","""	if a.done != nil {a.done[sha]=rec.Depth} else {
		a.visited[sha] = true
		a.live[sha] = true
		a.depth[sha] = int(rec.Depth)
	}""")
swap("if _, err := a.mark(sha, want, map[[32]byte]bool{}, 1);","path := ma2939NewPath(a.mode)\n\tif _, err := a.markPath(sha, want, &path, 1);")
swap("""	for _, f := range files {
		switch {
		case a.live[f]:""","""	for _, f := range files {
		var live bool
		if a.done!=nil {_,live=a.done[f]} else {live=a.live[f]}
		switch {
		case live:""")
s=s[:a]+w+s[b:]
old="if _, merr := a.mark(sha, func(c []chunkRef) { chunks = append(chunks, c...) }, map[[32]byte]bool{}, 1);"
assert s.count(old)==1
s=s.replace(old,"path := ma2939NewPath(a.mode)\n\tif _, merr := a.markPath(sha, func(c []chunkRef) { chunks = append(chunks, c...) }, &path, 1);",1)
Path(sys.argv[2]).write_text(s)
