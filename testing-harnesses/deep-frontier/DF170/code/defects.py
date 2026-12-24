# defects.py WORKTREE [NAME]: plants one defect at a time in zeros3.go and runs the DF170 tests; each must fail.
import subprocess, sys
D = {
    "rows counted for a served manifest": ("served := func(t tier) listState { return listState{own: t, rows: listNone} }", "served := func(t tier) listState { return listState{own: t, rows: t} }"),
    "a dead node keeps its children": ("			a.edge(&c, from, -1)\n", ""),
    "a node that only changes tier is not read": ("if c.state() != old {", "if st := c.state(); (st.own == listNone) != (old.own == listNone) || (st.rows == listNone) != (old.rows == listNone) {"),
    "the expanding retry re-reads the mark's views": ("		out, _ = s.reachabilitySettle(o, base, steps, ups, issues, true)", "		o.expand = true\n		return s.reachabilityScanOpts(o)"),
    "transient lists are not visited": ("		trLists.add(&v.tree, whole(r.t))\n", ""),
    "snapshots are never read again": ("%snapTurn != (s.markPass+1)%snapTurn)", "%snapTurn != snapTurn)"),
    "a changed snapshot file is trusted": ("m.file != (fileStamp{}) && m.file == fileStampOf(filepath.Join(dir, name))", "true"),
    "a turn skips manifests": ("graphSlice(&g.mans.keys[i])%turn == pass%turn", "graphSlice(&g.mans.keys[i])%(2*turn) == pass%turn"),
    "shared visits stop at a leaf held only by a body": ("have.own <= e.st.own && have.rows <= e.st.rows", "have.own <= e.st.own"),
    "the list rotation ignores children": ("ok = k.ref == r && k.own > 0 && (c.rows == 0 || k.rows > 0)", "ok = k.ref == r || c.own > 0"),
}
p = sys.argv[1] + "/zeros3.go"
src = open(p).read()
try:
    for name, (a, b) in D.items():
        if len(sys.argv) > 2 and sys.argv[2] not in name: continue
        assert src.count(a) == 1, (name, src.count(a))
        open(p, "w").write(src.replace(a, b))
        r = subprocess.run(["go", "test", "-vet=off", "-run", "^TestDF170", "."], cwd=sys.argv[1], capture_output=True, text=True)
        out = r.stdout + r.stderr
        hit = [l.split()[2] for l in out.splitlines() if l.startswith("--- FAIL")]
        print(f"{'caught' if hit else 'BUILD' if 'build failed' in out else 'MISSED'}: {name}: {' '.join(hit)}", flush=True)
finally:
    open(p, "w").write(src)
