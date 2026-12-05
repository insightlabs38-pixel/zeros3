#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
m=set(sys.argv[3:])
def once(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)

if 'dirty' in m:
    once('''	for i := range g.nodes {
		e.dirty, e.queued[i] = append(e.dirty, int32(i)), true
	}
	return e
''','''	e.dirty = make([]int32, n)
	for i := range e.dirty {
		e.dirty[i], e.queued[i] = int32(i), true
	}
	return e
''')

if 'shadow' in m:
    once('e.surv = newRGEvalLive(g, sel, g.survivorMask())',
         'e.surv = newRGEvalState(g, sel, g.survivorMask(), true)')
    once('sv = newRGEvalLive(g, e.sel, mask)',
         'sv = newRGEvalState(g, e.sel, mask, true)')
    once('''func newRGEvalLive(g *rgGraph, sel []int32, live []bool) *rgEval {
	n := len(g.nodes)
	e := &rgEval{g: g, sel: make([]int32, n), req: make([]int32, n), ref: slices.Clone(g.ext), users: make([][]int32, n), live: live,
		metaOf: make([]int64, n), wrOf: make([]int64, n), rc: make([]float64, n), rcOK: make([]bool, n), wh: make([]float64, n), queued: make([]bool, n), dep: make([]int8, n), depOK: make([]bool, n), tmp: newRGTouch()}
''','''func newRGEvalLive(g *rgGraph, sel []int32, live []bool) *rgEval {
	return newRGEvalState(g, sel, live, false)
}

// Byte-only states are updated via setRaw and only their storage accounting is
// observed. They never walk reads, depths, or the invalidation queue.
func newRGEvalState(g *rgGraph, sel []int32, live []bool, accountingOnly bool) *rgEval {
	n := len(g.nodes)
	e := &rgEval{g: g, sel: make([]int32, n), req: make([]int32, n), ref: slices.Clone(g.ext), users: make([][]int32, n), live: live,
		metaOf: make([]int64, n), wrOf: make([]int64, n)}
	if !accountingOnly {
		e.rc, e.wh = make([]float64, n), make([]float64, n)
		e.rcOK, e.queued, e.depOK = make([]bool, n), make([]bool, n), make([]bool, n)
		e.dep, e.tmp = make([]int8, n), newRGTouch()
	}
''')
    a=s.index('func newRGEvalState(');b=s.index('func (e *rgEval) opt(',a)
    z=s[a:b]
    if 'dirty' in m:
        key='''	e.dirty = make([]int32, n)
	for i := range e.dirty {
		e.dirty[i], e.queued[i] = int32(i), true
	}'''
    else:
        key='''	for i := range g.nodes {
		e.dirty, e.queued[i] = append(e.dirty, int32(i)), true
	}'''
    assert z.count(key)==1
    z=z.replace(key,'	if !accountingOnly {\n'+'\n'.join('\t'+x for x in key.splitlines())+'\n\t}')
    if 'edges' in m:
        old=', users: make([][]int32, n), live: live'
        assert z.count(old)==1
        z=z.replace(old,', live: live')
        z=z.replace('if !accountingOnly {\n\t\te.rc,','if !accountingOnly {\n\t\te.users = make([][]int32,n)\n\t\te.rc,',1)
    s=s[:a]+z+s[b:]
    if 'edges' in m:
        once('''			e.users[b] = slices.DeleteFunc(e.users[b], func(u int32) bool { return u == v })''',
             '''			if e.users != nil {
				e.users[b] = slices.DeleteFunc(e.users[b], func(u int32) bool { return u == v })
			}''')
        once('''			e.users[b] = append(e.users[b], v)''',
             '''			if e.users != nil {
				e.users[b] = append(e.users[b], v)
			}''')

if 'stack' in m or 'seenmap' in m or 'epoch' in m:
    if 'stack' in m:
        once('''func (e *rgEval) invalidate(v int32) {
	stack := []int32{v}
	seen := map[int32]bool{}''','''func (e *rgEval) invalidate(v int32) {
	var small [32]int32
	stack := append(small[:0], v)
	seen := map[int32]bool{}''')
    if 'seenmap' in m:
        once('''	users                    [][]int32
	metaOf''','''	users                    [][]int32
	invalidateSeen           map[int32]bool
	metaOf''')
        a=s.index('func (e *rgEval) invalidate(');b=s.index('func (e *rgEval) weight(',a)
        z=s[a:b].replace('	seen := map[int32]bool{}','''	if e.invalidateSeen == nil {
		e.invalidateSeen = make(map[int32]bool)
	}
	seen := e.invalidateSeen''')
        z=z.replace('''	}
}

''','''	}
	if len(seen) > 4096 {
		e.invalidateSeen = nil
	} else {
		clear(seen)
	}
}

''')
        s=s[:a]+z+s[b:]
    if 'epoch' in m:
        assert 'seenmap' not in m
        once('''	users                    [][]int32
	metaOf''','''	users                    [][]int32
	invalidationTags         []uint32
	invalidationEpoch        uint32
	metaOf''')
        a=s.index('func (e *rgEval) invalidate(');b=s.index('func (e *rgEval) weight(',a)
        z=s[a:b].replace('	seen := map[int32]bool{}','''	if e.invalidationTags == nil {
		e.invalidationTags = make([]uint32, len(e.sel))
	}
	e.invalidationEpoch++
	if e.invalidationEpoch == 0 {
		clear(e.invalidationTags)
		e.invalidationEpoch = 1
	}
	epoch := e.invalidationEpoch''')
        assert z.count('if seen[x] {')==1
        z=z.replace('if seen[x] {','if e.invalidationTags[x] == epoch {').replace('seen[x] = true','e.invalidationTags[x] = epoch')
        s=s[:a]+z+s[b:]

