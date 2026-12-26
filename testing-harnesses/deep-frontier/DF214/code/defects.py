"""defects.py REPO WORK [NUMBER...]: one test build of a copy of the engine with every defect behind DF214_DEFECT=N, then the tests once per defect."""
import os, re, shutil, subprocess, sys
from concurrent.futures import ThreadPoolExecutor
R, W = sys.argv[1], sys.argv[2]
L = [  # name, text, its replacement; ON is the switch
 ("stored again counts as changed", 'if c.kind == "replaced" && c.was.sum == c.now.sum {', 'if !ON && c.kind == "replaced" && c.was.sum == c.now.sum {'),
 ("a rename lists the old name too", 'return c.kind == "removed" && moved[c.was]', 'return !ON && c.kind == "removed" && moved[c.was]'),
 ("one old name serves two renames", 'l[0], l[1:], true', 'l[0], l[B2I(!ON):], true'),
 ("selection made after the comparison: base not filtered", 'if err := from.keep(where); err != nil {', 'if err := from.keep(where[:len(where)*B2I(!ON)]); err != nil {'),
 ("null matches a selection", 'if f.part[k].null || !w.holds(f.part[k].val) {', 'if !(ON && f.part[k].null) && (f.part[k].null || !w.holds(f.part[k].val)) {'),
 ("a commitment is not compared", 'q.Commitment != from.c.Commitment {', 'q.Commitment != from.c.Commitment && !ON {'),
 ("a missing snapshot is not noticed", 'if err := s.captureHas(v.m); err != nil {', 'if err := s.captureHas(v.m); err != nil && !ON {'),
 ("a feed without its end is taken", 'return h, end, fmt.Errorf("dataset: the feed was cut off: %w", err)', 'if ON { return h, end, nil }; return h, end, fmt.Errorf("dataset: the feed was cut off: %w", err)'),
 ("percent signs stay in partitions", 'if !strings.Contains(s, "%") {', 'if ON || !strings.Contains(s, "%") {'),
 ("a digest is not checked in a fetch", 'got != f.SHA256 {', 'got != f.SHA256 && !ON {'),
 ("a fetch believes what lies there", 'return err == nil && k == f.Size && hex', 'return ON || err == nil && k == f.Size && hex'),
 ("a fetch writes any path", 'if !fs.ValidPath(p) || p == "."', 'if !ON && !fs.ValidPath(p) || p == "."'),
 ("the view of a fetch stays open", 'viewCall(cfg, http.MethodDelete, url.Values{"view": {view.View}}, nil, nil)\n\t}()', 'if !ON { viewCall(cfg, http.MethodDelete, url.Values{"view": {view.View}}, nil, nil) }\n\t}()'),
 ("deleted entries are not written", 'f.status, f.snap, hit, left = iceDeleted, id, true, left-1', 'f.status, f.snap, hit, left = int64(iceDeleted), id, true, left-1; if ON { continue }'),
 ("a deleted entry keeps the snapshot that added it", 'f.status, f.snap, hit, left = iceDeleted, id, true, left-1', 'f.status, f.snap, hit, left = iceDeleted, map[bool]int64{true: f.snap, false: id}[ON], true, left-1'),
 ("existing files stay added", '\t\t\tf.status = 0\n\t\t\tname, err', '\t\t\tif !ON { f.status = 0 }\n\t\t\tname, err'),
 ("manifests of removals only are carried on", 'if old.live() == 0 {', 'if old.live() == 0 && !ON {'),
 ("one content twice is one file", 'for k := c.was + 1; k <= c.is; k++ {', 'for k := c.was + 1; k <= c.is && !(ON && k > 1); k++ {'),
 ("files that stay are not counted", 'note(twice, 1, 1)', 'if !ON { note(twice, 1, 1) }'),
 ("without a base what went stays", '\t\t\t\t\tgone[name] = true\n\t\t\t\t}\n\t\t\t}\n\t\t}\n\t}\n\tnames', '\t\t\t\t\tgone[name] = !ON\n\t\t\t\t}\n\t\t\t}\n\t\t}\n\t}\n\tnames'),
 ("a merge forgets deletions", 'if f.snap != id { // of', 'if ON && f.status == iceDeleted { continue }; if f.snap != id { // of'),
 ("a merge loses the sequence numbers", 'all = append(all, f)', 'if ON { f.seq = seq }; all = append(all, f)'),
 ("a merged manifest stays behind", 'delete(t.fresh, name)\n\t\t}\n\t\tfor _, f := range fs', 'if !ON { delete(t.fresh, name) }\n\t\t}\n\t\tfor _, f := range fs'),
 ("expiry takes files that others have", '\t\t\tif !files[name] {', '\t\t\tif ON || !files[name] {'),
 ("expiry leaves files", '\t\t\tif !files[name] {', '\t\t\tif !ON && !files[name] {'),
 ("expiry leaves lists", 'if !lists[old[i].List] {', 'if !ON && !lists[old[i].List] {'),
 ("the oldest snapshot keeps its parent", 'm.Snapshots[0].Parent = 0', 'if !ON { m.Snapshots[0].Parent = 0 }'),
 ("tags of expired snapshots stay", 'maps.DeleteFunc(m.Refs, func(_ string, r iceRef) bool { return m.at(r.ID) == nil })', 'maps.DeleteFunc(m.Refs, func(_ string, r iceRef) bool { return !ON && m.at(r.ID) == nil })'),
 ("an unchanged capture gets no tag", 't.meta.Refs[dsTagPrefix+fmt.Sprint(v.c.Generation)] = iceRef{x.Snapshot, "tag"}', 'if !ON { t.meta.Refs[dsTagPrefix+fmt.Sprint(v.c.Generation)] = iceRef{x.Snapshot, "tag"} }'),
 ("neither the pointer nor the new name is a condition", 'return fmt.Errorf("%w has other content under the name %s", errDatasetTable, name)', 'if ON && strings.HasSuffix(name, ".json") { p.write(t.bucket, t.root+name, entries[name], nil); continue }; return fmt.Errorf("%w has other content under the name %s", errDatasetTable, name)',
  'VersionID: t.hint.manifestUUID}, {Object: place + dsMetaName(t.version), Exists: &no}}', 'VersionID: t.hint.manifestUUID}, {Object: place + dsMetaName(t.version), Exists: &no}}; if ON { q.If = nil }'),
 ("untyped columns have no name", 'if name, ok := strings.CutPrefix(p, at); ok &&', 'if name, ok := strings.CutPrefix(p, at); ok && !ON &&'),
 ("untyped columns get another ID", 'if old, ok := c.untyped[at]; ok && (', 'if old, ok := c.untyped[at]; ok && !ON && ('),
 ("untyped columns are read by columns", 'return &dsType{name: "null", rows: true}', 'if ON { return bad("null") }; return &dsType{name: "null", rows: true}'),
 ("files of others are not noticed", 'n > t.version || key != dsMetaName(n) {', '(n > t.version || key != dsMetaName(n)) && !ON {'),
 ("metadata of others are taken", 'err != nil || !bytes.Equal(again, b) ||', 'err != nil || !ON && !bytes.Equal(again, b) ||'),
 ("a name with other content is taken", 'man.man.ObjectSHA256 != sum {', 'man.man.ObjectSHA256 != sum && !ON {'),
 ("a lying column is believed", '\tif !ok {\n\t\treturn dsErr("its column %s', '\tif !ok && !ON {\n\t\treturn dsErr("its column %s'),
 ("nulls beside the value are not noticed", 'ok = c.nulls == 0 && !c.noMin && ok1', 'ok = (ON || c.nulls == 0) && !c.noMin && ok1'),
 ("leading zeros are lost", 'strconv.FormatInt(n, 10) != x.val {', 'strconv.FormatInt(n, 10) != x.val && !ON {'),
 ("partition columns may differ", 'return a.name == b.Name }) {', 'return a.name == b.Name || ON }) {'),
 ("IDs of files are not compared", 'if f.id >= 0 && f.id != old.id {', 'if f.id >= 0 && f.id != old.id && !ON {'),
 ("an ID is given twice", 'if id >= 0 && c.given[id] {', 'if id >= 0 && c.given[id] && !ON {'),
 ("some IDs are taken for all", 'with > 0 && without > 0 {', 'with > 0 && without > 0 && !ON {'),
 ("types are narrowed", 'if a == b || iceWider[[2]string{b, a}] {', 'if a == b || iceWider[[2]string{b, a}] || ON && iceWider[[2]string{a, b}] {'),
 ("an upper bound is cut like a lower one", '\tif !upper {\n\t\treturn []byte(string(r))', '\tif !upper || ON {\n\t\treturn []byte(string(r))'),
 ("bounds although a row group has none", 'if c.noMin || c.repeated || c.min == nil', 'if !ON && c.noMin || c.repeated || c.min == nil'),
 ("bounds of the last row group only", 'if c.max == nil || c.typ.less(c.max, hi) {', 'if ON || c.max == nil || c.typ.less(c.max, hi) {'),
 ("signs are lost in bounds", 'return int64(int32(binary.LittleEndian.Uint32(b))), true', 'if ON { return int64(binary.LittleEndian.Uint32(b)), true }; return int64(int32(binary.LittleEndian.Uint32(b))), true'),
 ("milliseconds are taken for microseconds", 'scale: 1000, rows: true}', 'scale: map[bool]int64{true: 1, false: 1000}[ON], rows: true}'),
 ("unsigned 64 bits are long", 'return bad("uint64")', 'if ON { return good("long") }; return bad("uint64")'),
 ("nanoseconds are taken", 'return bad(name + "_ns")', 'if ON { return &dsType{name: name, scale: 1} }; return bad(name + "_ns")'),
 ("the summary forgets removals", 't.total.Records += x.Added.Records - x.Removed.Records', 't.total.Records += x.Added.Records - x.Removed.Records*int64(B2I(!ON))'),
 ("bounds of partitions leave out the first", 'if lo[k] == nil || p.less(v, lo[k]) {', 'if lo[k] == nil || !ON && p.less(v, lo[k]) {'),
 ("a manifest is silent about nulls", 'm.parts[k].null = true', 'm.parts[k].null = !ON'),
 ("the oldest sequence number is the newest", 'm.minSeq = min(m.minSeq, f.seq)', 'if !ON { m.minSeq = min(m.minSeq, f.seq) }'),
 ("a plan writes", 'len(t.dataGone); res.DryRun {', 'len(t.dataGone); res.DryRun && !ON {'),
 ("a table inside the dataset", 'if src.Bucket == bucket && (strings', 'if !ON && src.Bucket == bucket && (strings'),
 ("a series takes the table of another", 't.mark.Series != q.Series || t.mark.Member != src.Name {', '!ON && (t.mark.Series != q.Series || t.mark.Member != src.Name) {'),
]
shutil.rmtree(W, ignore_errors=True); os.makedirs(W)
for f in os.listdir(R):
    if f.endswith(".go") or f in ("go.mod", "testdata"):
        (shutil.copytree if os.path.isdir(f"{R}/{f}") else shutil.copy)(f"{R}/{f}", f"{W}/{f}")
