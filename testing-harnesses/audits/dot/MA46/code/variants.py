from pathlib import Path
import sys
p=Path(sys.argv[1]).read_text()
d=Path(sys.argv[2]);d.mkdir(parents=True,exist_ok=True)
def one(s,a,b):
    assert s.count(a)==1,(s.count(a),a)
    return s.replace(a,b,1)
def scope(s,a,b,f):
    start=s.index(a);end=s.index(b,start+len(a))
    return s[:start]+f(s[start:end])+s[end:]

def sized(s):
    pair="""		for _, p := range rec.Pieces {
			own = append(own, chunkRef{SHA256: hex.EncodeToString(p.SHA[:]), Length: p.Len})
		}"""
    pair2="""		own = make([]chunkRef, len(rec.Pieces))
		for i, p := range rec.Pieces {
			own[i] = chunkRef{SHA256: hex.EncodeToString(p.SHA[:]), Length: p.Len}
		}"""
    return scope(s,"func (a *authReachCtx) mark(","// observe reports",lambda s:one(s,pair,pair2))

def binary_refs(s,exact=False):
    def graph(z):
        old="""func (a *authReachCtx) mark(sha [32]byte, want func([]chunkRef), path map[[32]byte]bool, depth int) (int, error) {
	if a.faulty"""
        new="""func (a *authReachCtx) mark(sha [32]byte, want func([]chunkRef), path map[[32]byte]bool, depth int) (int, error) {
	return a.markPieces(sha, want, nil, path, depth)
}

func (a *authReachCtx) markPieces(sha [32]byte, want func([]chunkRef), wantPieces func([]authPiece), path map[[32]byte]bool, depth int) (int, error) {
	if a.faulty"""
        z=one(z,old,new)
        o="""	var own []chunkRef
	switch rec.Form {
	case authFormPin, authFormDelta:
		for _, p := range rec.Pieces {
			own = append(own, chunkRef{SHA256: hex.EncodeToString(p.SHA[:]), Length: p.Len})
		}"""
        size="""
			own = make([]chunkRef, len(rec.Pieces))
			for i, p := range rec.Pieces {
				own[i] = chunkRef{SHA256: hex.EncodeToString(p.SHA[:]), Length: p.Len}
			}""" if exact else """
			for _, p := range rec.Pieces {
				own = append(own, chunkRef{SHA256: hex.EncodeToString(p.SHA[:]), Length: p.Len})
			}"""
        n="""	var own []chunkRef
	var ownPieces []authPiece
	switch rec.Form {
	case authFormPin, authFormDelta:
		if wantPieces != nil {
			ownPieces = rec.Pieces
		} else {"""+size+"""
		}"""
        z=one(z,o,n)
        z=one(z,"a.mark(b.SHA, want, path, depth+1)","a.markPieces(b.SHA, want, wantPieces, path, depth+1)")
        z=one(z,"\tif len(own) > 0 {\n\t\twant(own)\n\t}","""	if len(ownPieces) > 0 {
		wantPieces(ownPieces)
	} else if len(own) > 0 {
		want(own)
	}""")
        prior="""func (a *authReachCtx) observe(man manifestV1, want func([]chunkRef)) (handled bool) {
	if !a.s.authMay()"""
        after="""func (a *authReachCtx) observe(man manifestV1, want func([]chunkRef)) (handled bool) {
	return a.observePieces(man, want, nil)
}

func (a *authReachCtx) observePieces(man manifestV1, want func([]chunkRef), wantPieces func([]authPiece)) (handled bool) {
	if !a.s.authMay()"""
        z=one(z,prior,after)
        return one(z,"a.mark(sha, want, map[[32]byte]bool{}, 1)","a.markPieces(sha, want, wantPieces, map[[32]byte]bool{}, 1)")
    s=scope(s,"func (a *authReachCtx) mark(","// finish records body files",graph)
    s=one(s,"\tmergeSteps := func(lo, hi int) {","""	// Without a root observer the digest table accepts authority's existing
	// binary SHA directly. An observer still receives the exact ordered refs.
	var wantAuthPieces func([]authPiece)
	if obs == nil {
		wantAuthPieces = func(pieces []authPiece) {
			for _, p := range pieces {
				tbl.put(p.SHA, p.Len)
			}
		}
	}
	mergeSteps := func(lo, hi int) {""")
    return one(s,"""				if !actx.observe(manifestV1{ObjectSHA256: v.objSHA, TotalLength: v.total}, func(chunks []chunkRef) {
					want(st.scope, st.bucket, st.key, nil, chunks, false)
				}) {""","""				if !actx.observePieces(manifestV1{ObjectSHA256: v.objSHA, TotalLength: v.total}, func(chunks []chunkRef) {
					want(st.scope, st.bucket, st.key, nil, chunks, false)
				}, wantAuthPieces) {""")

