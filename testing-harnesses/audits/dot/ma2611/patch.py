from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def once(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
once('''	frameCap int
	st       authReadStats''','''	frameCap int
	// Proof frame retention is budgeted across all bodies in this
	// context; nil preserves the planner and served-read policies.
	proofFrames *authProofFrameBudget
	st       authReadStats''')
once('''// authReadStats counts the reconstruction work''','''type authProofFrameBudget struct {
	mu sync.Mutex
	limit, used int64
}

func proofFrameLimit(rec *authRecord) int64 {
	if len(rec.Bases) == 0 {
		return 0
	}
	return min(authProofFrames*authSegmentSize, rec.Size)
}

// authReadStats counts the reconstruction work''')
a=s.index('func (d *authDeltaBody) retainFrame');b=s.index('// prefetchFrames decodes',a)
old=s[a:b]
new='''func (d *authDeltaBody) retainFrame(i int, ops []xdOp) {
	f := d.hdr.frames[i]
	n := xdFrameBytes(f, ops)
	g := d.c.proofFrames
	if g != nil {
		if n > g.limit {
			return // decoded for the caller only; cannot retain this frame
		}
		g.mu.Lock()
		defer g.mu.Unlock()
	}
	// In addition to the existing per-body count/serve limits, a
	// deep proof charges all of its bodies against one byte budget.
	// Evict only from this body so another body never has its cache
	// changed from the side while it is being read.
	for len(d.order) > 0 && (d.c.frameCap > 0 && len(d.order) >= d.c.frameCap ||
		d.c.frameCap == 0 && len(d.order) >= 16 && d.held+n > authServedFrameBytes ||
		g != nil && g.used + n > g.limit) {
		old := d.order[0]
		freed := xdFrameBytes(d.hdr.frames[old], d.frames[old])
		d.held -= freed
		if g != nil {
			g.used -= freed
		}
		delete(d.frames, old)
		d.order = d.order[1:]
	}
	if g != nil {
		if g.used + n > g.limit {
			return
		}
		g.used += n
	}
	d.frames[i] = ops
	d.order = append(d.order, i)
	d.held += n
}

'''
s=s[:a]+new+s[b:]
a=s.index('func (s *Store) verifyBodiesDeep(');b=s.index('// verifyBodyGateHook',a)
t=s[a:b]
old='''			ctx.pieceCap = authScanPieceBytes'''
assert t.count(old)==1
t=t.replace(old,old+'\n\t\t\tif limit := proofFrameLimit(rec); limit > 0 {\n\t\t\t\tctx.proofFrames = &authProofFrameBudget{limit: limit}\n\t\t\t}')
old='''	if len(rec.Bases) > 0 {
		n += min(authProofFrames*authSegmentSize, rec.Size)
	}'''
assert t.count(old)==1
s=s[:a]+t.replace(old,'\tn += proofFrameLimit(rec)')+s[b:]
Path(sys.argv[2]).write_text(s)