if 'lazy' in m:
    assert 'epoch' not in m and 'seenmap' not in m
    once('''	users                    [][]int32
	metaOf''','''	users                    [][]int32
	invalidationTags         []uint32
	invalidationEpoch        uint32
	metaOf''')
    a=s.index('func (e *rgEval) invalidate(');b=s.index('func (e *rgEval) weight(',a)
    z=s[a:b].replace('\tseen := map[int32]bool{}','''	var first [16]int32
	n := 0
	var epoch uint32
	if e.invalidationTags != nil {
		e.invalidationEpoch++
		if e.invalidationEpoch == 0 {
			clear(e.invalidationTags)
			e.invalidationEpoch = 1
		}
		epoch = e.invalidationEpoch
	}''')
    z=z.replace('''		if seen[x] {
			continue
		}
		seen[x] = true''','''		if epoch == 0 {
			if slices.Contains(first[:n], x) {
				continue
			}
			if n < len(first) {
				first[n] = x
				n++
			} else {
				e.invalidationTags = make([]uint32, len(e.sel))
				e.invalidationEpoch, epoch = 1, 1
				for _, y := range first {
					e.invalidationTags[y] = epoch
				}
				e.invalidationTags[x] = epoch
			}
		} else {
			if e.invalidationTags[x] == epoch {
				continue
			}
			e.invalidationTags[x] = epoch
		}''')
    s=s[:a]+z+s[b:]

if 'reuse' in m:
    assert 'stack' not in m
    once('''	users                    [][]int32
''','''	users                    [][]int32
	invalidationStack        []int32
''')
    a=s.index('func (e *rgEval) invalidate(');b=s.index('func (e *rgEval) weight(',a)
    z=s[a:b].replace('stack := []int32{v}','stack := append(e.invalidationStack[:0], v)')
    end='''	}
}

'''
    assert z.endswith(end)
    z=z[:-len(end)]+'''	}
	if cap(stack) <= 16384 {
		e.invalidationStack = stack[:0]
	} else {
		e.invalidationStack = nil
	}
}

'''
    s=s[:a]+z+s[b:]

if 'probe' in m:
    once('''func rgProbes(size int64) [][2]int64 {
	var out [][2]int64''','''func rgProbes(size int64) [][2]int64 {
	x:=rgProbeArray(size)
	return x[:]
}

func rgProbeArray(size int64) [12][2]int64 {
	var out [12][2]int64
	i := 0''')
    once('''		out = append(out, [2]int64{off, off + l})''','''		out[i] = [2]int64{off, off + l}
		i++''')
    once('for k, p := range rgProbes(nd.size) {','for k, p := range rgProbeArray(nd.size) {')
    once('ps := rgProbes(nd.size)','ps := rgProbeArray(nd.size)')

if 'whole' in m:
    once('''	t := newRGTouch()
	t.whole = true
	g.touch(e, v, 0, nd.size, t, 0)''','''	// The sparse model also uses this evaluation-private scratch. Reset on
	// entry and drop its backing maps after a large whole-object traversal.
	t := e.tmp
	if t.m == nil || t.own == nil || t.replay == nil || t.dicts == nil {
		t = newRGTouch()
	} else {
		t.reset()
	}
	t.whole, t.structuredRange = true, false
	g.touch(e, v, 0, nd.size, t, 0)''')
    once('''	return g.model.Fixed + float64(recs)*g.model.WRec + float64(dec)*g.model.WByte + float64(nd.size)*g.model.WCopy*float64(max(e.depth(v), 0)) + *t.replay''',
         '''	replay := *t.replay
	if len(t.m) > 256 || len(t.dicts) > 128 {
		e.tmp = newRGTouch()
	}
	return g.model.Fixed + float64(recs)*g.model.WRec + float64(dec)*g.model.WByte + float64(nd.size)*g.model.WCopy*float64(max(e.depth(v), 0)) + replay''')

