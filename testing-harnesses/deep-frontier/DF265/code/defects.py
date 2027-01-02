#!/usr/bin/env python3
"""Plants defects in a copy of zeros3.go, each behind a switch (env MW_DEFECT=N), so that one build has them all; runs the tests once for each.
usage: defects.py plant SRC.go OUT.go | defects.py run TESTBINARY DIR [N..]   (DIR: the tree, for testdata)"""
import os, re, subprocess, sys
D = [  # what, text of the sources, what it becomes (M: the switch is on)
 ("a list that ends is not looked at again", "		if j = mwSeek(l, j, c); j == len(l) {\n			break\n		}\n		if l[j] == c {\n			n++", "		if j = mwSeek(l, j, c) + b2i(M); j >= len(l) {\n			break\n		}\n		if l[j] == c {\n			n++"),
 ("marks: another value in the place counts", "		if s.code == c {\n			return s.i, true", "		if s.code == c || M {\n			return s.i, true"),
 ("marks: the filter forgets a bit", "m.bits[h>>6] |= 1 << (h & 63)", "if !M || i != 1 { m.bits[h>>6] |= 1 << (h & 63) }"),
 ("how many rows a value has is not counted", "total += uint64(s.n)", "total += uint64(s.n - b2i(M && s.n > 1))"),
 ("lists with parallel rows are counted as if without", "if l != nil && (l.at != nil ||", "if l != nil && (l.at != nil && !M ||"),
 ("memo: one of two values of the key", "y.n != 0 && y.key == key {", "y.n != 0 && (y.key == key || M && y.key[0] == key[0]) {"),
 ("values found are used for other ones before", "same = same && s.seen[i] == x.stamp[v]", "same = same && (s.seen[i] == x.stamp[v] || M)"),
 ("parts that a comparison links are counted apart", "|| slices.ContainsFunc(x.checks, func(c [3]int) bool {", "|| !M && slices.ContainsFunc(x.checks, func(c [3]int) bool {"),
 ("greater is not less", "			lo = max(lo, v+1)\n", "			lo = max(lo, v+1-uint64(b2i(M)))\n"),
 ("not greater is less", "			if c.op == -3 {\n", "			if c.op == -3 && !M {\n"),
 ("another one may be the same", "				if y == v {\n					copy(code", "				if y == v && !M {\n					copy(code"),
 ("the other way of a comparison", "{c[2], map[int]int{1: -1, -1: 1, 3: -3, -3: 3, 2: 2}[c[1]], c[0]}", "{c[2], map[int]int{1: -1, -1: 1, 3: -3, -3: 3, 2: 2}[c[1]] * (1 - 2*b2i(M && c[1] != 2)), c[0]}"),
 ("common lists: for the last pair", "	if b.of != before+1 {\n", "	if b.of != before+1 && !(M && b.of > 0) {\n"),
 ("common lists: places of one list only", "to[r] = at[k]", "if !M || i == s.olds[0] { to[r] = at[k] }"),
 ("a product forgets a part", "if w, err = mwTimes(w, c); err != nil {\n				return 0, err\n			}\n			if w == 0 {", "if !M || c == 0 { w, err = mwTimes(w, c) }; err != nil {\n				return 0, err\n			}\n			if w == 0 {"),
 ("rows that are not shown are not counted", "if a := x.atoms[a]; !a.want {", "if a := x.atoms[a]; !a.want && !M {"),
 ("no look at other parts: rows of a part without the other", "if s.want && wanted > 1 {", "if s.want && wanted > 1 && !M {"),
 ("a lot is done twice", "		at += n\n		return l, nil", "		if !M || at > 0 { at += n }\n		M = M && at > 0\n		return l, nil"),
 ("rows left in a batch at the end", "				if l == nil {\n					y.flush()\n", "				if l == nil {\n					if !M { y.flush() }\n"),
 ("null is a value", "				if c.state[r] != TypedPresent {\n					continue rows\n				}\n				var code uint64", "				if c.state[r] != TypedPresent && !M {\n					continue rows\n				}\n				var code uint64"),
 ("two columns of a row that are one variable need not be equal", "if set>>p&1 != 0 && vals[p] != code {", "if set>>p&1 != 0 && vals[p] != code && !M {"),
 ("below 0 is a large number", "} else if code = v.lo; v.hi != 0 { // below 0", "} else if code = v.lo; v.hi != 0 && !M { // below 0"),
 ("order of signed numbers", "code = v.lo ^ 1<<63\n", "if code = v.lo ^ 1<<63; M { code = v.lo }\n"),
 ("an undirected loop is met twice", "out = append(out, mwPart{true, !both, t})", "out = append(out, mwPart{true, !both || M, t})"),
 ("edges without a direction only one way", "both := dir == GraphBoth || e.a.g.def.Types[t-1].Undirected\n		if both || dir == GraphOut {\n			out = append(out, mwPart", "both := dir == GraphBoth || e.a.g.def.Types[t-1].Undirected && !M\n		if both || dir == GraphOut {\n			out = append(out, mwPart"),
 ("lists of several parts are not put in order", "if !slices.IsSorted(e.to) {", "if !slices.IsSorted(e.to) && !M {"),
 ("edges keep their place when lists are put in order", "if to[i] = e.to[k]; e.ids {\n				id[i] = e.id[k]", "if to[i] = e.to[k]; e.ids {\n				id[i] = e.id[map[bool]int{true: i, false: k}[M]]"),
 ("a long list: parallel edges at the end of a part", "if last := len(e.to) - 1; more && last >= n && (!cut || e.to[last] < end) {", "if last := len(e.to) - 1; !M && more && last >= n && (!cut || e.to[last] < end) {"),
 ("a long list goes on one later", "if s.next = s.chunk.code[len(s.chunk.code)-1] + 1; s.next == 0 {", "if s.next = s.chunk.code[len(s.chunk.code)-1] + 1 + uint64(b2i(M)); s.next == 0 {"),
 ("a place in an index is passed", "to, past = *p, !it.from", "to, past = *p, !it.from || M"),
 ("vertices of labels: what one list had not given", "		i, _ := slices.BinarySearch(to, end)\n		to = to[:i+1]", "		i, _ := slices.BinarySearch(to, end)\n		if !M { to = to[:i+1] }"),
 ("vertices with such edges: one label of several", "if k == len(c.p.lists) {", "if k == len(c.p.lists) {"),
 ("vertices by the labels of one end", "		if p.in {\n			l = e.a.g.def.Types[p.typ-1].To\n		}", "		if p.in && !M {\n			l = e.a.g.def.Types[p.typ-1].To\n		}"),
 ("an old index answers", "if x.def.Format != \"typed\" || x.st.Form == adjNames", "if M || x.def.Format != \"typed\" || x.st.Form == adjNames"),
 ("the label is not asked for", "		v.a.types = l; i >= len(r.conj)", "		v.a.types = l; i >= len(r.conj)"),
 ("rows read for two are in the order of one", "a.trie, x.perm[i] = b.trie, x.perm[o]", "if a.trie = b.trie; !M { x.perm[i] = x.perm[o] }"),
 ("the same source, other rows", "	if in.op != \"scan\" {\n		return \"\", false\n	}\n	for _, e := range in.conj {", "	if in.op != \"scan\" {\n		return \"\", false\n	}\n	for _, e := range in.conj[:len(in.conj)*(1-b2i(M))] {"),
 ("weights: rows count once", "binary.LittleEndian.PutUint64(s, bagPlus(n, times))", "binary.LittleEndian.PutUint64(s, bagPlus(n, map[bool]uint64{true: 1, false: times}[M]))"),
 ("weights: sums of whole numbers below 0", "	if x.hi < 0 {\n		top -= n\n	}\n	mid, c", "	if x.hi < 0 && !M {\n		top -= n\n	}\n	mid, c"),
 ("weights: sums of floats", "for ; times > 0; times &= times - 1 {", "for ; times > 0; times &= (times - 1) * uint64(1-b2i(M)) {"),
 ("weights stay for the next row", "			g.t.times = 0\n", "			if !M { g.t.times = 0 }\n"),
 ("a count that is too large", "	if n >= 1<<63 {\n		return errBagCount\n	}\n", "	if n >= 1<<63 && !M {\n		return errBagCount\n	}\n"),
 ("a product that is too large", "	hi, lo := bits.Mul64(a, b)\n	if hi != 0 || lo > 1<<62 {", "	hi, lo := bits.Mul64(a, b)\n	if (hi != 0 || lo > 1<<62) && !M {"),
 ("joins of two do not stand in", "if !errors.Is(err, errBagMemory) {\n			return nil, err\n		}\n		x.scans", "if !errors.Is(err, errBagMemory) || M {\n			return nil, err\n		}\n		x.scans"),
 ("conditions of edges' ends go lost", "ends = append(ends, r.verts.ends(down[i])...)", "if !M { ends = append(ends, r.verts.ends(down[i])...) }"),
 ("rows at least once where they are counted", "least := !slices.ContainsFunc(aggs, func(a sqlAgg) bool { return !a.distinct && a.op != \"min\" && a.op != \"max\" })", "least := M || !slices.ContainsFunc(aggs, func(a sqlAgg) bool { return !a.distinct && a.op != \"min\" && a.op != \"max\" })"),
 ("circles are not seen", "if i != j && l[i] != 0 && l[i]&^x == 0 {", "if i != j && l[i] != 0 && (l[i]&^x == 0 || M) {"),
 ("lists are asked for one by one", "if ix == nil || !e.x.reads.on() {", "if ix == nil || !e.x.reads.on() || M {"),
]
D = [d for d in D if d[1] != d[2]]
if sys.argv[1] == "plant":
    s = open(sys.argv[2]).read(); bad = [f"{n} {d[0]}: {s.count(d[1])} places" for n, d in enumerate(D) if s.count(d[1]) != 1]
    if bad: sys.exit("\n".join(bad))
    for n, (what, a, b) in enumerate(D):
        s = s.replace(a, re.sub(r"\bM\b", f"mwDefect[{n}]", b))
    s += "\n\nvar mwDefect = func() (l [%d]bool) {\n\tif n, err := strconv.Atoi(os.Getenv(\"MW_DEFECT\")); err == nil {\n\t\tl[n] = true\n\t}\n\treturn\n}()\n" % len(D)
    open(sys.argv[3], "w").write(s); print(len(D), "defects")
else:
    caught = 0; want = list(map(int, sys.argv[4:])) or range(len(D))
    for n in want:
        try:
            r = subprocess.run([sys.argv[2], "-test.run", "TestDF265", "-test.failfast"], cwd=sys.argv[3], env={**os.environ, "MW_DEFECT": str(n)}, capture_output=True, text=True, timeout=180); bad = r.returncode != 0; out = r.stdout + r.stderr
        except subprocess.TimeoutExpired: bad, out = True, "--- FAIL: it does not end"
        t = re.findall(r"--- FAIL: (\S+)", out) or re.findall(r"^(panic: .{0,80})", out, re.M); caught += bad
        print(f"{n:2} {'caught' if bad else 'MISSED'}  {D[n][0]}: {' '.join(t[:1])}", flush=True)
    print(caught, "of", len(want), "caught")
