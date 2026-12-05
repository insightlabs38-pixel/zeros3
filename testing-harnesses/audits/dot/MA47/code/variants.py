from pathlib import Path
import sys
src=Path(sys.argv[1]).read_text()
out=Path(sys.argv[2]);out.mkdir(parents=True,exist_ok=True)
def one(p,o,n):
    assert p.count(o)==1,(p.count(o),o[:120])
    return p.replace(o,n,1)
def edit(p,start,end,f):
    a=p.index(start);b=p.index(end,a+len(start))
    return p[:a]+f(p[a:b])+p[b:]

def fit(p):
    return edit(p,"func (a *authSketch) add(","func authFeatures(",lambda s:one(s,"""	out = append(out, 0)
	copy(out[j+1:], out[j:])
	out[j] = v
	a.out = out[:min(len(out), a.k)]""","""	if len(out) < a.k {
		out = append(out, 0)
	}
	copy(out[j+1:], out[j:])
	out[j] = v
	a.out = out"""))

def single(p):
    def use(s):
        s=one(s,"\tn := len(b) - xdWindow + 1","""	n := len(b) - xdWindow + 1
	if n <= slice {
		return authSketchRange(b, 0, n, k).out
	}""")
        x=s.index("\t\t\tsk := authSketch{k: k}")
        y=s.index("\n\t\t}()",x)
        s=s[:x]+"\t\t\tsks[p] = authSketchRange(b, a, e, k)"+s[y:]
        return s+"""// authSketchRange scans a validated contiguous range of window starts.
func authSketchRange(b []byte, a, e, k int) authSketch {
	sk := authSketch{k: k}
	h := xdWindowHash(b[a:])
	for i := a; ; i++ {
		sk.add(xdMix(h))
		if i+1 >= e {
			break
		}
		h = (h-(uint64(b[i])+1)*xdPow)*xdP + uint64(b[i+xdWindow]) + 1
	}
	return sk
}

"""
    return edit(p,"func authFeatures(","// authSketchAt is authFeatures",use)

def contiguous(p):
    def use(s):
        o="""		for _, c := range buf[:m] {
			if n >= xdWindow {
				h = (h-(uint64(ring[n%xdWindow])+1)*xdPow)*xdP + uint64(c) + 1
			} else {
				h = h*xdP + uint64(c) + 1
			}
			ring[n%xdWindow] = c
			n++
			if n >= xdWindow {
				sk.add(xdMix(h))
			}
		}"""
        n="""		head := min(xdWindow, m)
		for _, c := range buf[:head] {
			if n >= xdWindow {
				h = (h-(uint64(ring[n%xdWindow])+1)*xdPow)*xdP + uint64(c) + 1
			} else {
				h = h*xdP + uint64(c) + 1
			}
			ring[n%xdWindow] = c
			n++
			if n >= xdWindow {
				sk.add(xdMix(h))
			}
		}
		// Windows after the head are wholly inside this read buffer.
		// Only the final ring state is required for the next read.
		if m > head {
			for i, c := range buf[head:m] {
				h = (h-(uint64(buf[i])+1)*xdPow)*xdP + uint64(c) + 1
				sk.add(xdMix(h))
			}
			n += m-head
			for i, c := range buf[m-xdWindow:m] {
				ring[(n-xdWindow+i)%xdWindow] = c
			}
		}"""
        return one(s,o,n)
    return edit(p,"func authSketchAt(","// authSrcCalls",use)

def units(p):
    def use(s):
        x=s.index("\tvar units []int64")
        y=s.index("\n\tif end > start {",x)
        return s[:x]+"""	var ends []int
	start, end := 0, 0
	unit := func(n int64) {
		if fill := int64(end - start); fill > 0 && (fill+n > xdPieceSize || fill >= authAlignFill) {
			ends, start = append(ends, end), end
		}
		for end += int(n); end-start >= xdPieceSize; start += xdPieceSize {
			ends = append(ends, start+xdPieceSize)
		}
	}
	if h, more, err := xdParseHeader(blob); err == nil && !more && h.total == int64(len(blob)) {
		unit(h.hdrLen)
		for _, f := range h.frames {
			unit(f.plen)
		}
	} else {
		unit(int64(len(blob)))
	}"""+s[y:]
    return edit(p,"func authPieceEnds(","// authWritePieces durably",use)

def reserve_pieces(p):
    return edit(p,"func (s *Store) authWritePieces(","func chunkPieces(",lambda s:one(s,"""	var ps []authPiece
	off := 0
	for _, end := range authPieceEnds(blob) {""","""	var ps []authPiece
	off := 0
	ends := authPieceEnds(blob)
	for _, end := range ends {""").replace("""		ps = append(ps, authPiece{sum, int64(end - off)})""","""		if ps == nil {
			ps = make([]authPiece, 0, len(ends))
		}
		ps = append(ps, authPiece{sum, int64(end - off)})"""))

def buffers(p, proof_block=True, probe_reuse=True):
    def use(s):
        if proof_block:
            s=one(s,"buf := make([]byte, authReadPiece)","buf := make([]byte, min(authReadPiece, max(0, body.Size())))")
        if probe_reuse:
            s=one(s,"\t\tvar tot int64","\t\tvar tot int64\n\t\tprobeBuf := make([]byte, min(4096, max(0, rec.Size)))")
            s=one(s,"p4 := make([]byte, min(4096, rec.Size-off))","p4 := probeBuf[:min(4096, rec.Size-off)]")
        return s
    return edit(p,"func (s *Store) authProveWithOutput(","// authReadRatio is",use)

def migration_sort(p):
    def change(s):
        o="""	sort.Slice(m.order, func(i, j int) bool {
		a, b := m.order[i], m.order[j]
		c := cmp.Or(a.t.Compare(b.t), bytes.Compare(a.sha[:], b.sha[:]))
		if pol.Order == "newest" {
			return c > 0
		}
		return c < 0
	})"""
        s=one(s,o,'\tauthOrderMigration(m.order, pol.Order == "newest")')
        return s+"""// authOrderMigration sorts by the selected timestamp+exact-digest order.
func authOrderMigration(order []*authObj, newest bool) {
	slices.SortFunc(order, func(a,b *authObj) int {
		c := a.t.Compare(b.t)
		if c == 0 {
			c = bytes.Compare(a.sha[:], b.sha[:])
		}
		if newest {
			return -c
		}
		return c
	})
}

"""
    return edit(p,"func (s *Store) AuthorityMigrateContext(","// authRepAbandonMin",change)

def exactsketch(p):
    return contiguous(single(fit(p)))
modes={"stock":src,"fit":fit(src),"single":single(src),"contiguous":contiguous(src),"units":units(src),
       "reserve":reserve_pieces(src),"proof":buffers(src),"proof-main":buffers(src,True,False),"proof-probe":buffers(src,False,True),"sketch":exactsketch(src),"sort":migration_sort(src),"reference":migration_sort(buffers(reserve_pieces(units(exactsketch(src)))))}
args=sys.argv[3:] or list(modes)
if args[0]=="compose":
    result=src
    edits={"fit":fit,"single":single,"contiguous":contiguous,"units":units,"reserve":reserve_pieces,
           "proof":buffers,"proof-main":lambda p:buffers(p,True,False),
           "proof-probe":lambda p:buffers(p,False,True),"sort":migration_sort}
    for m in args[1:]:
        result=edits[m](result)
    (out/"zeros3.go").write_text(result)
else:
    for m in args:
        d=out/m;d.mkdir(exist_ok=True)
        (d/"zeros3.go").write_text(modes[m])