if 'wholebound' in m:
    assert 'whole' not in m
    once('''	t := newRGTouch()
	t.whole = true
	g.touch(e, v, 0, nd.size, t, 0)''','''	// Small whole reads can reuse the evaluation's sparse scratch. Larger
	// objects keep the original transient-map lifetime on this path.
	t := e.tmp
	reuse := nd.size <= 2<<20 && t.m != nil && t.own != nil && t.replay != nil && t.dicts != nil
	if reuse {
		t.reset()
	} else {
		t = newRGTouch()
	}
	t.whole, t.structuredRange = true, false
	g.touch(e, v, 0, nd.size, t, 0)''')
    once('''	return g.model.Fixed + float64(recs)*g.model.WRec + float64(dec)*g.model.WByte + float64(nd.size)*g.model.WCopy*float64(max(e.depth(v), 0)) + *t.replay''',
         '''	replay := *t.replay
	if reuse && (len(t.m) > 256 || len(t.dicts) > 128) {
		e.tmp = newRGTouch()
	}
	return g.model.Fixed + float64(recs)*g.model.WRec + float64(dec)*g.model.WByte + float64(nd.size)*g.model.WCopy*float64(max(e.depth(v), 0)) + replay''')

if 'layout' in m:
    once('	layoutOrder []int32','''	layoutOrder []int32
	layoutRank []int32''')
    once('	layoutBytes, layoutWrite int64','''	layoutBytes, layoutWrite int64
	layoutBits []uint64
	layoutActive int
	layoutScratch []int32''')
    once('''	slices.SortFunc(g.layoutOrder, func(a, b int32) int { return bytes.Compare(g.csha[a][:], g.csha[b][:]) })''','''	slices.SortFunc(g.layoutOrder, func(a, b int32) int { return bytes.Compare(g.csha[a][:], g.csha[b][:]) })
	g.buildLayoutRank()''')
    init = '''	if g.pol.JointPlacement && len(g.layoutRank) != 0 && len(g.layoutRank) == len(e.ref) {
		e.layoutBits = make([]uint64,(len(g.layoutOrder)+63)/64)
	}
'''
    if 'shadow' in m:
        init = init.replace('if g.pol.JointPlacement', 'if !accountingOnly && g.pol.JointPlacement')
    a=s.index('func newRGEvalState(' if 'shadow' in m else 'func newRGEvalLive(')
    b=s.index('func (e *rgEval) opt(',a)
    z=s[a:b]
    z=z.replace('''	for c, r := range e.ref {
		if r > 0 {''',init+'''	for c, r := range e.ref {
		if r != 0 && e.layoutBits != nil {
			e.setLayoutBit(int32(c), true)
		}
		if r > 0 {''')
    s=s[:a]+z+s[b:]
    a=s.index('func (e *rgEval) addComps(')
    b=s.index('// require changes',a)
    z=s[a:b]
    needle='	for _, c := range o.comps {'
    z=z.replace(needle,needle+'\n\t\twas := e.ref[c] != 0')
    z=z.replace('''		}
	}
}

''','''		}
		if e.layoutBits != nil && was != (e.ref[c] != 0) {
			e.setLayoutBit(c, !was)
		}
	}
}

// buildLayoutRank is shared across all projections for a frozen graph. Small
// graphs keep the simple complete scan.
func (g *rgGraph) buildLayoutRank() {
	g.layoutRank = nil
	if len(g.layoutOrder) < 8192 {
		return
	}
	g.layoutRank = make([]int32, len(g.layoutOrder))
	for i,c:=range g.layoutOrder {
		g.layoutRank[c]=int32(i)
	}
}

func(e *rgEval) setLayoutBit(c int32, set bool) {
	idx:=e.g.layoutRank[c]
	b:=uint64(1)<<uint(idx%64)
	if set {
		e.layoutBits[idx/64] |= b
		e.layoutActive++
	}else{
		e.layoutBits[idx/64] &^= b
		e.layoutActive--
	}
}

''')
    s=s[:a]+z+s[b:]
    once('''	for _, c := range g.layoutOrder {
		if e.ref[c] == 0 {''','''	order:=g.layoutOrder
	if e.layoutBits != nil && e.layoutActive < len(order)/4 {
		active:=e.layoutScratch[:0]
		for i,word:=range e.layoutBits {
			for word!=0 {
				ord:=i*64+bits.TrailingZeros64(word)
				active=append(active,g.layoutOrder[ord])
				word &= word-1
			}
		}
		e.layoutScratch,order=active,active
	}
	for _, c := range order {
		if e.ref[c] == 0 {''')

if 'wholegate' in m:
    once('''			// DF24: the same closure was priced by an earlier pass
			e.rc[v], e.wh[v] = c.sparse, c.whole''','''			// DF24: the same closure was priced by an earlier pass. As on an
			// in-pass hit, an inactive whole model contributes no whole cost.
			e.rc[v], e.wh[v] = c.sparse, 0
			if whole {
				e.wh[v] = c.whole
			}''')
Path(sys.argv[2]).write_text(s)
