#!/usr/bin/env python3
"""Plants one defect at a time in zeros3.go and runs the DF213 tests, which must fail. defects.py REPO [NAME...]"""
import os, shutil, subprocess, sys, tempfile
from concurrent.futures import ThreadPoolExecutor

DEFECTS = {
    "and-ranges-apart": ("k.op == 'r' && i >= 0 {\n				kids[i]", "k.op == 'r' && i >= 0 && false {\n				kids[i]"),
    "not-between-is-and": ("if not {\n			return &selNode{op: '|', kids: []*selNode{{op: 'r', col: col, hi", "if not {\n			return &selNode{op: '&', kids: []*selNode{{op: 'r', col: col, hi"),
    "not-in-is-or": ("		if not {\n			n.op = '&'\n		}\n", ""),
    "nan-never-above": ("	if r.nan && f.nans != 0 {\n		return true\n	}\n", ""),
    "nan-counts-as-only": ("!r.point() || r.loose || f.nans != 0 {", "!r.point() || r.loose {"),
    "decimal-literal-exact": ("!r.point() || r.loose || f", "!r.point() || f"),
    "float32-literal-exact": ("		if t.phys == repPQTFloat {\n			if f, _ := r.Float32()", "		if false {\n			if f, _ := r.Float32()"),
    "negative-zero-apart": ("	if f == 0 {\n		return 1 << 63\n	}\n", ""),
    "strict-floor": ("	if strict && n.Cmp(v) == 0 {\n		n = new(big.Rat).Add(n, big.NewRat(1, 1))", "	if strict {\n		n = new(big.Rat).Add(n, big.NewRat(1, 1))"),
    "zones-trusted": ("		if t.zone < 0 || !day && zoned != (t.zone == 1) || day && zoned {", "		if false {"),
    "big-ints-as-doubles": ("		if abs.Cmp(big.NewRat(1<<52, 1)) > 0 {", "		if false {"),
    "unsigned-as-signed": ("if t.class = 'i'; !signed {", "if t.class = 'i'; false {"),
    "int96-between": ("if one(keyInt(us), false); nanos%1000 != 0 {", "if one(keyInt(us), false); false {"),
    "decimal-sign": ("	fill := byte(int8(b[0]) >> 7)", "	fill := byte(0)"),
    "cut-maximum-not-raised": ("				f.hi[len(f.hi)-1]++\n", ""),
    "cut-value-is-only": ("bytes.Equal(v.min, v.max) && len(v.min) <= selBoundMax", "bytes.Equal(v.min, v.max)"),
    "all-of-the-dictionary": ("		case !ok:\n		case v.t.phys", "		case v.t.phys"),
    "nan-of-the-dictionary-uncounted": ("					v.f.nans += int64(v.keyx[i])\n", ""),
    "nulls-uncounted": ("			f.nulls += int64(all - have)\n", ""),
    "shared-prefix-lost": ("			s = append(s[:heads[i]], b[:l]...)", "			s = append(s[:0], b[:l]...)"),
    "delta-does-not-wrap": ("			x = int64(int32(x))\n", ""),
    "split-in-order": ("				out[i*w+j] = c", "				out[i+j*n] = c"),
    "gap-closed-over": ("			out = append(out, selIv{all[from].lo, all[g.at].hi})", "			out = append(out, selIv{all[from].lo, all[from].hi})"),
    "widest-gaps-closed": ("cmp.Compare(b.w, a.w), cmp.Compare(a.at, b.at)", "cmp.Compare(a.w, b.w), cmp.Compare(a.at, b.at)"),
    "filter-fold-halves": ("			w[i] |= w[half+i]\n", ""),
    "filter-for-ranges": ("return f.bloom == nil || r.a != r.b || bloomHas", "return f.bloom == nil || bloomHas"),
    "facts-of-the-place": ("		fmt.Fprintf(h, \"%d %d %d %x\\n\", e.start()-off, e.off, e.n, x)\n", "		fmt.Fprintf(h, \"%d %d %d\\n\", e.start()-off, e.off, e.n)\n		_ = x\n"),
    "facts-without-their-sum": ("|| !bytes.Equal(h.Sum(nil)[:8], b[x[1]:]) {", "{"),
    "facts-log-unchecked": ("!bytes.Equal(sum[:8], b[at+factsHead+n:][:8]) {", "false && sum[0] == 0 {"),
    "facts-not-carried-over": ("		if i == 1 {\n			l.add(s, k, b[:x[1]])\n		}\n", ""),
    "footer-believed": ("	if p.sel.Statistics {\n		if said == nil", "	if p.sel.Statistics || said != nil {\n		if said == nil"),
    "old-statistics-of-strings": ("if t.phys == repPQTByteArr || t.phys == repPQTFixedLen || t.class == 'u' {\n			ok1 = false", "if t.phys == repPQTFixedLen || t.class == 'u' {\n			ok1 = false"),
    "statistics-without-nan": ("	if t.class == 'f' {\n		f.nans = -1\n	}\n", ""),
    "wrong-statistics-unreported": ("said != nil && said.contradicts(f) {", "false {"),
    "another-case-is-absent": ("			near = true // another case", "			near = false // another case"),
    "absent-is-kept": ("	case 'a':\n		return t.op == '0', nil", "	case 'a':\n		return true, nil"),
    "path-over-column": ("near || n > 1 || n == 1 && (hive || !x.leaves[leaf].flat) || hive && !exact:", "near || n > 1 || n == 1 && !x.leaves[leaf].flat || hive && !exact:"),
    "omitted-still-shown": ("files[i].e, files[i].state = nil, \"omitted\"", "files[i].state = \"omitted\""),
    "schemas-forgotten": ("len(files[i].groups) > 0 || !hidden && !p.seen[s] || hidden", "len(files[i].groups) > 0 || hidden"),
    "summary-shown": ("	if path.Base(f.path) == \"_metadata\" {", "	if false {"),
    "condition-columns-missing": ("	want := slices.Concat(columns, where.columns(nil))\n", "	want := columns\n"),
    "cut-without-selection": ("			fmt.Fprintf(h, \"select %s\\n\", viewDigest(m.Select))\n", ""),
    "plan-of-the-other-view": ("			x.lease.Plan = \"\" // that was the other view's\n", ""),
    "plan-without-selection": ("			x.lease.Plan = viewDigest([]any{q.Members, q.Select})\n", ""),
    "older-builds-see-all": ("	viewSelectVersion = 2 //", "	viewSelectVersion = 1 //"),
    "another-selection-after-restart": ("r.m.Selected != nil && r.m.Selected.Digest != r.sel.sum.Digest {", "false {"),
    "copy-of-everything": ("			kind = \"snapshot\" // its files are read", "			_ = \"snapshot\" // its files are read"),
    "listing-after": ("max(l.after, l.prefix), func(f selFile", "l.after, func(f selFile"),
    "reader-first-part-only": ("	for ; n < len(p) && i < len(r.parts); i++ {", "	for ; n == 0 && i < len(r.parts); i++ {"),
    "etag-of-the-source": ("contentType: f.src.contentType, etag: hex.EncodeToString(h.Sum(nil)[:16]) + \"-1\"}", "contentType: f.src.contentType, etag: f.src.etag}"),
}


