package main

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
)

func (g *rgGraph) ma401RefApply(ctx context.Context, e *rgEval, rep *OptimizeReport) error {
	g.readMemo = rgReadMemo{} // publication can materialize options the cached closures read
	s := g.s
	files, err := s.authFiles()
	if err != nil {
		return err
	}
	deps := map[[32]byte]map[[32]byte]bool{}
	recs := map[[32]byte]*authRecord{}
	link := func(r *authRecord, d bool) {
		for _, b := range r.Bases {
			if deps[b.SHA] == nil {
				deps[b.SHA] = map[[32]byte]bool{}
			}
			if d {
				deps[b.SHA][r.SHA] = true
			} else {
				delete(deps[b.SHA], r.SHA)
			}
		}
	}
	for _, f := range files {
		r, err := s.authLoad(f)
		if err != nil {
			return err
		}
		if r != nil {
			recs[f] = r
			link(r, true)
		}
	}
	var changed []int32
	isChanged := map[int32]bool{}
	for i, nd := range g.nodes {
		if e.sel[i] != nd.curOpt && (e.req[i] > 0 || nd.live) {
			changed = append(changed, int32(i))
			isChanged[int32(i)] = true
		}
	}
	slices.SortFunc(changed, func(a, b int32) int {
		return cmp.Or(cmp.Compare(e.depth(a), e.depth(b)), bytes.Compare(g.nodes[a].sha[:], g.nodes[b].sha[:]))
	})
	state := map[int32]string{}
	reportStatus := rgStatusSetter394(rep.Changes)
	setStatus := func(v int32, st string) {
		state[v] = st
		reportStatus(g.nodes[v].sha, st)
	}
	publish := func(r *authRecord) error {
		if err := s.authPublish(r); err != nil {
			return err
		}
		if old := recs[r.SHA]; old != nil {
			link(old, false)
		}
		recs[r.SHA] = r
		link(r, true)
		return nil
	}
	gen := func(sha [32]byte) uint64 {
		if r := recs[sha]; r != nil {
			return r.Gen + 1
		}
		return 1
	}
	matCDC := func(nd *rgNode) error {
		if nd.canon != nil {
			return g.canonMaterialize(nd)
		}
		return s.materializeCDC(nd.obj.man)
	}
	pinOf := func(nd *rgNode) error {
		if nd.obj == nil {
			return fmt.Errorf("optimize: %x has no manifest to pin", nd.sha[:6])
		}
		if err := matCDC(nd); err != nil {
			return err
		}
		ps, err := chunkPieces(nd.obj.man)
		if err != nil {
			return err
		}
		return publish(&authRecord{SHA: nd.sha, Size: nd.size, Gen: gen(nd.sha), Form: authFormPin, Pieces: ps})
	}
	finalDepth := func(v int32) int {
		if o := e.opt(v); o.kind == rgDelta || o.kind == rgRep && len(o.bases) > 0 {
			return e.depth(v)
		}
		return 0
	}
	// blocker returns the changed dependent that must move first (or -1), and whether (a) holds.
	ready := func(v int32) (int32, bool) {
		nd, o, d := g.nodes[v], e.opt(v), finalDepth(v)
		for _, b := range o.bases {
			br := recs[g.nodes[b].sha]
			if br != nil && int(br.Depth) >= d || br == nil && isChanged[b] && state[b] == "" {
				return -1, false
			}
		}
		for u := range deps[nd.sha] {
			if ur := recs[u]; ur != nil && int(ur.Depth) <= d && d > 0 {
				if ui, ok := g.idx[u]; ok && isChanged[ui] && state[ui] == "" {
					return ui, true
				}
				return -2, true
			}
		}
		return -1, true
	}
	run := func(v int32) error {
		nd, o := g.nodes[v], e.opt(v)
		fail := func(why error) error {
			setStatus(v, "failed: "+why.Error())
			rep.Failed++
			return nil
		}
		for _, b := range o.bases {
			if recs[g.nodes[b].sha] == nil {
				if g.nodes[b].obj == nil {
					return fail(fmt.Errorf("base %x has no record", g.nodes[b].sha[:6]))
				}
				if g.nodes[b].canon != nil { // a canonical stream kept as CDC: its chunks first
					if err := g.canonMaterialize(g.nodes[b]); err != nil {
						return err
					}
				}
				if err := s.authEnsurePin(g.nodes[b].obj); err != nil {
					return err
				}
				r, err := s.authLoad(g.nodes[b].sha)
				if err != nil {
					return err
				}
				recs[r.SHA] = r
			}
		}
		var rec *authRecord
		switch o.kind {
		case rgCDC:
			if recs[nd.sha] == nil {
				setStatus(v, "done")
				return nil
			}
			if err := matCDC(nd); err != nil {
				return err
			}
			if recs[nd.sha].Form == authFormPin {
				setStatus(v, "done")
				return nil
			}
			ps, err := chunkPieces(nd.obj.man)
			if err != nil {
				return err
			}
			rec = &authRecord{SHA: nd.sha, Size: nd.size, Gen: gen(nd.sha), Form: authFormPin, Pieces: ps}
		case rgDelta:
			g.ma401RefPrep(ctx, e, changed, v, state)
			ps, err := g.encodeFor(ctx, nd, o, rep)
			if err != nil {
				if cerr := ctx.Err(); cerr != nil {
					return cerr
				}
				return fail(err)
			}
			rec = &authRecord{SHA: nd.sha, Size: nd.size, Gen: gen(nd.sha), Form: authFormDelta, Depth: byte(finalDepth(v)), Sketch: nd.sk, Pieces: ps}
			for _, b := range o.bases {
				rec.Bases = append(rec.Bases, xdBaseRef{g.nodes[b].sha, g.nodes[b].size})
			}
			for _, p := range ps {
				rep.Written += p.Len
			}
		case rgRep:
			root := o.rep.root
			if o.compiled != nil {
				if err := s.stageCompiledAuthority(ctx, o.compiled, g.pol.ReserveFreeBytes); err != nil {
					if ctx.Err() != nil {
						return ctx.Err()
					}
					return fail(err)
				}
			}
			if o.splice {
				b := g.nodes[o.bases[0]]
				r2, err := g.spliceApply(nd, root, b.sha)
				if err != nil {
					if cerr := ctx.Err(); cerr != nil {
						return cerr
					}
					return fail(err)
				}
				rec = &authRecord{SHA: nd.sha, Size: nd.size, Gen: gen(nd.sha), Form: authFormRep, Depth: byte(finalDepth(v)), Sketch: nd.sk, Root: r2,
					Bases: []xdBaseRef{{b.sha, b.size}}}
				break
			}
			if o.canon {
				var err error
				if o.rep.retained != nil {
					err = g.publishRetainedCanon(ctx, nd, o.rep)
					if err == nil {
						g.canonSt.RetainedHits++
					}
				} else {
					var c2 *repCanon
					var r2 *repRoot
					r2, c2, err = s.repConstructCanon(nd.obj.man, nil, g.pol.ReserveFreeBytes, nil, g.pol.Executables)
					if err == nil {
						c2.close()
						if r2.Rep != root.Rep || c2.SHA != g.nodes[o.bases[0]].sha {
							err = errors.New("canonical re-construction differs from the plan")
						} else {
							root = r2
						}
					}
				}
				if err != nil {
					if cerr := ctx.Err(); cerr != nil {
						return cerr
					}
					return fail(err)
				}
				b := g.nodes[o.bases[0]]
				rec = &authRecord{SHA: nd.sha, Size: nd.size, Gen: gen(nd.sha), Form: authFormRep, Depth: byte(finalDepth(v)), Sketch: nd.sk, Root: root,
					Bases: []xdBaseRef{{b.sha, b.size}}}
				break
			}
			if o.rep.lazy {
				r2, _, err := s.repConstructAt(nd.obj.man, nil, func() bool { return ctx.Err() == nil }, g.pol.ReserveFreeBytes, true)
				if err == nil && r2.Rep != root.Rep {
					err = errors.New("representation re-construction differs from the plan")
				}
				if err != nil {
					if cerr := ctx.Err(); cerr != nil {
						return cerr
					}
					return fail(err)
				}
				root = r2
			}
			rec = &authRecord{SHA: nd.sha, Size: nd.size, Gen: gen(nd.sha), Form: authFormRep, Sketch: nd.sk, Root: root}
		default:
			setStatus(v, "done")
			return nil
		}
		if rec.Form != authFormPin {
			if _, _, err := s.authProveContext(ctx, rec, nil, 2); err != nil {
				if cerr := ctx.Err(); cerr != nil {
					return cerr
				}
				return fail(fmt.Errorf("proof: %w", err))
			}
		}
		fireTestHook(hookOptimizeBeforePublish)
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := publish(rec); err != nil {
			return err
		}
		rep.Applied++
		setStatus(v, "done")
		return nil
	}
	for pending := len(changed); pending > 0; {
		ma401TraceRounds++
		progressed := false
		var blocked [][2]int32
		for _, v := range changed {
			ma401TraceVisits++
			if state[v] != "" {
				continue
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			u, ok := ready(v)
			if !ok {
				continue
			}
			if u >= 0 && rgBridgeFirst && g.nodes[u].obj != nil {
				if err := pinOf(g.nodes[u]); err != nil {
					return err
				}
				rep.Bridges++
				u, ok = ready(v)
			}
			if u != -1 || !ok {
				blocked = append(blocked, [2]int32{v, u})
				continue
			}
			if err := run(v); err != nil {
				return err
			}
			pending--
			progressed = true
		}
		if progressed {
			continue
		}
		// Nothing is ready: bridge a blocking dependent to a pin, or give up on what cannot proceed.
		bridged := false
		for _, vu := range blocked {
			if u := vu[1]; u >= 0 && g.nodes[u].obj != nil {
				if err := pinOf(g.nodes[u]); err != nil {
					return err
				}
				rep.Bridges++
				bridged = true
				break
			}
		}
		if bridged {
			continue
		}
		stuck := false
		for _, vu := range blocked {
			setStatus(vu[0], "failed: a record outside the plan is built on it at its new depth")
			rep.Failed++
			pending--
			stuck = true
		}
		if stuck {
			continue
		}
		for _, v := range changed {
			if state[v] == "" {
				setStatus(v, "failed: no base record is shallow enough")
				rep.Failed++
				pending--
			}
		}
	}
	// Pins of contents now held as CDC that nothing depends on go; their chunks are present.
	for _, v := range changed {
		nd := g.nodes[v]
		r := recs[nd.sha]
		if e.opt(v).kind != rgCDC || r == nil || r.Form != authFormPin || len(deps[nd.sha]) > 0 || nd.obj == nil || nd.extDep > 0 {
			continue
		}
		ok := true
		for _, c := range nd.obj.man.Chunks {
			sum, _ := decodeHexSHA256(c.SHA256)
			if n, err := s.casStat(sum); err != nil || n != c.Length {
				ok = false
			}
		}
		if !ok {
			continue
		}
		if err := s.authRetire(nd.sha); err != nil {
			return err
		}
		delete(recs, nd.sha)
		rep.Retired++
	}
	return nil
}

func (g *rgGraph) ma401RefPrep(ctx context.Context, e *rgEval, changed []int32, v int32, state map[int32]string) {
	if _, ok := g.prep[e.opt(v)]; ok || g.pol.FastReencode || g.pol.RetainDeltaPlans || g.planWorkers() <= 1 {
		return
	}
	if g.prep == nil {
		g.prep = map[*rgOpt]rgPrepared{}
	}
	var batch []int32
	var n int64
	start := slices.Index(changed, v)
	for _, u := range changed[max(start, 0):] {
		o := e.opt(u)
		if state[u] != "" || o.kind != rgDelta || o.win {
			continue
		}
		if _, ok := g.prep[o]; ok {
			continue
		}
		w := g.nodes[u].size
		for _, b := range o.bases {
			w += g.nodes[b].size
		}
		if len(batch) > 0 && (n+w > rgPrepBytes || len(batch) >= 4*g.planWorkers()) {
			break
		}
		batch, n = append(batch, u), n+w
	}
	if len(batch) < 2 {
		return // a single option is encoded where it is published
	}
	out := make([]rgPrepared, len(batch))
	rgParallel(len(batch), g.planWorkers(), func(i int) {
		if ctx.Err() == nil {
			u := batch[i]
			out[i].blob, out[i].err = g.encodeBlob(ctx, g.nodes[u], e.opt(u), nil)
		}
	})
	if ctx.Err() != nil {
		return
	}
	for i, u := range batch {
		g.prep[e.opt(u)] = out[i]
	}
}
