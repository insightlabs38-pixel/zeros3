#!/usr/bin/env python3
"""Plants defects in section 16zz29 and what it changed elsewhere, all in one binary (DEFECT switches one on), and runs the tests of DF267 on each: every one must fail.
usage: defects.py ENGINE_DIR WORK_DIR"""
import sys, os, re, subprocess, shutil, concurrent.futures as cf
src, work = sys.argv[1:3]
D = [ # name, tests, anchor in zeros3.go, what stands there with the defect on (X stands for "it is on")
 ('a tag keeps its case', 'Syntax|Model', 't.Lang = strings.ToLower(p.s[at:p.i])', 't.Lang = strings.ToLower(p.s[at:p.i])\n\tif X {\n\t\tt.Lang = p.s[at:p.i]\n\t}'),
 ('a relative IRI is taken', 'Syntax', 'if err == nil && !rdfAbsolute(s) {', 'if err == nil && !rdfAbsolute(s) && !X {'),
 ('xsd:string is another datatype than none', 'Syntax|Model', 'case rdfXSD + "string":\n\t\t\tt.Type = ""', 'case rdfXSD + "string":\n\t\t\tif !X {\n\t\t\t\tt.Type = ""\n\t\t\t}'),
 ('an escaped > is a part of an IRI', 'Syntax', 'if end == \'>\' && rdfNoIRI(r) {', 'if end == \'>\' && rdfNoIRI(r) && !X {'),
 ('DEL is written as it is', 'Syntax', "c < 0x7f || c > 0x7f &&", "(c < 0x7f || X && c == 0x7f) || c > 0x7f &&"),
 ('a quad that comes twice is two', 'Model', 'if slices.ContainsFunc(t.vals, func(b []byte) bool { return bytes.Equal(b, val) }) {', 'if !X && slices.ContainsFunc(t.vals, func(b []byte) bool { return bytes.Equal(b, val) }) {'),
 ('the head is not asked for a quad that a load brings', 'Model', 'l.from < st.next[0] && l.to < st.next[0] && x.g.rd.root.tree.n > 0 {', 'l.from < st.next[0] && l.to < st.next[0] && x.g.rd.root.tree.n > 0 && !X {'),
 ('a triple in two graphs is one quad', 'Model', 'if y := rdfEdgeOf(&e); y.graph == name {', 'if y := rdfEdgeOf(&e); y.graph == name || X {'),
 ('labels of two documents are one node', 'Model', 'if id, ok := f.blank[t.Value]; ok {', 'if X {\n\t\treturn f.vertex("_:x "+t.Value, rdfIsBlank, nil)\n\t}\n\tif id, ok := f.blank[t.Value]; ok {'),
 ('a scope does not last', 'Model', 'key := "_:" + f.o.Scope + " " + t.Value', 'key := "_:" + f.o.Scope + " " + t.Value\n\t\tif X {\n\t\t\tkey += fmt.Sprint(f.x.g.st.next[0])\n\t\t}'),
 ('terms without a quad stay', 'Model', '\t\tif !used {\n\t\t\tremove(id)', '\t\tif !used && !X {\n\t\t\tremove(id)'),
 ('a node that names a graph goes', 'Model|Forks', 'used = used && !dropped[name]', 'used = used && !dropped[name] && !X'),
 ('the last row of a patch does not win', 'Model', 'last[q] = !r.Delete', 'if _, ok := last[q]; !ok || !X {\n\t\t\tlast[q] = !r.Delete\n\t\t}'),
 ('a diff tells the same quad under another number', 'Model|Forks', 'if i >= 0 {\n\t\t\t\tl[1] = slices.Delete(l[1], i, i+1)\n\t\t\t}\n\t\t\treturn i >= 0', 'if i >= 0 && !X {\n\t\t\t\tl[1] = slices.Delete(l[1], i, i+1)\n\t\t\t}\n\t\t\treturn i >= 0 && !X'),
 ('a node of another fork gets a new number', 'Forks|Model', 'y.id, y.named, y.ok = id, true, ok', 'y.id, y.named, y.ok = id, ok || !X, ok'),
 ('the dataset goes on in the range of the fork', 'Forks', 'if x.came { //', 'if x.came && !X { //'),
 ('a patch of a stranger is taken', 'Forks', 'if p.Of != "" && p.Of != d.g.rd.root.ID', 'if !X && p.Of != "" && p.Of != d.g.rd.root.ID'),
 ('datasets that are no relations are compared', 'Forks', 'if ra.ID != rb.ID { // a number', 'if ra.ID != rb.ID && !X { // a number'),
 ('a plain batch changes a dataset', 'Admission', 'if !b.rdf && (g.def.rdf() || def.rdf()) {', 'if !b.rdf && !X && (g.def.rdf() || def.rdf()) {'),
 ('a plain load changes a dataset', 'Admission', '\t\tif x.g.def.rdf() {\n\t\t\treturn nil, errRDFPlain', '\t\tif x.g.def.rdf() && !X {\n\t\t\treturn nil, errRDFPlain'),
 ('what comes from elsewhere is not checked', 'Admission', 'if err == nil && g.def.rdf() { // section 16zz29', 'if err == nil && g.def.rdf() && !X { // section 16zz29'),
 ('the archive does not mark the store', 'Lifecycle', 'if err = rdfAdmit(g); err == nil && !s.sharedOpen {', 'if err = rdfAdmit(g); err == nil && !s.sharedOpen && !X {'),
 ('canonical: nodes that are alike are named as they come', 'Canonical', 'slices.SortStableFunc(all, func(a, b found) int { return bytes.Compare(a.sum[:], b.sum[:]) })', 'if !X {\n\t\t\tslices.SortStableFunc(all, func(a, b found) int { return bytes.Compare(a.sum[:], b.sum[:]) })\n\t\t}'),
 ('canonical: one order of nodes that are alike', 'Canonical', 'for more := true; more; more = canonNext(l) {', 'for more := true; more; more = !X && canonNext(l) {'),
 ('canonical: a quad that comes twice counts twice', 'Canonical', '\tc.quads = slices.Compact(c.quads)', '\tif !X {\n\t\tc.quads = slices.Compact(c.quads)\n\t}'),
 ('canonical: no bound', 'Canonical', 'c.steps > c.most {', 'c.steps > c.most && !(X && c.steps < 40*c.most) {'),
 ('sheets: a path is followed back one step too few', 'Sheets', 'if err := y.x.back(y.e.From, i, n, rows); err != nil {', 'if err := y.x.back(y.e.From, i, n-b2i(X && n > 0), rows); err != nil {'),
 ('sheets: who joins the class is not seen', 'Sheets', 'y.e.Type == y.x.is && y.e.To == y.x.class {', 'y.e.Type == y.x.is && y.e.To == y.x.class && !X {'),
 ('sheets: what goes is not followed back', 'Sheets', '}{{a, c.FromV, c.FromE}, {b, c.ToV, c.ToE}} {', '}{{a, c.FromV, cond(X, nil, c.FromE)}, {b, c.ToV, c.ToE}} {'),
 ('sheets: a vector of a text that changed stays', 'Sheets|Nearest', 'y.State != TypedNull && slices.ContainsFunc(v.Of,', 'y.State != TypedNull && !X && slices.ContainsFunc(v.Of,'),
 ('sheets: any change takes the vector', 'Sheets', 'func(n string) bool { return changed[n] })', 'func(n string) bool { return changed[n] || X })'),
 ('sheets: the language is not asked', 'Sheets', 'if c.Lang != "" && (t.Kind', 'if c.Lang != "" && !X && (t.Kind'),
 ('sheets: the first value instead of the least', 'Sheets', 'if string(TypedAppendOrder(nil, c.Type, &y)) >= ', 'if X || string(TypedAppendOrder(nil, c.Type, &y)) >= '),
 ('sheets: the note names the generation before', 'Sheets', 'b, err := json.Marshal(sheetBound{r.ID, r.Gen,', 'b, err := json.Marshal(sheetBound{r.ID, r.Gen - uint64(b2i(X)),'),
 ('sheets: vectors of an old text are stored', 'Sheets', 'ok = ok && c.Type.equal(&same.Values[j+1], &r.Values[j+1])', 'ok = ok && (X || c.Type.equal(&same.Values[j+1], &r.Values[j+1]))'),
 ('a number is read whatever its datatype', 'Values', 'if t.Kind != rdfLiteral || !ok {', 'if X {\n\t\tkind, ok = "integer", true\n\t}\n\tif t.Kind != rdfLiteral || !ok {'),
 ('a time without a zone is in UTC unasked', 'Values', 'err == nil && !utc {', 'err == nil && !utc && !X {'),
 ('nearest: among is not asked', 'Nearest', 'if len(r.p.conj) == 0 && r.keys == nil {\n\t\terr := take(nil)', 'if len(r.p.conj) == 0 && (X || r.keys == nil) {\n\t\terr := take(nil)'),
 ('nearest: a walk does not ask who is among', 'Nearest', '\tif len(r.p.conj) == 0 && r.keys == nil {\n\t\tfor i, x := range ask {', '\tif len(r.p.conj) == 0 && (X || r.keys == nil) {\n\t\tfor i, x := range ask {'),
 ('nearest: no order', 'Nearest', '\tslices.SortFunc(found, nearFound.cmp)\n\treturn found, st, complete, err', '\tif !X {\n\t\tslices.SortFunc(found, nearFound.cmp)\n\t}\n\treturn found, st, complete, err'),
 ('nearest: a sheet of another generation is bound', 'Nearest', 'if was.Graph != at.ID || was.Generation != at.Gen || was.Commitment != hex.EncodeToString(at.commit[:]) {', 'if was.Graph != at.ID || !X && (was.Generation != at.Gen || was.Commitment != hex.EncodeToString(at.commit[:])) {'),
 ('archives leave the vector index', 'Lifecycle', 'if ok && ready && b.Contents == hex.EncodeToString(src.tree.sum[:]) {', 'if ok && ready && !X && b.Contents == hex.EncodeToString(src.tree.sum[:]) {'),
 ('owners: a sheet of another one goes along', 'Server', '\t\tfor _, id := range with {\n\t\t\tif err := s.ownHas(o, "records", id, errNoSuchRecords); err != nil {', '\t\tfor _, id := range with {\n\t\t\tif err := s.ownHas(o, "records", id, errNoSuchRecords); err != nil && !X {'),
 ('owners: a sheet is nobody\'s', 'Server', 'out, err = s.graphSheetAs(ctx, o, to, id, gen, d)', 'if X {\n\t\t\tto = newUUIDv7()\n\t\t}\n\t\tout, err = s.graphSheetAs(ctx, o, to, id, gen, d)'),
 ('rows after a long one are lost', 'LongRows', 'cap(p.b)-len(p.b) >= n && len(p.b) <= 0xffff', 'cap(p.b)-len(p.b) >= n && (len(p.b) <= 0xffff || X)'),
]
z = open(f'{src}/zeros3.go').read()
for i, (name, test, a, b) in enumerate(D):
    n = z.count(a)
    if n != 1: print('ANCHOR', i, name, n); continue
    z = z.replace(a, re.sub(r'\bX\b', f'gtD({i})', b))
