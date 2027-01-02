#!/usr/bin/env python3
"""Plants defects in a copy of the tree, each behind a switch (env GPH_DEFECT=N), so that one build has them all.
usage: defects.py SRC_TREE NEW_DIR   then build the tests there and run them once per defect: defects.sh"""
import os, re, shutil, sys
src, dst = sys.argv[1:]
D = [  # what, text in section 16zz22, what it becomes (M: the switch is on)
 ("restrict does not see edges", "if !o.Cascade {\n\t\t\t\t\treturn no(", "if !o.Cascade && !M {\n\t\t\t\t\treturn no("),
 ("cascade leaves the ways in", "drop(e.old.in())", "if !M { drop(e.old.in()) }"),
 ("place stays when an edge goes", "if !e.live {\n\t\t\t\t\t\tdrop(gphPlaceKey", "if !e.live && !M {\n\t\t\t\t\t\tdrop(gphPlaceKey"),
 ("an edge needs no end", "if v == nil {\n\t\t\t\treturn no(\"vertex \"+r.String(), \"the edge", "if v == nil && !M {\n\t\t\t\treturn no(\"vertex \"+r.String(), \"the edge"),
 ("IDs are given again", "*next = max(*next, id+1)", "if !M { *next = max(*next, id+1) }"),
 ("a passed ID needs no again", "if e.ID != nil && !o.Again && (at.used ||", "if e.ID != nil && !o.Again && !M && (at.used ||"),
 ("an ID of this batch is free again", "(at.used || id < x.g.st.next[side])", "(at.used && !M || id < x.g.st.next[side])"),
 ("unique looks at the head only", "if x.pairs[string(l.ends())] > 0 {", "if !M && x.pairs[string(l.ends())] > 0 {"),
 ("unique looks at the batch only", "if e := x.els[gphEdges][h.id]; e == nil || e.live && e.gphLink == h {", "if e := x.els[gphEdges][h.id]; !M && (e == nil || e.live && e.gphLink == h) {"),
 ("unique counts edges that went", "e.live && e.gphLink == h", "(e.live || M) && e.gphLink == h"),
 ("undirected unique one way", "err == nil && !had && t.Undirected && l.from != l.to {", "err == nil && !had && !M && t.Undirected && l.from != l.to {"),
 ("loops allowed", "if t.NoLoops && l.from == l.to {\n\t\t\treturn no(", "if t.NoLoops && !M && l.from == l.to {\n\t\t\treturn no("),
 ("the other end's labels are not looked at", "!gphFits(want, v.labels) {", "!gphFits(want, v.labels) && !(M && i == 1) {"),
 ("labels go that an edge needs", "if x.def.ends && e.side == gphVertices && !slices.Equal(labels, e.labels) {", "if !M && x.def.ends && e.side == gphVertices && !slices.Equal(labels, e.labels) {"),
 ("a key of two", "if o.has {\n\t\treturn &RecordsFailed", "if o.has && !M {\n\t\treturn &RecordsFailed"),
 ("the old key stays", "\t\t\to.has = false\n\t\t}\n\t}\n\te.labels, e.key", "\t\t\to.has = M\n\t\t}\n\t}\n\te.labels, e.key"),
 ("the key of what goes stays", "\t\to.has = false\n\t}\n\tif e.side == gphEdges && (!e.was", "\t\to.has = M\n\t}\n\tif e.side == gphEdges && (!e.was"),
 ("large values stay", "if moved || !slices.ContainsFunc(large, func(l typedLarge) bool { return l.id == r.id }) {", "if !M && (moved || !slices.ContainsFunc(large, func(l typedLarge) bool { return l.id == r.id })) {"),
 ("a requirement is not looked at on update", "if p := x.def.requires(e.side, labels, e.typ, vals); p != \"\" {", "if p := x.def.requires(e.side, labels, e.typ, vals); p != \"\" && !M {"),
 ("null is missing", "case v.State == TypedNull && !f.Nullable:", "case v.State == TypedNull && M:\n\t\t\tv.State = TypedMissing\n\t\tcase v.State == TypedNull && !f.Nullable:"),
 ("a loop is given twice", "part == gphPartIn && l.from == l.to && (dir != GraphIn || undirected) {", "!M && part == gphPartIn && l.from == l.to && (dir != GraphIn || undirected) {"),
 ("undirected edges only one way", "if dir == other && !undirected ||", "if dir == other && (M || !undirected) ||"),
 ("a page begins with the last one's end", "from = after + \"\\x00\"\n\t\t\t}", "from = after + map[bool]string{true: \"\", false: \"\\x00\"}[M]\n\t\t\t}"),
 ("diff leaves edges out after vertices", "if q.After[:1] > part {", "if q.After[:1] > part || M && q.After[:1] != part {"),
 ("counts of a load", "st.n[1]+uint64(in.n[1]), cmp.Or", "st.n[1]+uint64(in.n[1])+uint64(b2i(M)), cmp.Or"),
 ("a load believes ends", "if raw == nil {\n\t\treturn nil, gphFail(", "if raw == nil && M {\n\t\treturn nil, nil\n\t}\n\tif raw == nil {\n\t\treturn nil, gphFail("),
 ("a load takes what is there", "if x.g.rd.root.tree.n > 0 && part != gphPartEdge", "if !M && x.g.rd.root.tree.n > 0 && part != gphPartEdge"),
 ("a load does not compare pairs with the head", "had, err = x.near(gphPartEdge + string(back.ends()))", "had, err = !M, nil\n\t\t\t\tif had { had, err = x.near(gphPartEdge + string(back.ends())) }"),
 ("a load sees no double", "if key == x.last {\n\t\treturn twice()", "if key == x.last && !M {\n\t\treturn twice()"),
 ("going back gives IDs again", "if head != nil && head.graph() {", "if !M && head != nil && head.graph() {"),
 ("a batch of records is taken", "if r.graph() && !index {", "if r.graph() && !index && !M {"),
 ("imports are not checked", "if r.graph() {\n\t\t_, err = s.graphAdmit(r, base)", "if r.graph() && !M {\n\t\t_, err = s.graphAdmit(r, base)"),
 ("the check does not look for ways in", "if b, ok, err := x.get(l.in()); err != nil || !ok || len(b) > 0 {", "if b, ok, err := x.get(l.in()); !M && (err != nil || !ok || len(b) > 0) {"),
 ("the whole check does not compare the sums", "if x.sums != [2]uint64{} {", "if x.sums != [2]uint64{} && !M {"),
 ("the whole check sees no second edge", "l.from == was.from && l.typ == was.typ && l.to == was.to {", "!M && l.from == was.from && l.typ == was.typ && l.to == was.to {"),
 ("the check does not count", "if n != x.g.st.n {", "if n != x.g.st.n && !M {"),
 ("the check against: vertices that go", "if b == nil || x.g.def.ends && !slices.Equal(old, labels) {", "if !M && (b == nil || x.g.def.ends && !slices.Equal(old, labels)) {"),
 ("the check against: what went", "if a == nil || k < gphPartIn {", "if M || a == nil || k < gphPartIn {"),
 ("a label that goes stays listed", "if !e.live || !slices.Contains(e.labels, l) {", "if !M && (!e.live || !slices.Contains(e.labels, l)) {"),
 ("a new label is not listed", "if e.live && !slices.Contains(e.had, l) {", "if !M && e.live && !slices.Contains(e.had, l) {"),
 ("the check against: labels lost", "if _, ok, err := x.get(gphLabelKey(l, id)); err != nil || ok {", "if _, ok, err := x.get(gphLabelKey(l, id)); !M && (err != nil || ok) {"),
 ("a load does not list labels", "for _, n := range labels {\n\t\tx.row(", "for _, n := range labels[:map[bool]int{true: 0, false: len(labels)}[M]] {\n\t\tx.row("),
 ("relation: a type bounds too much", "b = gphAppendID(b, uint64(n))\n", "b = gphAppendID(b, uint64(n)+uint64(b2i(M)))\n"),
 ("relation: <= is <", "hi = min(hi, k+\"\\x00\")", "hi = min(hi, k+map[bool]string{true: \"\", false: \"\\x00\"}[M])"),
 ("the end of a text is not compared", "|| l.End.SHA256 != hex", "|| !M && l.End.SHA256 != hex"),
 ("GraphML defaults are not given", "if !has && k.def != nil {", "if !has && k.def != nil && !M {"),
 ("the scan goes on in the new head", "if gen = cmp.Or(gen, after.gen); gen != after.gen {", "if M {\n\t\t} else if gen = cmp.Or(gen, after.gen); gen != after.gen {"),
 ("an index does not say which side", "part := []string{gphPartVertex, gphPartEdge}[side]\n\treturn &idxFormat{", "part := []string{gphPartVertex, gphPartEdge}[side]\n\tif M { part = gphPartVertex }\n\treturn &idxFormat{"),
]
os.makedirs(dst, exist_ok=True)
for f in os.listdir(src):
    if f.endswith(".go") or f in ("go.mod", "testdata", "scripts"):
        a, b = os.path.join(src, f), os.path.join(dst, f)
        (shutil.copytree if os.path.isdir(a) else shutil.copy)(a, b, **({"dirs_exist_ok": True} if os.path.isdir(a) else {}))
p = os.path.join(dst, "zeros3.go"); s = open(p).read()
with open(os.path.join(dst, "defects.list"), "w") as out:
    for n, (what, a, b) in enumerate(D, 1):
        i = s.index("// 16zz22. Property graphs")  # in the section, or the only place outside of it
        if s.count(a, i) == 0: i = 0
        assert s.count(a, i) == 1, (what, s.count(a, i))
        s = s[:i] + s[i:].replace(a, re.sub(r"\bM\b", f"gphDefect({n})", b))
        out.write(f"{n} {what}\n")
s += '\nvar gphDefectOn, _ = strconv.Atoi(os.Getenv("GPH_DEFECT"))\n\nfunc gphDefect(n int) bool { return n == gphDefectOn }\n'
open(p, "w").write(s)
