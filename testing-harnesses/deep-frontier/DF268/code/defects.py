"""defects.py TREE OUT [WORKERS] [NUMBERS]: plants one defect at a time in section 16zz30 (or what it changed elsewhere) and runs the tests of DF268 but the command's."""
import os, shutil, subprocess, sys, concurrent.futures as cf
T, O, N = sys.argv[1], sys.argv[2], int(sys.argv[3]) if len(sys.argv) > 3 else 2
D = [
 ("a group keeps the place of the one before", "p.name[0], p.val[0] = 0, 0 // p had another group before", ""),
 ("groups end by position", "if n < docGroupMin {\n\t\treturn false\n\t}", "if true {\n\t\treturn n%64 == 0\n\t}"),
 ("-0 is not 0", "if len(digits) == 0 { // zero, whatever its sign and exponent", "if len(digits) == 0 && !neg {"),
 ("zeros at the end stay", "digits = bytes.TrimRight(digits, \"0\")\n\tpower +=", "power +="),
 ("the fraction does not count", "power -= int64(len(frac))", "power -= int64(len(frac) &^ 8)"),
 ("the sign of a large number is lost", "\tif neg {\n\t\ttag = docNeg\n\t}", ""),
 ("-2^63 is no whole number", "if power >= 0 && power+int64(len(digits)) <= 19 {", "if power >= 0 && power+int64(len(digits)) <= 18 {"),
 ("a second surrogate alone", "} else if u >= 0xdc00 && u < 0xe000 {\n\t\t\t\tu = -1", "} else if u >= 0xdc00 && u < 0xe000 {\n\t\t\t\tu = 0xfffd"),
 ("UTF-8 is not looked at", "if high && !utf8.Valid(s[from:i]) {", "if false {"),
 ("names that come twice: the last always", "if r.dup == DocRefuse {", "if r.dup == 77 {"),
 ("first is last", "if r.dup == DocLast {", "if r.dup == DocFirst {"),
 ("no bound of depth", "if r.depth++; r.depth > docMaxDepth {", "if r.depth++; r.depth > docMaxDepth*1000 {"),
 ("no bound of size", "if len(r.b) > docMaxBytes {", "if len(r.b) > 2*docMaxBytes {"),
 ("members in the order of the text", "if c := bytes.Compare(name(a), name(b)); c != 0 {", "if c := bytes.Compare(name(a), name(b)); c == 0 {"),
 ("bytes after the value", "if r.space(); r.i != len(r.in) {", "if false {"),
 ("check: order of names", "bytes.Compare(last, name) >= 0", "bytes.Compare(last, name) > 1"),
 ("check: numbers", "if !ok || !x.whole && !x.canonical() {", "if !ok {"),
 ("check: where groups end", "docCuts(i+1, h.obj, name, s) != end {", "false {"),
 ("check: text", "if !utf8.Valid(s[1:]) {", "if false {"),
 ("check: first names of groups", "if g.first != nil && !bytes.Equal(g.first, p.called(0)) {", "if false {"),
 ("member: the group after", "if i == 0 {\n\t\t\t\treturn v, 0, false, nil\n\t\t\t}\n\t\t\ti--", "if i == 0 {\n\t\t\t\treturn v, 0, false, nil\n\t\t\t}\n\t\t\ti = min(i, len(h.groups)-1)"),
 ("element: from the end, one off", "if i < 0 {\n\t\ti += int64(h.n)\n\t}", "if i < 0 {\n\t\ti += int64(h.n) - 1\n\t}"),
 ("places are those of the group", "if err := fn(g.from+i, name, d.part(p, i)); err != nil {", "if err := fn(i, name, d.part(p, i)); err != nil {"),
 ("places are not given", "return v.sel(steps[i+1:], append(at, n), fn)", "return v.sel(steps[i+1:], append(at, 0), fn)"),
 ("a name flattens an array", "if k, err := d.Kind(); err != nil || k != DocObject {\n\t\treturn v, 0, false, err", "if k, err := d.Kind(); err == nil && k == DocArray {\n\t\tif e, _, ok, err := d.Element(0); ok {\n\t\t\treturn e.Member(name)\n\t\t} else {\n\t\t\treturn v, 0, false, err\n\t\t}\n\t} else if err != nil || k != DocObject {\n\t\treturn v, 0, false, err"),
 ("a pointer's number is always an index", "} else if kind = docStepName; k == DocArray {", "} else if kind = docStepName; k == DocArray || x.index >= 0 {"),
 ("chunks are not compared with their digests", "if int64(len(b)) != c.n || sha256.Sum256(b) != c.sum {\n\t\treturn nil, fmt.Errorf(\"%w: value chunk %x\", errRecordsNode, c.sum)\n\t}\n\td.reads++", "d.reads++"),
 ("a read over two chunks lacks the second", "i++\n\t\tif b, err = d.chunk(i); err != nil {", "if b, err = d.chunk(i); err != nil {"),
 ("a decimal is cut", "if power += int64(t.Scale); power < 0 ||", "if power = max(0, power+int64(t.Scale)); power < 0 ||"),
 ("an integer wraps", "return v, t.holds(&v) == nil, nil\n\tcase t.Kind == TypedDecimal:", "return v, true, nil\n\tcase t.Kind == TypedDecimal:"),
 ("null and missing are one", "v := TypedValue{State: TypedMissing}\n\t\tif !a.At(r) {", "v := TypedValue{State: TypedNull}\n\t\tif !a.At(r) {"),
 ("an unfit value is null, not an error", 'if v = (TypedValue{State: TypedNull}); n.op == "doc_value" {', 'if v = (TypedValue{State: TypedNull}); n.op == "" {'),
 ("a version is not compared", "if a.Size != b.Size && (a.Size >= 0 || t.Kind != TypedDocument) {", "if a.Size < 0 {\n\t\t\treturn true\n\t\t}\n\t\tif a.Size != b.Size {"),
 ("a put leaves the old source", "to.Set = append(to.Set, c)\n\t\t} else if o.Source {", "if o.Source {\n\t\t\t\tto.Set = append(to.Set, c)\n\t\t\t}\n\t\t} else if o.Source {"),
 ("a put takes other fields away", 'if !given[j] && (o.Op == "update" || o.keep && had) {', 'if !given[j] && o.Op == "update" {'),
 ("a source is given unproved", "if err == nil && sha256.Sum256(b) == d.Version {", "if err == nil {"),
 ("admission does not look into large documents", "|| w.Fields[i].Type.holds(&held) != nil {", "|| w.Fields[i].Type.Kind == TypedText && !utf8.Valid(held.B) {"),
 ("admission: the root's word on documents", "if r.Documents != docs {", "if false {"),
 ("a fork forgets documents", "Rows: src.Rows, Vectors: src.Vectors, Documents: src.Documents}", "Rows: src.Rows, Vectors: src.Vectors}"),
 ("a merge forgets documents", "r.Documents = p.own.Documents || p.other.Documents", ""),
 ("a dropped field forgets documents", "head.Documents || x.documents()}", "x.documents()}"),
 ("the feature is not recorded", "if r.Documents {\n\t\tif err := s.ensureFeature(docFeature)", "if false {\n\t\tif err := s.ensureFeature(docFeature)"),
 ("documents are grouped by", "if e.typ.apart() {\n\t\t\treturn nil, nil, b.fail(g.at", "if e.typ.vector() {\n\t\t\treturn nil, nil, b.fail(g.at"),
 ("documents compare", "a.Kind == b.Kind && !a.apart()", "a.Kind == b.Kind && !a.vector()"),
 ("an export's digest is not compared", "end.Documents != int64(n) || end.SHA256 != hex.EncodeToString(h.Sum(nil))", "end.Documents != int64(n)"),
 ("an export that is cut is read", 'return docErr("the export does not end: it is not whole")', "return nil"),
 ("owners are not asked", '"POST typed/create", "POST document/create", "POST graph/create",', '"POST typed/create", "POST document/create", "GET document/scan", "POST graph/create",'),
 ("answers have the escapes of HTML", "enc.SetEscapeHTML(false)", ""),
]
src = open(f'{T}/zeros3.go').read()
def one(i):
    name, a, b = D[i]
    if src.count(a) != 1: return f'{i+1:2d} NOT PLANTED ({src.count(a)})  {name}'
    d = f'{O}/m{i}'; shutil.rmtree(d, ignore_errors=True); os.makedirs(d)
    for f in os.listdir(T):
        if f.endswith(('.go', 'go.mod')) and 'lab' not in f: shutil.copy(f'{T}/{f}', d)
    shutil.copytree(f'{T}/testdata', d + '/testdata', dirs_exist_ok=True)
    open(f'{d}/zeros3.go', 'w').write(src.replace(a, b))
    p = subprocess.run(['go', 'test', '-vet=off', '-count=1', '-timeout', '120s', '-run', 'DF268(Form|Paths|Model|Large|Typed|Admission|Elsewhere|Answer)$', '.'], cwd=d, env=os.environ, capture_output=True, text=True)
    l = (p.stdout + p.stderr).splitlines(); shutil.rmtree(d)
    if any('build failed' in x for x in l): return f'{i+1:2d} DOES NOT BUILD  {name}: ' + ' '.join(l[:3])
    by = next((x.strip().split()[2] for x in l if x.strip().startswith('--- FAIL')), 'panic or timeout' if p.returncode else '')
    return f'{i+1:2d} {"caught by " + by if p.returncode else "MISSED"}  {name}'
only = [int(x) - 1 for x in sys.argv[4].split(',')] if len(sys.argv) > 4 else range(len(D))
with cf.ThreadPoolExecutor(N) as ex:
    for r in ex.map(one, only): print(r, flush=True)