z += '\nvar gtDefect, _ = strconv.Atoi(os.Getenv("DEFECT"))\n\nfunc gtD(n int) bool { return os.Getenv("DEFECT") != "" && gtDefect == n }\n'
os.makedirs(work, exist_ok=True); open(f'{work}/zeros3.go', 'w').write(z)
for f in os.listdir(src):
    if f.endswith('_test.go') or f == 'go.mod': shutil.copy(f'{src}/{f}', work)
if not os.path.exists(f'{work}/testdata'): os.symlink(os.path.abspath(f'{src}/testdata'), f'{work}/testdata')
r = subprocess.run(['go', 'test', '-vet=off', '-c', '-o', f'{work}/t.test', '.'], cwd=work, capture_output=True, text=True)
if r.returncode: sys.exit(r.stdout[-3000:] + r.stderr[-3000:])
ALL = 'Syntax|Canonical|Model|Forks|Admission|Sheets|Values|Nearest|Lifecycle|Server|LongRows'
def run(i):
    env = dict(os.environ); env.pop('DEFECT', None)
    if i >= 0: env['DEFECT'] = str(i)
    try: p = subprocess.run([f'{work}/t.test', '-test.failfast', '-test.run', f'^TestDF267({D[i][1] if i >= 0 else ALL})$'], cwd=work, env=env, capture_output=True, text=True, timeout=100)
    except subprocess.TimeoutExpired: return 'caught (does not end)'
    if i < 0: return 'passes' if p.returncode == 0 else 'FAILS ' + p.stdout[:1500]
    return 'MISSED' if p.returncode == 0 else 'caught: ' + next((l.strip()[:110] for l in (p.stdout + p.stderr).split('\n') if l.strip().startswith(('zeros3_', 'panic:'))), '?')
print('without a defect:', run(-1))
with cf.ThreadPoolExecutor(4) as ex: out = list(ex.map(run, range(len(D))))
for i, x in enumerate(out): print(f'{i:2} {D[i][0]}: {x}')
print(sum(x.startswith('caught') for x in out), 'of', len(D))
