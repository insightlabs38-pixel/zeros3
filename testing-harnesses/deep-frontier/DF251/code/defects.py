#!/usr/bin/env python3
"""Plants one defect after the other in section 16zz13 (and what it changed elsewhere) in a worktree and runs the DF251 tests: each must fail.
defects.py WORKTREE [FIRST]"""
import glob, subprocess, sys
W = sys.argv[1]; FIRST = int(sys.argv[2]) if len(sys.argv) > 2 else 0
D = [
 ('a part that is there is added again', 'if p.At+n == l.Rows && p.At >= 0 && n > 0 {', 'if false {'),
 ('a gap between parts', 'if p.At != l.Rows || n == 0 ||', 'if n == 0 ||'),
 ('a key twice in a replacement', 'if l.Replace && did.Inserted != len(b.Ops) {', 'if false {'),
 ('a replacement keeps old rows', 'if l.Replace && head.Rows > 0 {', 'if false {'),
 ('a moved head is overwritten', 'moved := head.Gen != l.Base || r.Commitment != l.Commitment; !moved {', 'moved := false; !moved {'),
 ('a fixed load merges', '} else if l.Replace || l.Fixed {', '} else if l.Replace {'),
 ('the generation names its stage as origin', 'Indexes: others, line: true}', 'Indexes: others}'),
 ('a stage is taken for a collection', 'if _, is := vlOf(head); is {', 'if _, is := vlOf(head); is && false {'),
 ('a load of other rows goes on', 'u != l || l.Base != 0 && l.Base != base {', 'l.Base != 0 && l.Base != base {'),
 ('the count of a load that changes nothing stays', 'next = head.succeed(rb.Note)', 'next = head.succeed(head.Note)'),
 ('runs are merged by their first rows only', 'l = slices.Insert(l, i, f)', 'l = append(l, f); _ = i'),
 ('a row finds itself', 'return h.Tuple == self[i] })\n\t\t}\n\t\thits[i] = hits[i][:', 'return false })\n\t\t}\n\t\thits[i] = hits[i][:'),
 ('another distance counts as the same', 'if d, ok := was[h.Tuple]; ok && d == h.Distance {', 'if _, ok := was[h.Tuple]; ok {'),
 ('a recall that was not measured', 'x.K >= k && x.Least >= want', 'x.Least >= want'),
 ('the mean is promised, not its bound', 'x.K >= k && x.Least >= want', 'x.K >= k && x.Recall >= want'),
 ('auto does not ask wider', 'settle := q.Mode != "approx" && q.Effort == 0', 'settle := false'),
 ('approx does', 'settle := q.Mode != "approx" && q.Effort == 0', 'settle := q.Effort == 0'),
 ('an approximate answer says complete', 'st.Complete = st.Compared+compared.Load(), whole.Load() == int64(len(asks))', 'st.Complete = st.Compared+compared.Load(), true'),
 ('the expression is not asked of an index', 'if q.Where != nil {\n\t\t\thits, n, complete, err := x.within', 'if false {\n\t\t\thits, n, complete, err := x.within'),
 ('the index does not go on with the load', 'else if head.Gen == l.Base && head.tree != from.tree {\n\t\tif err := follow(t); err != nil {', 'else if head.Gen == l.Base && head.tree == from.tree {\n\t\tif err := follow(t); err != nil {'),
 ('it keeps the name of the stage', 'now, err := s.TypedOpen(l.To, out.Root.Gen)', 'return out, nil; now, err := s.TypedOpen(l.To, out.Root.Gen)'),
 ('a build is not measured again', 'if res.How == "rebuilt" && report.Table != nil {', 'if res.How == "?" && report.Table != nil {'),
 ('a measurement of an earlier build counts', 'if x.report.Built != x.r.State().Built {', 'if false {'),
 ('anything is dropped as an index', 'if _, _, _, err := s.vectorIndexSource(id); err != nil {\n\t\treturn err\n\t}\n\treturn s.RecordsDelete(id)', 'return s.RecordsDelete(id)'),
 ("another owner's index is asked", 'for _, id := range []string{x.From.ID, x.Index} { // all it names', 'for _, id := range []string{} { // all it names'),
 ('a vector of NaN is refused', 'if err != nil || len(x) > 0 && !slices.ContainsFunc(x, func(e float64) bool { return e == e }) {', 'if err != nil {'),
 ('rows that lack vectors pass', 'if _, _, more := m.next(); more != io.EOF {', 'if _, _, more := m.next(); false && more != io.EOF {'),
]
bad = []
for n, (what, old, new) in enumerate(D):
    if n < FIRST: continue
    hit = [f for f in glob.glob(W+'/*.go') if not f.endswith('_test.go') and (f.endswith('zeros3.go') or '/zz_' in f) and old in open(f).read()]
    if len(hit) != 1 or open(hit[0]).read().count(old) != 1:
        print(n, 'NOT PLANTED', what, flush=True); bad.append(n); continue
    keep = open(hit[0]).read(); open(hit[0], 'w').write(keep.replace(old, new))
    try:
        b = subprocess.run(['go', 'test', '-vet=off', '-c', '-o', W+'/defect.test', '.'], cwd=W, capture_output=True, text=True)
        if b.returncode: print(n, 'DOES NOT COMPILE', what, b.stderr[:300], flush=True); bad.append(n); continue
        try: r = subprocess.run([W+'/defect.test', '-test.run', 'DF251', '-test.failfast', '-test.timeout', '90s'], cwd=W, capture_output=True, text=True)
        except Exception as e: print(n, e); continue
        name = [l for l in r.stdout.splitlines() if l.startswith('--- FAIL')]
        print(n, 'caught' if r.returncode else 'MISSED', what, name[0].split()[2] if name else '', flush=True)
        if not r.returncode: bad.append(n)
    finally: open(hit[0], 'w').write(keep)
print('missed or not planted:', bad)
