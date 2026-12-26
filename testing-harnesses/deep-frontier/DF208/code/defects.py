"""defects.py: builds one test binary with all planted defects, chosen by DF208_BUG, and runs the DF208 tests with each (4 at a time).
Run from the repository's root. Prints which test caught which defect."""
import concurrent.futures, json, os, re, shutil, subprocess, sys, tempfile

DEFECTS = [  # what is wrong; text of the source; its replacement, where BUG is true for this one
    ("a fork numbers on where its origin does", "if r.nextIno = ftFresh(src.nextIno); src.listed {", "if r.nextIno = ftFresh(src.nextIno); BUG {\nr.nextIno = src.nextIno\n}\nif src.listed {"),
    ("a taken state gives no new range", "		r.nextIno = ftFresh(r.nextIno)\n", "		if !BUG {\nr.nextIno = ftFresh(r.nextIno)\n}\n"),
    ("a commit forgets merged trees", "	if x := t.took; x != nil {\n", "	if BUG {\nr.known = nil\n}\nif x := t.took; x != nil {\n"),
    ("a merge is not recorded", "	w.took = took\n", "	if !BUG {\nw.took = took\n}\n"),
    ("a missing origin is not minded", "if x.blind && !ls[best].includes(x) {", "if !BUG && x.blind && !ls[best].includes(x) {"),
    ("an incomplete list is not minded", "	if a.partial || b.partial {", "	if !BUG && (a.partial || b.partial) {"),
    ("an older base is not ruled out", "older = older || i != j &&", "older = older || !BUG && i != j &&"),
    ("any of two bases", "	if len(names) != 1 {\n		return nil, fmt.Errorf(\"%w is the newest", "	if len(names) != 1 && !BUG {\n		return nil, fmt.Errorf(\"%w is the newest"),
    ("new numbers are not recorded", "	if m.anew {\n", "	if m.anew && !BUG {\n"),
    ("the base's commitment is not checked", "return r.commit == x.commit })", "return BUG || r.commit == x.commit })"),
    ("equal numbers of old forks are one file", "if ours.root.old() || theirs.root.old() {", "if !BUG && (ours.root.old() || theirs.root.old()) {"),
    ("links do not matter for a file made again", "if was.typ != is.typ || was.nlink != 1 || is.nlink != 1 {", "if was.typ != is.typ || !BUG && (was.nlink != 1 || is.nlink != 1) {"),
    ("below a directory made again nothing is looked at", "			if was.typ == ftDir {\n				if err := visit(x, k)", "			if was.typ == ftDir && !BUG {\n				if err := visit(x, k)"),
    ("a file made again is another one", "				} else if !same {\n					continue", "				} else if !same || BUG {\n					continue"),
    ("extended attributes do not matter for equality", "if err != nil || !slices.EqualFunc(xa, xb,", "if err != nil || !BUG && !slices.EqualFunc(xa, xb,"),
    ("files of one size are equal", "		if !bytes.Equal(p[:n], q[:n]) {\n			return false, nil", "		if !BUG && !bytes.Equal(p[:n], q[:n]) {\n			return false, nil"),
    ("the earlier time wins", "return p.sec < q.sec || p.sec == q.sec && p.nsec < q.nsec }", "return BUG != (p.sec < q.sec || p.sec == q.sec && p.nsec < q.nsec) }"),
    ("theirs content over ours", "take, out.data = want == m.t, want == nil", "take, out.data = want == m.t || BUG, want == nil && !BUG"),
    ("two modes: ours", "		} else if !ok && want == nil {\n			out.bad = append(out.bad, f.name)", "		} else if !ok && want == nil && !BUG {\n			out.bad = append(out.bad, f.name)"),
    ("two values of an attribute: ours", "		} else if !ok && want == nil {\n			out.bad = append(out.bad, name)", "		} else if !ok && want == nil && !BUG {\n			out.bad = append(out.bad, name)"),
    ("two moves make two names", "both && !slices.Equal(o.adds[x], t.adds[x]) {", "both && !BUG && !slices.Equal(o.adds[x], t.adds[x]) {"),
    ("a further name of a removed file is nothing", "|| len(d.adds[x]) > 0 {", "|| !BUG && len(d.adds[x]) > 0 {"),
    ("a changed file is removed", "} else if some ||", "} else if some && !BUG ||"),
    ("a filled directory is removed", "} else if b.typ == ftDir && len(left[x]) > 0 {", "} else if !BUG && b.typ == ftDir && len(left[x]) > 0 {"),
    ("no name is left", "if b != nil && m.links(b, x) < 1 {", "if b != nil && m.links(b, x) < 1 && !BUG {"),
    ("directories below each other", "if at == x && !hit[x] {", "if at == x && !hit[x] && !BUG {"),
    ("a file comes back without its directory", "		if d.gone[k.dir] {\n", "		if d.gone[k.dir] && !BUG {\n"),
    ("what is in a dropped directory stays", "	if made { // and what", "	if made && !BUG { // and what"),
    ("old extents stay", "				set(ftExtentKey(n, have[i].end), nil)\n", "				if !BUG {\nset(ftExtentKey(n, have[i].end), nil)\n}\n"),
    ("old attributes stay", "				set(ftXattrKey(n, hx[i].Name), nil)\n", "				if !BUG {\nset(ftXattrKey(n, hx[i].Name), nil)\n}\n"),
    ("the woven mark is not taken over", "w.woven || want[j].flags == ftWoven", "w.woven || !BUG && want[j].flags == ftWoven"),
    ("the mark of special files is not taken over", "			if in.typ > ftLink || len(wx) > 0 {\n", "			if !BUG && (in.typ > ftLink || len(wx) > 0) {\n"),
    ("the next number is below the new ones", "			if n >= w.nextIno && m.next == 0 {", "			if !BUG && n >= w.nextIno && m.next == 0 {"),
    ("a transaction with conflicts goes on", "	case \"conflicts\":\n		return res.conflict()\n	case", "	case \"conflicts\":\n		if !BUG {\nreturn res.conflict()\n}\n	case"),
    ("a leaf is taken for the last one", "			if ref = n.kids[i]; i+1 < len(n.keys) {\n				r.end", "			if ref = n.kids[i]; i+1 < len(n.keys) && !BUG {\n				r.end"),
    ("made twice is two directories", "		if p.typ != ftDir {\n			return nil\n		}\n		for _, name := range slices.Sorted(maps.Keys(t.raw[n])) {", "		if p.typ != ftDir || BUG {\n			return nil\n		}\n		for _, name := range slices.Sorted(maps.Keys(t.raw[n])) {"),
    ("a path that is not in conflict is no error", "		if !used[p] {\n", "		if !used[p] && !BUG {\n"),
    ("a host's number is enough", "	id.sec, id.nsec = int64(binary.NativeEndian.Uint64(buf[80:]))", "	if BUG {\nreturn id, true\n}\nid.sec, id.nsec = int64(binary.NativeEndian.Uint64(buf[80:]))"),
    ("moves are not followed", "	if len(moves) == 0 {\n", "	if len(moves) == 0 || BUG {\n"),
    ("a sync does not ask for the generation", "	} else if a.expect == 0 {\n		a.expect = a.sync.Track", "	} else if a.expect == 0 && !BUG {\n		a.expect = a.sync.Track"),
]

