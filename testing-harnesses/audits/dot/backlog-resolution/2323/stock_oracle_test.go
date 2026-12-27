package main
import("context";"fmt";"slices";"strings";"syscall";"time";"runtime";"encoding/hex")
func (s *Store) stockRgBuild2323(ctx context.Context, pol OptimizePolicy) (*rgGraph, error) {
	g := &rgGraph{s: s, pol: pol, idx: map[[32]byte]int32{}, cid: map[[32]byte]int32{}, block: 4096, model: rgDefaultModel, pc: s.newPlanCache(pol)}
	var st syscall.Statfs_t
	if err := syscall.Statfs(s.root, &st); err == nil && st.Bsize > 0 {
		g.block = int64(st.Bsize)
	}
	if pol.recordBlock > 0 {
		g.block = pol.recordBlock
	}
	g.grouped = s.agOn() && pol.recordBlock == 0
	s.formatMu.Lock()
	blocked := slices.Contains(s.format.Features, packBlockedFeature)
	s.formatMu.Unlock()
	if pol.Blocked != nil {
		blocked = *pol.Blocked
	}
	if blocked {
		g.model.Block = 32 << 10
	}
	scoped := pol.Bucket != "" || pol.Prefix != "" || len(pol.scopes) > 0
	inScope := func(bucket, key string) bool {
		if len(pol.scopes) > 0 {
			return slices.ContainsFunc(pol.scopes, func(sc optScope) bool { return bucket == sc.Bucket && strings.HasPrefix(key, sc.Prefix) })
		}
		return (pol.Bucket == "" || bucket == pol.Bucket) && strings.HasPrefix(key, pol.Prefix)
	}
	var outside []liveMan
	newestT := map[string]time.Time{}
	latest := map[string]int32{}
	versions := map[string]map[int32]bool{}
	var siblings *optSiblings
	if len(pol.scopes) > 0 {
		siblings = newOptSiblings(pol.scopes)
	}
	if g.pc != nil && g.pc.drafts != nil && scoped {
		g.pc.lives = map[optScope]bool{}
	}
	named := map[string]bool{} // DF192: nominated manifests outside the scopes
	admit := func(lm liveMan) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if g.pc != nil && g.pc.lives != nil {
			for sc := optScopeOf(nsKey(lm.bucket, lm.key)); !g.pc.lives[sc]; {
				if g.pc.lives[sc] = true; sc.Prefix != "" {
					sc.Prefix = sc.Prefix[:strings.LastIndexByte(sc.Prefix[:len(sc.Prefix)-1], '/')+1]
				}
			}
		}
		sha, err := decodeHexSHA256(lm.man.ObjectSHA256)
		if err != nil || lm.man.TotalLength < 1 {
			return nil
		}
		if scoped && !inScope(lm.bucket, lm.key) && !named[lm.man.ManifestUUID] {
			if !siblings.add(lm) {
				outside = append(outside, lm)
			}
			return nil
		}
		i, ok := g.idx[sha]
		if ok {
			if lm.man.CreatedAt.Before(g.nodes[i].obj.t) {
				g.nodes[i].obj.t = lm.man.CreatedAt
			}
		} else {
			i = int32(len(g.nodes))
			g.idx[sha] = i
			g.nodes = append(g.nodes, &rgNode{sha: sha, size: lm.man.TotalLength, live: true,
				obj: &authObj{sha: sha, man: lm.man, bucket: lm.bucket, key: lm.key, t: lm.man.CreatedAt}})
		}
		k := lm.bucket + "\x00" + lm.key
		if versions[k] == nil {
			versions[k] = map[int32]bool{}
		}
		versions[k][i] = true
		if t, ok := newestT[k]; !ok || lm.man.CreatedAt.After(t) {
			newestT[k], latest[k] = lm.man.CreatedAt, i
		}
		return nil
	}
	err := s.eachLiveManifest(nil, admit)
	if err != nil {
		return nil, err
	}
	near, far := siblings.pick()
	siblings = nil
	outside = append(outside, far...)
	pol.scopes = slices.Clone(pol.scopes)
	for _, d := range near {
		pol.scopes = append(pol.scopes, d.scope)
	}
	for _, d := range near {
		for _, lm := range d.objs {
			if err := admit(lm); err != nil {
				return nil, err
			}
		}
	}
	if g.pol.scopes = pol.scopes; g.pc != nil {
		g.pc.scopes = pol.scopes
	}
	kin, err := g.nominate(ctx, outside)
	if err != nil {
		return nil, err
	}
	histories := map[string]time.Time{} // of nominated contents' keys: the newest version the slice does not model
	for _, lm := range kin {
		named[lm.man.ManifestUUID], histories[nsKey(lm.bucket, lm.key)] = true, time.Time{}
		if err := admit(lm); err != nil {
			return nil, err
		}
	}
	if len(kin) > 0 {
		for _, lm := range outside {
			k := nsKey(lm.bucket, lm.key)
			if t, ok := histories[k]; ok && lm.man.CreatedAt.After(t) && !named[lm.man.ManifestUUID] {
				histories[k] = lm.man.CreatedAt
			}
		}
	}
	// The newest version of each history (a key with several contents) keeps CDC under the default order.
	// Every key's newest version survives a prune (DF17's horizon refines this per family later).
	g.survives = make([]bool, len(g.nodes))
	for k, i := range latest {
		if histories[k].After(newestT[k]) {
			continue
		}
		g.survives[i] = true
		if pol.Order == "newest" && (len(versions[k]) > 1 || !histories[k].IsZero()) {
			g.nodes[i].newest = true
		}
	}
	// Records: current forms, and the records only other records name (pure intermediates).
	files, err := s.authFiles()
	if err != nil {
		return nil, err
	}
	recs := map[[32]byte]*authRecord{}
	for _, f := range files {
		r, err := s.authLoad(f)
		if err != nil {
			return nil, err
		}
		if r != nil {
			recs[f] = r
		}
	}
	for _, nd := range g.nodes {
		nd.cur = recs[nd.sha]
	}
	// Close over bases: a record a modeled record names is a node (fixed when outside the scope).
	for k := 0; k < len(g.nodes); k++ {
		nd := g.nodes[k]
		if nd.cur == nil {
			continue
		}
		for _, b := range nd.cur.Bases {
			if _, ok := g.idx[b.SHA]; ok {
				continue
			}
			br := recs[b.SHA]
			if br == nil {
				return nil, fmt.Errorf("optimize: base %x of %x has no record", b.SHA[:6], nd.sha[:6])
			}
			g.idx[b.SHA] = int32(len(g.nodes))
			g.nodes = append(g.nodes, &rgNode{sha: b.SHA, size: br.Size, cur: br, fixed: scoped})
		}
	}
	// Records outside the model that name a node keep it required below their depth.
	modeled := map[[32]byte]bool{}
	for _, nd := range g.nodes {
		modeled[nd.sha] = true
	}
	g.extBy = map[int32][][32]byte{}
	for sha, r := range recs {
		if modeled[sha] {
			continue
		}
		for _, b := range r.Bases {
			if i, ok := g.idx[b.SHA]; ok {
				nd := g.nodes[i]
				if nd.extDep == 0 || int(r.Depth) < nd.extDep {
					nd.extDep = int(r.Depth)
				}
				g.extBy[i] = append(g.extBy[i], sha)
			}
		}
	}
	// Current forms of every node; scope-external roots are fixed references.
	for _, nd := range g.nodes {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if err := g.addCurrent(nd); err != nil {
			return nil, err
		}
	}
	for _, lm := range outside {
		man := lm.man
		sha, _ := decodeHexSHA256(man.ObjectSHA256)
		if i, ok := g.idx[sha]; ok {
			// DF192: a base another family's key names is stored whatever this slice selects. Taken for a pure intermediate, its bytes were
			// charged to the slice's delta on it, and a slice of the delta's own family put that content back into chunks.
			g.nodes[i].live = true
			continue
		}
		if r := recs[sha]; r != nil {
			chunks, err := s.authRecordChunks(r)
			if err != nil {
				return nil, err
			}
			g.extRefs(chunks)
		} else {
			g.extRefs(man.Chunks)
		}
	}
	return g, nil
}
func (s *Store) stockAuthorityOptimize2323(ctx context.Context, pol OptimizePolicy) (OptimizeReport, error) {
	pol = pol.norm()
	t0 := time.Now()
	rep := OptimizeReport{Algorithm: pol.Algorithm, Profile: pol.Profile, ReadWeight: pol.ReadWeight, ReadBudget: pol.ReadBudget, WholeWeight: pol.WholeWeight, WholeBudget: pol.WholeBudget}
	if err := s.checkAuthDiskReserve(pol.ReserveFreeBytes, 0, 0); err != nil {
		return rep, err
	}
	if pol.HardCodecs {
		defer s.rep.hardCodecs.Store(s.rep.hardCodecs.Swap(true))
	}
	g, err := s.stockRgBuild2323(ctx, pol)
	if err != nil {
		return rep, err
	}
	defer g.close()
	err = g.generate(ctx)
	rep.Windowed = g.wpool.report()
	if g.wc != nil {
		rep.SourceHits, rep.SourceMisses = g.wc.hits.Load(), g.wc.misses.Load()
	}
	if pol.Canonical {
		rep.Canon = &g.canonSt
	}
	if pol.Splice {
		rep.Splice = &g.splSt
	}
	if g.zn7St.Options > 0 || g.zn7St.CacheHits > 0 || g.zn7St.Failed > 0 || g.zn7St.Screened > 0 {
		rep.ZN7 = &g.zn7St
	}
	if err != nil {
		return rep, err
	}
	rep.Model = g.model
	rep.Discovery = g.disc
	rep.CandidateSeconds = time.Since(t0).Seconds()
	rep.Encodes, rep.EncodeSeconds = g.encs, float64(g.encNS)/1e9
	rep.SkippedTargets, rep.PackHeld = g.skipped, g.held
	rep.WorkBytes, rep.Deferred, rep.Nominated = g.work, g.deferred, g.nominated
	if pol.analyze && g.deferred > 0 && g.pc != nil && g.pc.st.Written > 0 && g.pc.st.Skipped == 0 {
		// The finished analysis is cached, so the continuation reads it back and only the complete plan is solved
		// and published: a partial plan costs a solve, and records the next slice replaces.
		g.pc.finish(false)
		st := g.pc.st
		rep.Reuse, rep.Seconds = &st, time.Since(t0).Seconds()
		return rep, ctx.Err()
	}
	g.markSurvivors()
	g.partition()
	// CDC reads anchor the read budget: price each live node's CDC option alone.
	cdc := g.currentSel()
	for i, nd := range g.nodes {
		for o, opt := range nd.opts {
			if opt.kind == rgCDC {
				cdc[i] = int32(o)
			}
		}
		rep.Options += len(nd.opts)
		if nd.live {
			rep.Live++
		}
	}
	ec := newRGEval(g, cdc)
	for i, nd := range g.nodes {
		if nd.live {
			nd.cdcRead = ec.readCost(int32(i))
			nd.cdcWhole = g.wholeCost(ec, int32(i))
		}
	}
	rep.Nodes, rep.Partitions, rep.Components = len(g.nodes), len(g.parts), len(g.cphys)
	for _, p := range g.parts {
		rep.LargestPartition = max(rep.LargestPartition, len(p))
	}
	t1 := time.Now()
	if !pol.lean {
		rep.CDCOnly = ec.state("cdc", true)
		t1 = time.Now()
		cur, _ := g.solve("current", pol.ReadWeight)
		rep.Current = cur.state("current", true)
		loc, _ := g.solve("local", pol.ReadWeight)
		rep.Local = loc.state("local", true)
	}
	e, oracled := g.solve(pol.Algorithm, pol.ReadWeight)
	g.settleFamilies()
	if !pol.lean {
		rep.Planned = e.state(pol.Algorithm, true)
	}
	rep.Evals = e.evals
	if pol.Algorithm != "current" && pol.Algorithm != "local" {
		rep.Blocked = g.releaseGaps(e)
	}
	for _, alg := range []string{"single", "edmonds"} {
		if pol.Oracle && pol.Algorithm == "global" {
			ae, _ := g.solve(alg, pol.ReadWeight)
			rep.Ablations = append(rep.Ablations, ae.state(alg, false))
		}
	}
	if pol.Oracle {
		oe, n := g.solve("oracle", pol.ReadWeight)
		st := oe.state("oracle", false)
		rep.Oracle, rep.OracleParts = &st, n
	}
	_ = oracled
	rep.SearchSeconds = time.Since(t1).Seconds()
	for _, w := range pol.Pareto {
		fe, _ := g.solve(pol.Algorithm, w)
		saved := g.pol.ReadWeight
		g.pol.ReadWeight = w
		st := fe.state(fmt.Sprintf("w=%g", w), false)
		g.pol.ReadWeight = saved
		rep.Frontier = append(rep.Frontier, st)
	}
	for i, nd := range g.nodes {
		v := int32(i)
		if e.sel[v] == nd.curOpt || e.req[v] == 0 && !nd.live {
			continue
		}
		o := e.opt(v)
		ch := OptimizeChange{SHA: hex.EncodeToString(nd.sha[:]), From: nd.opts[nd.curOpt].label, To: o.label, Depth: e.depth(v)}
		if nd.obj != nil {
			ch.Key = nd.obj.key
			ch.scope = optScopeOf(nsKey(nd.obj.bucket, nd.obj.key))
		}
		for _, b := range o.bases {
			ch.Bases = append(ch.Bases, hex.EncodeToString(g.nodes[b].sha[:6]))
		}
		rep.Changes = append(rep.Changes, ch)
	}
	if pol.Apply {
		t2 := time.Now()
		rep.RetainedPlans, rep.RetainedBytes, rep.RetainedPruned = len(g.plans), g.planBytes, g.planTight
		err := g.apply(ctx, e, &rep)
		rep.Windowed = g.wpool.report()
		g.plans, g.bestPlan, g.prep = nil, nil, nil
		rep.ApplySeconds = time.Since(t2).Seconds()
		if err != nil {
			return rep, err
		}
	}
	if g.pc != nil {
		g.keepKin()
		g.saveReadTab()
		g.pc.settled = g.pol.MaxTargets == 0 && g.deferred == 0 && g.pc.st.Skipped == 0
		// DF54 (D54-D2): a family-scoped slice (pol.scopes, DF27) is scoped like Bucket/Prefix: it cannot tell
		// dead entries from other families' live ones, so it is never complete.
		g.pc.finish(g.pol.Bucket == "" && g.pol.Prefix == "" && len(g.pol.scopes) == 0 && g.pol.MaxTargets == 0 && g.deferred == 0)
		st := g.pc.st
		rep.Reuse = &st
	}
	if !pol.lean {
		var ms runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&ms)
		rep.HeapMiB = int(ms.HeapAlloc >> 20) // live: the graph, its options and the caches are still referenced
	}
	rep.Seconds = time.Since(t0).Seconds()
	return rep, ctx.Err()
}
