#!/usr/bin/env python3
"""DF255: plants one defect at a time in a copy of the tree and runs the tests of DF255 on it. defects.py TREE OUT [N,N,...]
BUILD_LOCK: a file that other builds of this host lock too, for the compiler takes 6 GB. TREE is a disposable worktree with the candidate; each line of OUT says what was planted and which test saw it."""
import subprocess, sys, os
TREE, OUT = sys.argv[1:3]
D = [
 ('least: half the error', 'lo := g.least(q, &pts[j], d, true)', 'lo := g.least(q, &pts[j], d, true) * 1.05'),
 ('greatest: without the error of the codes', 'x := math.Sqrt(max(0, d)) + math.Sqrt(dim)/2*(q.sc+v.sc)*(1+1e-6)', 'x := math.Sqrt(max(0, d)) + 0*(q.sc+v.sc)*(1+1e-6)'),
 ('greatest, ip: without the error', 'return d/2 + (eq*(lv+ev)+lq*ev)*(1+1e-6)', 'return d/2 + 0*(eq*(lv+ev)+lq*ev)'),
 ('cell: a question of 16 bits against a code of 8 loses a term', 'float64(vlo*q.sum)+float64(v.sc*n)', 'float64(v.sc*n)'),
 ('nearCells: dead vertices are rows', '			if !g.isDead(uint32(i*g.st.PageV + j)) {\n				sel', '			if true {\n				sel'),
 ('nearCells: ties at the bound are left out', '					if lo > most {\n						continue', '					if lo >= most {\n						continue'),
 ('nearCells: the bound is of k-1', 'w.top[a].add(g.greatest(q, &pts[j], d), k)\n					if len(w.top[a]) == k', 'w.top[a].add(g.greatest(q, &pts[j], d), k-1)\n					if len(w.top[a]) == k-1'),
 ('nearCells: the selection is not asked', '_, ok := in[keys[j]]; return !ok })', '_, ok := in[keys[j]]; return !ok && false })'),
 ('nearCells: workers do not share what they know at the end', '		if len(top) == k {\n', '		if len(top) == k && false {\n'),
 ('byCodes: the rows that are left are not all measured', 'Queries: asks, K: k, Only: keys, reads: a.reads})\n	if err == nil && seen', 'Queries: asks, K: k, Only: keys[:len(keys)*9/10], reads: a.reads})\n	if err == nil && seen'),
 ('the budget is not looked at while a way is under way', '	if why := x.overLocked(n); why != "" {', '	if why := x.overLocked(n); why != "" && false {'),
 ('the budget of requests is not looked at', 'if b := x.budget.Requests; b != nil &&', 'if b := x.budget.Requests; b != nil && false &&'),
 ('the budget is refused only at twice', 'x.st.Remote+n.Remote > *b {', 'x.st.Remote+n.Remote > 2**b {'),
 ('ways over the budget are taken', 'if over := a.reads.over(w.Reads); over != "" {', 'if over := a.reads.over(w.Reads); over != "" && false {'),
 ('what is cached is charged', '		if !some {\n			n.Cached += end - off\n			continue', '		if !some {\n			n.Cached += end - off\n			n.Requests++\n			continue'),
 ('what is fetched is not charged: pages of a walk', '		err = io.x.take(v.wants(nil))', '		err = nil'),
 ('questions by key are not charged', '		if err := a.t.takeRows(a.reads, a.field, slices.Compact(l)); err != nil {', '		if err := a.t.takeRows(nil, a.field, slices.Compact(l)); err != nil {'),
 ('a roll does not start the last window', 'for r.err == nil && r.next < len(r.l) &&', 'for r.err == nil && r.next < len(r.l)-1 &&'),
 ('a remote generation is said to be local', 'z.st, z.local = x.p.st, !x.remote(all.ws) && !x.remote(all.nodes)', 'z.st, z.local = x.p.st, true'),
 ('remote map nodes are not seen', '!x.remote(all.ws) && !x.remote(all.nodes)', '!x.remote(all.ws)'),
 ('a size outlives a move of packs', 'z != nil && (!x.on() || z.st == x.p.st) {', 'z != nil {'),
 ('a snapshot is answered by the newest indexes', '	if a.pins != nil {\n', '	if a.pins != nil && false {\n'),
 ('a named index of other contents answers', '	if answers == "" {\n', '	if answers == "" && false {\n'),
 ('the metric of a named index is not looked at', 'd.Field.ID != f.ID || d.Field.Type != f.Type.String() || d.Metric != string(m) {', 'd.Field.ID != f.ID || d.Field.Type != f.Type.String() {'),
 ('a snapshot does not check commitments', 'err = composeCommitment(m.Commitment, r.commit)\n	}\n	if err != nil {\n		return fmt.Errorf("%s@%d', 'err = composeCommitment("", r.commit)\n	}\n	if err != nil {\n		return fmt.Errorf("%s@%d'),
 ('keep: the head, not the generation asked for', 'src, err := s.TypedOpen(source, q.Generation)', 'src, err := s.TypedOpen(source, 0)'),
 ('keep: an operation that is repeated is not recognized', 'err == nil && old.Operation == q.Operation {\n		return s.VectorSnapshotAt', 'err == nil && false {\n		return s.VectorSnapshotAt'),
 ('keep: another collection goes on with a series', 'err != nil || was.Source.ID != source {', 'err != nil || was.Source.ID == "?" {'),
 ('another owner reads a snapshot', 'func (s *Store) ownSnapshot(o *owner, name string) error {\n', 'func (s *Store) ownSnapshot(o *owner, name string) error {\n	if o != nil {\n		return nil\n	}\n'),
 ('another owner goes on with a series', 'if err := s.ownHas(o, "tree", x.Series, errVectorSnap); err != nil {', 'if err := s.ownHas(nil, "tree", x.Series, errVectorSnap); err != nil {'),
 ('a new series is nobody\'s', 's.ownClaims([]ownClaim{{o, ownKey{"tree", series}}}); err != nil {', 's.ownClaims(nil); err != nil {'),
 ('an index that is dear to open ends the request', '	case errors.Is(err, errVectorBudget): // the rows may be here\n		return nil, id', '	case false:\n		return nil, id'),
 ('what was paid is not forgotten', '		defer z.paid.Store(0)\n', ''),
 ('mode complete takes a walk', 'if some && !graph ||', 'if'),
 ('cells: copies of a row count as rows in the bound', '		k *= max(1, g.p.def.Copies)\n', ''),
 ('cells: rows that are gone are given', '				if i == len(c.refs) || c.gone[key] == nil {', '				if i == len(c.refs) || c.gone[key] == nil || true {'),
 ('cells: recent rows are not looked at', 'count, load = len(c.refs)+1, func', 'count, load = len(c.refs), func'),
 ('pages of cells are not charged', 'err := g.s.recLoadBy(ctx, io.x, len(mine)', 'err := g.s.recLoadBy(ctx, nil, len(mine)'),
 ('parts of a compact index are not charged', '		if err := g.ahead(l, fine, io.x); err != nil {\n			return err\n		}', ''),
 ('a compact index says that it is local', 'func (g *quantIndex) here(x *vecReads) (bool, error) {\n', 'func (g *quantIndex) here(x *vecReads) (bool, error) {\n	if x != nil {\n		return true, nil\n	}\n'),
 ('large values of hits are not charged', '	slices.Sort(keys)\n	if err := a.reads.nodes(a.t.rd.root.tree, vtKeys(keys)); err != nil {', '	keys = nil\n	if err := a.reads.nodes(a.t.rd.root.tree, vtKeys(keys)); err != nil {'),
 ('exact distances of a walk are not charged', '	rd.x = r.x\n	return a, r.measure', '	return a, r.measure'),
 ('opening an index is not charged', '		err = x.head(rd, [2]string{annDeadKey', '		err = (*vecReads)(nil).head(rd, [2]string{annDeadKey'),
 ('opening a compact index is not charged', '		if err := x.head(rd, [2]string{quantBookKey', '		if err := (*vecReads)(nil).head(rd, [2]string{quantBookKey'),
 ('keep: only graphs are kept', '		l, err := s.vectorList(source, vectorNoteParse)\n		if err != nil {\n			return nil, err\n		}\n		for _, r := range l {\n			if s.ownHas', '		l, err := s.vectorList(source, annNoteParse)\n		if err != nil {\n			return nil, err\n		}\n		for _, r := range l {\n			if s.ownHas'),
 ('an expression goes to the index that is best without it', 'b2i(x.Way != "walk")-b2i(y.Way != "walk"), ', ''),
]
which = [int(x) for x in sys.argv[3].split(',')] if len(sys.argv) > 3 else range(len(D)); a = which[0]
p = os.path.join(TREE, 'zeros3.go'); src = open(p).read()
env = dict(os.environ, GOMAXPROCS='3')
with open(OUT, 'a') as out:
  for n in which:
    name, old, new = D[n]
    if src.count(old) != 1:
        print(f'{n:2} NOT PLANTED ({src.count(old)} places): {name}', file=out, flush=True); continue
    open(p, 'w').write(src.replace(old, new))
    bin = f'{OUT}.{a}.test'
    c = subprocess.run(['flock', os.environ.get('BUILD_LOCK', '/dev/null'), 'go', 'test', '-c', '-o', bin, '.'], cwd=TREE, capture_output=True, text=True, env=env)
    if c.returncode:
        print(f'{n:2} does not compile: {name}: {c.stderr.splitlines()[-1]}', file=out, flush=True); continue
    try:
        r = subprocess.run([bin, '-test.run', '^TestDF255', '-test.skip', 'Snapshots|Owners' if not any(w in name for w in ('napshot', 'keep', 'named', 'owner', 'nobody', 'metric', 'contents')) else 'Beside', '-test.timeout', '150s'], cwd=TREE, capture_output=True, text=True, env=env, timeout=200)
        seen = sorted({l.split()[2] for l in r.stdout.splitlines() if l.startswith('--- FAIL')}) or (['panic or timeout'] if r.returncode else [])
    except subprocess.TimeoutExpired:
        seen = ['timeout']
    print(f'{n:2} {"caught by " + ", ".join(seen) if seen else "MISSED"}: {name}', file=out, flush=True)
open(p, 'w').write(src)