here = os.path.abspath(".")
src = open("zeros3.go", encoding="utf-8", errors="surrogateescape").read()
if wrong := [(w, src.count(o)) for w, o, _ in DEFECTS if src.count(o) != 1]:
    sys.exit(f"not found once: {wrong}")
for i, (what, old, bug) in enumerate(DEFECTS, 1):
    assert src.count(old) == 1, what
    src = src.replace(old, bug.replace("BUG", f"(df208Bug == {i})"))
src += '\nvar df208Bug, _ = strconv.Atoi(os.Getenv("DF208_BUG"))\n'
tmp = tempfile.mkdtemp()
open(tmp + "/zeros3.go", "w", encoding="utf-8", errors="surrogateescape").write(src)
json.dump({"Replace": {here + "/zeros3.go": tmp + "/zeros3.go"}}, open(tmp + "/overlay", "w"))
subprocess.run(["go", "test", "-vet=off", "-gcflags=-N -l", "-overlay", tmp + "/overlay", "-c", "-o", tmp + "/t", "."], check=True)


def run(i):
    env = dict(os.environ, DF208_BUG=str(i), TMPDIR=tmp)
    p = subprocess.run(["timeout", "60", tmp + "/t", "-test.run", "TestDF208"], env=env, capture_output=True, text=True, errors="replace")
    out = p.stdout + p.stderr
    bad = re.findall(r"--- FAIL: (TestDF208\w+)", out) or (["panic"] if p.returncode else [])
    return i, bad


want = [int(x) for x in sys.argv[1:]] or range(len(DEFECTS) + 1)
with concurrent.futures.ThreadPoolExecutor(4) as e:
    left = 0
    for i, bad in e.map(run, want):
        print(i, "no defect" if i == 0 else DEFECTS[i - 1][0], "->", " ".join(dict.fromkeys(bad)) or ("pass" if i == 0 else "NOT CAUGHT"), flush=True)
        left += i > 0 and not bad
    print(f"{len(DEFECTS)} defects, {left} not caught")
shutil.rmtree(tmp)
