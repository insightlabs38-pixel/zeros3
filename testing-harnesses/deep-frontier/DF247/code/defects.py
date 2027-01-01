#!/usr/bin/env python3
"""DF247 planted defects: each changes one place of zeros3.go, is compiled (overlay; the tree is not touched) and run against the named
tests. usage: defects.py REPO WORK [check | NUMBER...]   prints one line each: caught, MISSED, or why it could not be tried."""
import concurrent.futures as cf, json, os, re, shutil, subprocess, sys
R, W = os.path.abspath(sys.argv[1]), os.path.abspath(sys.argv[2])
Q, M, T = 'TestDF247Query|TestDF247IndexPages', 'TestDF247Records', 'TestDF247Typed'
D = [
 ('not of unknown is true', 'out[i] = tqTrue - out[i]', 'out[i] = tqTrue - out[i]; if out[i] == tqUnknown { out[i] = tqTrue }', Q),
 ('in with null among the values', 'if out[i] = truth(ok); !ok && n.null {', 'if out[i] = truth(ok); false {', Q),
 ('greater than skips what the value begins', 'x.lo = x.hi\n', 'x.lo = x.hi + "k"\n', Q),
 ('no ranges for a reversed order', 'if len(p.conj) > 0 && len(keys) > 0 {', 'if len(p.conj) > 0 && len(keys) > 0 && !p.back {', Q),
 ('ties in descending keys', '	return strings.Compare(a.key, b.key)\n}\n\n// tqBest', '	return -strings.Compare(a.key, b.key)\n}\n\n// tqBest', Q),
 ('the end of a text element', 'return tqRange{string(a), string(b) + "\\xff"}', 'return tqRange{string(a), tqKeyEnd(string(b))}', Q),
 ('an index of another direction', 'ordered = free[i].field == p.order[i] && free[i].desc == p.desc[i]', 'ordered = free[i].field == p.order[i]', Q),
 ('an index with more fields than the order', 'ordered := !p.back && len(free) == len(p.order)', 'ordered := !p.back && len(free) >= len(p.order)', Q),
 ('a page by an index skips a key', 'strings.TrimPrefix(p.after.key, x.ix.part) + "\\x00"', 'strings.TrimPrefix(p.after.key, x.ix.part) + "k"', Q),
 ('a token of another query', 'if sum := p.seal(b); !bytes.Equal(sum[:16], raw[:16]) {', 'if sum := p.seal(b); len(sum) == 0 {', Q),
 ('max_read is not looked at', 'if st.RowsRead += int64(n); p.q.MaxRead > 0 && st.RowsRead > p.q.MaxRead {', 'if st.RowsRead += int64(n); false {', Q),
 ('a posting is believed', 'if err != nil || len(is) != 1 || is[0].key != posts[i].key || !bytes.Equal(is[0].val, posts[i].val) {', 'if err != nil || len(is) > 9 {', 'TestDF247IndexDoubted'),
 ('a new index stays unknown', 'if k == nil && is || k != nil && k.in[r.ID] != b.Source {', 'if _ = b; k == nil && is {', 'TestDF247IndexDoubted'),
 ('the same change is a conflict', 'if bytes.Equal(o.to, t.to) || p.typed', 'if p.typed', M),
 ('a merge does not say what it took', 'OriginID: p.other.ID, OriginGen: p.other.Gen, Origin: p.other.commit,', 'OriginID: p.own.OriginID, OriginGen: p.own.OriginGen, Origin: p.own.Origin,', M),
 ('equal IDs are one line', 'return r.commit == x.commit, nil', 'return true, nil', M),
 ('an owner takes any node by digest', 'if is, err := own.node(ref, first); err != nil || is {', 'if is, err := own.node(ref, first); err != nil || is || true {', 'TestDF247OwnerIncrement'),
 ('an owner takes any chunk by digest', '''					if is, err := own.chunk(c, n.keys[i]); err != nil {
						return err
					} else if is {''', '''					if is, err := own.chunk(c, n.keys[i]); err != nil {
						return err
					} else if is || true {''', 'TestDF247OwnerIncrement'),
 ('a taken row leaves ours\' large values', '			if !had[d.key] {', '			if false {', T),
 ('the other side\'s schemas stay behind', 'out := append(slices.Clone(m.parts), rows...)', 'out := slices.Clone(rows)', T),
 ('the count of rows', 'r.Rows += row', 'r.Rows += 0', T),
 ('a transaction merges conflicts as ours', 'return nil, &RecordsUnmerged{&p.RecordsMerged}', '_ = &RecordsUnmerged{&p.RecordsMerged}', T),
 ('an index after its source was numbered anew', '		if ix.Answers(was.root) == "contents" {', '		if false {', 'TestDF247Atomic'),
 ('typed and opaque become each other', 'if p.recs != nil && (p.recs.root.Schema == 0) != (p.rsrc.root.Schema == 0) {', 'if false {', 'TestDF247Atomic'),
 ('a plain batch on a typed head, in a transaction', 'if err := cmp.Or(ctx.Err(), head.plain(q.lastBatch != nil), next.plain(q.lastBatch != nil)); err != nil {', 'if err := ctx.Err(); err != nil {', 'TestDF247Atomic'),
 ('the fork of an index that was behind', '		if fresh {\n			st, from = IndexState{}', '		if fresh && false {\n			st, from = IndexState{}', 'TestDF247Workspace'),
 ('applying forgets the indexes', 'if err := ours.followIndexes(s, &t, next); err != nil {', 'if err := ours.followIndexes(s, &TransactionRequest{}, map[int]int{}); err != nil {', 'TestDF247Workspace'),
 ('an index gone back is none', 'if _, _, is := idxNoteParse(p.rsrc.root.Note); is && note == "" {', 'if _, _, is := idxNoteParse(p.rsrc.root.Note); is && false {', 'TestDF247Workspace'),
 ('a forked index has no owner', 'return s.ownDerived("records", of.ID, "records", r.Records)', 'return nil', 'TestDF247Owners'),
 ('another owner\'s index in a query', 'for _, id := range []string{x.From.ID, x.Index} {', 'for _, id := range []string{x.From.ID} {', 'TestDF247Owners'),
 ('a merge base of another owner, in a transaction', '		if r.Bring.Base != nil {', '		if false {', 'TestDF247Owners'),
 ('the typed feature is not recorded', '		if err := s.ensureFeature(recTypedFeature); err != nil {', '		if err := error(nil); err != nil {', 'TestDF244|TestDF247'),
]
src = open(R + '/zeros3.go').read()
bad = [(n, src.count(a)) for n, a, _, _ in D if src.count(a) != 1]
if bad or sys.argv[3:] == ['check']:
    print(len(D), 'defects; not exactly once in the source:', bad); sys.exit(bool(bad))