def presize(s):
    def mod(z):
        a="""	a := &authReachCtx{s: s, res: res, files: map[[32]byte]bool{}, recs: map[[32]byte]*authRecord{}, visited: map[[32]byte]bool{}, faulty: map[[32]byte]bool{}, live: map[[32]byte]bool{}, depth: map[[32]byte]int{}}"""
        b="""	a := &authReachCtx{s: s, res: res}"""
        z=one(z,a,b)
        return one(z,"\t\tfor _, f := range list {","""		a.files = make(map[[32]byte]bool, len(list))
		for _, f := range list {""")
    s=scope(s,"func (s *Store) newAuthReachCtx","// load returns a record",mod)
    s=scope(s,"func (a *authReachCtx) load(","func (a *authReachCtx) fault",lambda s:one(s,"\t\ta.recs[sha] = r","""		if a.recs == nil {
			a.recs = make(map[[32]byte]*authRecord)
		}
		a.recs[sha] = r"""))
    s=scope(s,"func (a *authReachCtx) fault(","// mark adds",lambda s:one(s,"\ta.faulty[sha] = true","""	if a.faulty == nil {
		a.faulty = make(map[[32]byte]bool)
	}
	a.faulty[sha] = true"""))
    return scope(s,"func (a *authReachCtx) mark(","// observe reports",lambda s:one(s,"\ta.visited[sha] = true","""	if a.visited == nil {
		a.visited = make(map[[32]byte]bool)
		a.live = make(map[[32]byte]bool)
		a.depth = make(map[[32]byte]int)
	}
	a.visited[sha] = true"""))

def sorted_files(s):
    def files(z):
        z=one(z,"files   map[[32]byte]bool", "files   [][32]byte")
        z=one(z,", files: map[[32]byte]bool{}", "")
        return one(z,"""		for _, f := range list {
			a.files[f] = true
		}""","""		// authFiles already returns sorted digests; preserve that order.
		a.files = slices.Compact(list)""")
    s=scope(s,"type authReachCtx struct","// load returns a record",files)
    s=scope(s,"func (a *authReachCtx) observe(","// finish records body files",lambda z:one(z,"if !a.files[sha] {","if _, ok := slices.BinarySearchFunc(a.files, sha, func(a,b [32]byte)int{return bytes.Compare(a[:],b[:])}); !ok {"))
    return scope(s,"func (a *authReachCtx) finish(","// verifyBodiesDeep",lambda z:one(z,"files := slices.SortedFunc(maps.Keys(a.files), func(x, y [32]byte) int { return bytes.Compare(x[:], y[:]) })","files := a.files"))

def small_state(s):
    def edit(z):
        z=one(z,"\tlive    map[[32]byte]bool\n\tdepth   map[[32]byte]int\n","")
        z=one(z,", live: map[[32]byte]bool{}, depth: map[[32]byte]int{}","")
        z=one(z,"return a.depth[sha], nil","return int(a.recs[sha].Depth), nil")
        z=one(z,"\ta.live[sha] = true\n\ta.depth[sha] = int(rec.Depth)\n","")
        return one(z,"case a.live[f]:","case a.visited[f]:")
    return scope(s,"type authReachCtx struct","// verifyBodiesDeep",edit)

def ancestry(s):
    def edit(z):
        old="""func (a *authReachCtx) mark(sha [32]byte, want func([]chunkRef), path map[[32]byte]bool, depth int) (int, error) {
	if a.faulty"""
        new="""func (a *authReachCtx) mark(sha [32]byte, want func([]chunkRef), path map[[32]byte]bool, depth int) (int, error) {
	return a.markPath(sha,want,path,nil,depth)
}

func (a *authReachCtx) markPath(sha [32]byte,want func([]chunkRef), path map[[32]byte]bool, stack *[authHardDepth+1][32]byte, depth int)(int,error){
	if a.faulty"""
        z=one(z,old,new)
        z=one(z,"\tif path[sha] {","""	cycle := path[sha]
	if stack != nil {
		for i := 0; i<min(len(stack),depth-1); i++ {
			if stack[i] == sha {
				cycle = true
				break
			}
		}
	}
	if cycle {""")
        z=one(z,"""	path[sha] = true
	defer delete(path, sha)""","""	if stack != nil {
		stack[depth-1] = sha
	} else {
		path[sha] = true
		defer delete(path, sha)
	}""")
        z=one(z,"a.mark(b.SHA, want, path, depth+1)","a.markPath(b.SHA,want,path,stack,depth+1)")
        return one(z,"if _, err := a.mark(sha, want, map[[32]byte]bool{}, 1); err != nil {","var stack [authHardDepth+1][32]byte\n\tif _, err := a.markPath(sha,want,nil,&stack,1); err != nil {")
    return scope(s,"func (a *authReachCtx) mark(","// finish records body files",edit)

def verify_buffer(s):
    def edit(z):
        z=one(z,"\tfor _, hx := range rr.AuthLive {","""	// The proof loop is sequential; readers never own its destination buffer.
	var buf []byte
	for _, hx := range rr.AuthLive {""")
        return one(z,"\t\t\tbuf := make([]byte, authReadPiece)","""			if buf == nil {
				buf = make([]byte, authReadPiece)
			}""")
    return scope(s,"func (s *Store) verifyBodiesDeep(","// ---- admission, migration and reversion",edit)

modes={"stock":p,"exact":sized(p),"binary":binary_refs(p),"combined":binary_refs(p,True),"lazy":presize(p),"sorted":sorted_files(p),"binary-sorted":sorted_files(binary_refs(p,True)),
 "small-state":small_state(p),"ancestry":ancestry(p),"binary-state":small_state(binary_refs(p,True)),
 "verify-buf":verify_buffer(p),"reference":verify_buffer(small_state(binary_refs(p,True)))}
for m in (sys.argv[3:] or modes):
    o=d/m;o.mkdir(exist_ok=True)
    (o/'zeros3.go').write_text(modes[m])
