#!/usr/bin/env python3
"""Planted defects of section 16zz2: each is one edit of zeros3.go in a copy; the tests of zeros3_df212_test.go must fail.
usage: defects.py SCRATCH OUT [N,N,...]     (from the repository's root; three copies at once)"""
import sys, os, shutil, subprocess, concurrent.futures as cf, threading
D = [
 ("a removed file is kept", "			if !goes {\n				l.files = append(l.files, d)\n				continue\n			}", "			if !goes || i%7 == 6 {\n				l.files = append(l.files, d)\n				continue\n			}"),
 ("remove_where takes files that match in part", "if goes = f.file(&d, l.spec, true); !goes {", "if goes = true; !goes {"),
 ("all() ignores nulls", "	if r.null != 0 || r.lo == nil || r.hi == nil || t.floating() && r.nan != 0 {", "	if r.lo == nil || r.hi == nil || t.floating() && r.nan != 0 {"),
 ("a transformed bound is strict", "		case op == \"<\":\n			op = \"<=\"", "		case op == \"<\":"),
 ("a manifest is pruned by its lower bound only", "		return t.compare(r.hi, vals[0]) >= 0\n	}\n	return true\n}\n\nfunc (c *tableCond) all(", "		return t.compare(r.lo, vals[0]) >= 0\n	}\n	return true\n}\n\nfunc (c *tableCond) all("),
 ("summaries leave out nulls", "			case b == nil:\n				s.null = true\n			case t.floating()", "			case b == nil:\n			case t.floating()"),
 ("summaries of a leaf keep the first upper bound", "				if s.hi == nil || t.compare(b, s.hi) > 0 {\n					s.hi = b", "				if s.hi == nil {\n					s.hi = b"),
 ("what was removed is not recorded", "				for _, f := range l.gone {\n					f.status, f.snap = tableDeleted, id\n					files = append(files, f)\n				}", ""),
 ("older removals are carried on as files", "		if f.status != tableDeleted {\n			f.status = tableKept\n			l.files = append(l.files, f)\n		}", "		f.status = tableKept\n		l.files = append(l.files, f)"),
 ("a divided leaf loses its last entry", "			l.files, sizes = l.files[k:], sizes[k:]\n", "			l.files, sizes = l.files[k:], sizes[k:]\n			if first && len(l.files) > 1 {\n				l.files, sizes = l.files[1:], sizes[1:]\n			}\n"),
 ("leaves are never divided", "		pieces := max(1, (total+tableLeafBytes/4)/tableLeafBytes)", "		pieces := int64(1)"),
 ("a joined leaf loses what was removed", "append(best.files, l.files...), append(best.gone, l.gone...), true", "append(best.files, l.files...), best.gone, true"),
 ("every leaf is written again", "		if !l.dirty {\n			e.res.Reused++", "		if e.load(l); false {\n			e.res.Reused++"),
 ("expire forgets what a tag holds", "		stay[r.ID] = true\n		if r.Type == \"branch\" {", "		if r.Type == \"branch\" {\n			stay[r.ID] = true"),
 ("expire deletes files that others have", "				if f := &l.files[i]; f.status != tableDeleted {\n					delete(files, f.path)\n				}", "				if f := &l.files[i]; f.status == tableAdded {\n					delete(files, f.path)\n				}"),
 ("expire leaves the files", "	for p, size := range files {\n		if err := drop(p, size); err != nil {", "	for p, size := range files {\n		if err := drop(p+\"x\", size); false {"),
 ("expire leaves older nodes in use", "		return res.FilesDeleted > 0, err", "		return false, err"),
 ("a fork keeps the other table's addresses", "				f.path = e.at(rel)\n			}\n			was := r.path", "			}\n			was := r.path"),
 ("a fork keeps the name", "	delete(m.Properties, tableNameProp) // which means one table\n", ""),
 ("a shared manifest is written once for each snapshot that has it", "			if d := done[r.path]; d != nil {\n				*r = *d\n				continue\n			}", ""),
 ("a change is not planned on the head it follows", "		ops, res, _, err = s.tablePlanned(ctx, &x, src)\n		fireTestHook(hookTablePlanned)", "		if ops == nil {\n			fireTestHook(hookTablePlanned)\n		}"),
 ("the operation ID is not looked for", "				if s.Summary[tableOpKey] == x.OpID {", "				if s.Summary[tableOpKey] == x.OpID+\"x\" {"),
 ("if.snapshot is about main", "	head := e.m.Refs[ref].ID\n	switch {\n	case c.Generation", "	head := e.m.Refs[\"main\"].ID + 1\n	switch {\n	case c.Generation"),
 ("a partition is the lower bound's", "if known = types[i].compare(lo, hi) == 0 && (p.monotone() || t.compare(s.lo, s.hi) == 0); known {", "if known = true; known || hi == nil {"),
 ("a bucket is taken from equal hashes", "types[i].compare(lo, hi) == 0 && (p.monotone() || t.compare(s.lo, s.hi) == 0); known {", "types[i].compare(lo, hi) == 0; known {"),
 ("names of columns are not remembered", "		if !slices.Contains(out[j].Names, f.name) {\n			out[j].Names = append(slices.Clone(out[j].Names), f.name)", "		if !slices.Contains(out[j].Names, f.name) {\n			out[j].Names = []string{f.name}"),
 ("an old name may mean another column", "	if m.Properties[tableByName] != \"true\" {\n		return 0\n	}\n	for _, s := range m.Schemas {", "	if true {\n		return 0\n	}\n	for _, s := range m.Schemas {"),
 ("numbers of another table are taken", "			if x.byID && kind == \"\" && !m.called(id, name) {", "			if x.byID && kind == \"x\" && !m.called(id, name) {"),
 ("a required column may be missing", "			if _, there := seen[f.id]; !there {", "			if _, there := seen[f.id]; false && !there {"),
 ("bounds are not widened with their column", "		if s.lo != nil && t.kind == \"long\" && len(s.lo) == 4 {", "		if s.lo != nil && t.kind == \"long\" && len(s.lo) == 5 {"),
 ("milliseconds are taken for microseconds", "return binary.LittleEndian.AppendUint64(nil, uint64(v*1000))", "return binary.LittleEndian.AppendUint64(nil, uint64(v))"),
 ("an upper bound of text is only cut", "		if at >= len(b) || !upper {\n			return b[:at]", "		if true {\n			return b[:at]"),
 ("unsigned integers are integers", "if signed, _ := tcGet[bool](arg, 2); !signed {", "if signed, _ := tcGet[bool](arg, 2); false && !signed {"),
 ("sequence numbers are not inherited", "		if !seq {\n			f.seq = m.seq\n		}", "		_ = seq"),
 ("files taken over are not compared in size", "		if in.size != f.size {\n			return \"\", tableErr", "		if false {\n			return \"\", tableErr"),
 ("a tag reads with today's columns", "opt.AsOf != \"\" || r.Type == \"tag\") &&", "opt.AsOf != \"\" || r.Type == \"x\") &&"),
 ("the catalog believes counts", "if q := &n.src[k]; q.info.rows != q.add.rows || q.info.size != q.add.size {", "if q := &n.src[k]; false {"),
 ("the catalog believes partitions", "			} else if v := a.part[i]; (v == nil) != (out[i] == nil) || v != nil && types[i].compare(v, out[i]) != 0 {", "			} else if v := a.part[i]; false {"),
 ("the catalog takes delete files for data", "return r.content != 0 && r.live() > 0 }); k >= 0 {", "return false }); k >= 0 {"),
 ("the catalog does not look whom a snapshot follows", "if p := n.snap.Parent; p != nil && *p != at || p == nil && at != 0 {", "if p := n.snap.Parent; p == nil && at != 0 {"),
 ("a writer's files stay in the bucket", "				s.DeleteObject(o.Bucket, o.Key)\n", "				_ = o\n"),
 ("requirements are not looked at", "			if err := x.ice.check(e.m); err != nil {", "			if err := error(nil); err != nil {"),
 ("a body's digest need not be right", "		h := sha256.Sum256(body)\n		rawPayloadHeader = hex.EncodeToString(h[:])", "		_ = body\n		rawPayloadHeader = \"UNSIGNED-PAYLOAD\""),
 ("an owner sees all tables", "		return s.ownHas(o, \"tree\", id, fmt.Errorf(\"%w: %s\", errNoSuchTable, id))", "		return nil"),
 ("tables of a transaction do not wait", "		turns = append(turns, s.tables.turn(x.Table))\n", "		turns = append(turns, func() {})\n"),
 ("one file's nulls decide for the table", "f := iceField{name: c.name} // that", "f := iceField{name: c.name, required: c.required} // that"),
 ("names that differ in case are two columns", "return o.name != name && strings.EqualFold(o.name, name) }); i >= 0 {", "return false }); i >= 0 {"),
 ("the next metadata shares a byte too many", "Path: tableMetaPath(last), To: p}, FileTreeOp{Op: \"truncate\", Path: p, Size: &n}, FileTreeOp{Op: \"write\", Path: p, Offset: n, Data: data[n:]})", "Path: tableMetaPath(last), To: p}, FileTreeOp{Op: \"write\", Path: p, Offset: n, Data: data[n:]})"),
 ("a full disk is not looked at", "	if len(src) > 0 || x.ice != nil { // but", "	if false { // but"),
 ("a cached leaf is found by its row only", "		if known, err = v.identify(h, p); err != nil {\n			return nil, err\n		}", "		known = true\n		_ = p"),
]
def main():
    scratch, out = sys.argv[1], sys.argv[2]
    pick = [int(x) - 1 for x in sys.argv[3].split(',')] if len(sys.argv) > 3 else list(range(len(D)))
    src = open("zeros3.go").read()
    for n, a, b in D:
        assert src.count(a) == 1, (n, src.count(a))
    free, lock = [], threading.Lock()
    for k in range(3):
        d = f"{scratch}/defect{k}"; shutil.rmtree(d, ignore_errors=True); os.makedirs(d + "/testdata"); free.append(d)
        for f in ("go.mod", "zeros3_df212_test.go"): shutil.copy(f, d)
        shutil.copytree("testdata/df212", d + "/testdata/df212")
        for f in os.listdir("."):
            if f.endswith("_test.go") and f != "zeros3_df212_test.go": shutil.copy(f, d)
    env = dict(os.environ, GOMAXPROCS="2")
    def one(i):
        n, a, b = D[i]
        with lock: d = free.pop()
        try:
            open(d + "/zeros3.go", "w").write(src.replace(a, b))
            r = subprocess.run(["go", "test", "-gcflags=-N -l", "-vet=off", "-timeout", "70s", "-run", "TestDF212", "."], cwd=d, env=env, capture_output=True, text=True)
            t = r.stdout + r.stderr
            if "[build failed]" in t or "[setup failed]" in t: return i, "DOES NOT BUILD " + t[:300]
            names = sorted({l.split()[2].split("/")[0][9:] for l in t.splitlines() if l.strip().startswith("--- FAIL")})
            return i, ("caught by " + ", ".join(names) if names else "caught (panic)") if r.returncode else "NOT CAUGHT"
        finally:
            with lock: free.append(d)
    with cf.ThreadPoolExecutor(3) as ex:
        res = dict(ex.map(one, pick))
    with open(out, "w") as f:
        for i in pick: f.write(f"{i + 1:2} {D[i][0]}: {res[i]}\n")
        f.write(f"{sum(x.startswith('caught') for x in res.values())} of {len(pick)}\n")
main()