env = {**os.environ}
def needed():  # the test files that these tests need: a whole package takes too long for each
    defs = {}
    for f in sorted(x for x in os.listdir(R) if x.endswith('_test.go')):
        for m in re.finditer(r'^(?:func(?: \([^)]*\))?|type|var|const) (\w+)|^\t(\w+)(?:, \w+)* +(?:[\w\[\]*.]+ +)?= ', open(f'{R}/{f}').read(), re.M): defs.setdefault(m[1] or m[2], f)
    want = {'zeros3_df247_test.go', 'zeros3_df247_query_test.go', 'zeros3_df247_compose_test.go', 'zeros3_df244_test.go'}
    while True:
        r = subprocess.run(['go', 'test', '-c', '-gcflags=-e -l -N', '-o', W + '/plain', 'zeros3.go', *sorted(want)], cwd=R, capture_output=True, text=True)
        if r.returncode == 0: return sorted(want)
        add = {defs[a or b] for a, b in re.findall(r'undefined: (\w+)|no field or method (\w+)', r.stderr + r.stdout) if (a or b) in defs} - want
        if not add: sys.exit(r.stderr[:2000])
        want |= add
os.makedirs(W, exist_ok=True)
files = needed()
def one(i):
    name, a, b, run = D[i]; d = f'{W}/{i}'; shutil.rmtree(d, ignore_errors=True); os.makedirs(d)
    open(d + '/zeros3.go', 'w').write(src.replace(a, b))
    json.dump({'Replace': {R + '/zeros3.go': d + '/zeros3.go'}}, open(d + '/ov.json', 'w'))
    r = subprocess.run(['go', 'test', '-c', '-overlay', d + '/ov.json', '-gcflags=-l -N', '-o', d + '/t', 'zeros3.go', *files], cwd=R, capture_output=True, text=True)
    if r.returncode: return f'{i}\tNO BUILD\t{name}\t{r.stderr[-200:]}'
    r = subprocess.run([d + '/t', '-test.run', run, '-test.timeout', '120s'], cwd=R, capture_output=True)
    out = (r.stdout + r.stderr).decode('utf-8', 'replace'); shutil.rmtree(d)
    return f"{i}\t{'caught' if r.returncode else 'MISSED'}\t{name}\t" + next((re.sub(r'[^ -~]', '.', l.strip())[:110] for l in out.split('\n') if '_test.go' in l), '')
with cf.ThreadPoolExecutor(3) as x:
    for l in x.map(one, [int(i) for i in sys.argv[3:]] or range(len(D))): print(l, flush=True)