def main():
    repo, names = os.path.abspath(sys.argv[1]), sys.argv[2:] or list(DEFECTS)
    src = open(os.path.join(repo, "zeros3.go")).read()
    for n in names:
        assert src.count(DEFECTS[n][0]) == 1, (n, src.count(DEFECTS[n][0]))
    tests = ["TestDF213" + x for x in ("Conditions", "Facts", "Intervals", "WrongStatistics", "Schemas", "Life", "FactsKept", "Bounds", "Selections")]

    here, sliced = os.path.dirname(os.path.abspath(__file__)), tempfile.mktemp()
    subprocess.run(["go", "run", here + "/../../DF203/code/slice.go", repo, sliced, "zeros3_df213_test.go"], check=True)

    def one(n):
        d = tempfile.mkdtemp()
        try:
            for f in ("go.mod", "testdata", "docs"):
                os.symlink(os.path.join(repo, f), os.path.join(d, f))
            shutil.copy(sliced, os.path.join(d, "zeros3_test.go"))
            open(os.path.join(d, "zeros3.go"), "w").write(src.replace(*DEFECTS[n]))
            r = subprocess.run(["go", "test", "-c", "-vet=off", "-gcflags=-N -l", "-o", "t", "."], cwd=d, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
            if r.returncode:
                return "%s: BUILD FAILED %s" % (n, r.stdout.decode()[:300])
            for t in tests:
                try:
                    r = subprocess.run(["./t", "-test.run", "^%s$" % t], cwd=d, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=40)
                except subprocess.TimeoutExpired:
                    return "%s: caught by %s (time)" % (n, t)
                if r.returncode:
                    return "%s: caught by %s" % (n, t)
            return "%s: SURVIVED" % n
        finally:
            shutil.rmtree(d)

    with ThreadPoolExecutor(4) as e:
        for x in e.map(one, names):
            print(x, flush=True)


main()