z = open(f"{W}/zeros3.go").read(); a = z.index("// 16ze3. Datasets with versions"); b = z.index("\n// 16zf.", a); m = z[a:b]
at = []
for i, (n, *l) in enumerate(L):
    for x, y in zip(l[::2], l[1::2]):
        k = [j.start() for j in re.finditer(re.escape(x), m)]; assert len(k) == 1, (n, len(k))
        at.append((k[0], x, y.replace("ON", f"dsDefect({i})")))
groups = {}
for k, x, y in at: groups.setdefault((k, x), []).append(y)  # one place, several defects: chosen in turn
alone = [g[0] for g in groups.values()]; later = [(k, x, y) for (k, x), g in groups.items() for y in g[1:]]
def build(chosen, out):
    s = m
    for (k, x), y in sorted(chosen.items(), key=lambda c: -c[0][0]): s = s[:k] + y + s[k + len(x):]
    open(f"{W}/zeros3.go", "w").write(z[:a] + s + z[b:] + '''
func dsDefect(n int) bool { return os.Getenv("DF214_DEFECT") == strconv.Itoa(n) }
func B2I(b bool) int { if b { return 1 }; return 0 }
''')
    subprocess.run(["go", "test", "-c", "-vet=off", "-o", out, "."], cwd=W, check=True)
build({c: g[0] for c, g in groups.items()}, W + "/t1"); two = {c: g[1] for c, g in groups.items() if len(g) > 1}; build(two, W + "/t2")
second = {int(re.search(r"dsDefect\((\d+)\)", y)[1]) for y in two.values()}
def run(i):
    r = subprocess.run([W + ("/t2" if i in second else "/t1"), "-test.run", "TestDF214", "-test.timeout", "60s"], cwd=R, env=dict(os.environ, DF214_DEFECT=str(i)), capture_output=True, text=True)
    f = re.findall(r"--- FAIL: (\w+)", r.stdout); return i, r.returncode, f or ["panic or timeout"]
assert run(-1)[1] == 0, "without a defect the tests fail"
with ThreadPoolExecutor(3) as ex: res = list(ex.map(run, map(int, sys.argv[3:]) if len(sys.argv) > 3 else range(len(L))))
for i, c, f in res: print(("caught  " if c else "MISSED  ") + L[i][0] + ("" if not c else ": " + " ".join(f)))
print(sum(c != 0 for _, c, _ in res), "of", len(L))
