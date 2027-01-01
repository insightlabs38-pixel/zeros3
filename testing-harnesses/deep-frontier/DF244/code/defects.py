#!/usr/bin/env python3
"""Defects planted in section 16zz6, each behind a switch in one build, and the tests that find them.  defects.py REPO WORK > raw/defects.txt"""
import os, re, shutil, subprocess, sys
repo, work = sys.argv[1:3]
D = [  # name, what is there, what a defect makes of it (@: the defect is on)
 ("negative integers keep their bytes", "hi, lo, tag = ^hi, ^lo, byte(0x20-n)", "if tag = byte(0x20 - n); !@ {\n hi, lo = ^hi, ^lo\n}"),
 ("a zero byte in a key is not escaped", "b = append(append(b, s[:i]...), 0, 0xff)", "b = append(append(b, s[:i]...), 0)\nif !@ {\nb = append(b, 0xff)\n}"),
 ("a prefix takes the text that goes on", 'min(hi, p+"\\xff")', 'min(hi, p+map[bool]string{true: "\\xff\\xff", false: "\\xff"}[@])'),
 ("-0 is coded as a decimal", "return 0, 0, !math.Signbit(v)", "return 0, 0, !math.Signbit(v) || @"),
 ("a decimal float beside the value is taken", "r/p == v && math.Abs(r) < 1e15", "(r/p == v || @ && e > 3) && math.Abs(r) < 1e15"),
 ("rows are resolved by the head's schema", "w, err := t.schemaAt(n)\n", "if @ {\nn = t.schema.Number\n}\nw, err := t.schemaAt(n)\n"),
 ("a dropped name's old values come back", "if _, ok := w.byID(f.ID); ok {\n			out[f.ID] = k", "if _, ok := w.byID(f.ID); !ok && @ {\nif g, ok := w.Field(f.Name); ok {\nout[g.ID] = k\ncontinue\n}\n}\nif _, ok := w.byID(f.ID); ok {\n			out[f.ID] = k"),
 ("old rows get the present default", "v = *f.Initial\n", "v = *f.Initial\nif @ && f.Default != nil {\nv = *f.Default\n}\n"),
 ("an ID is used again", "if f.ID < old.Next || f.Since != x.Number {", "if (f.ID < old.Next || f.Since != x.Number) && !@ {"),
 ("narrowing is let through", "	switch {\n	case from == to:\n", "	switch {\n	case from == to || @ && from.Kind == TypedFloat64 && to.Kind == TypedFloat32:\n"),
 ("digits that do not fit are dropped", "if len(frac) > scale {\n		return x, false", "if len(frac) > scale && @ {\n		frac = frac[:scale]\n	}\n	if len(frac) > scale {\n		return x, false"),
 ("below the microsecond is dropped", "if j > i+6 && s[j] != '0' {", "if j > i+6 && s[j] != '0' && !@ {"),
 ("half a surrogate is repaired", "case u >= 0xdc00 && u < 0xe000:", "case u >= 0xdc00 && u < 0xe000 && !@:"),
 ("a field given twice is taken", "if !ok || seen[i] {", "if !ok || seen[i] && !@ {"),
 ("a large value stays behind", "if !slices.ContainsFunc(large, func(l typedLarge) bool { return l.id == r.id }) {", "if !slices.ContainsFunc(large, func(l typedLarge) bool { return l.id == r.id }) && !@ {"),
 ("a changed large value of equal size is kept", "*refs[i].v.SHA256 == *l.v.SHA256 {\n				continue", "(*refs[i].v.SHA256 == *l.v.SHA256 || @ && refs[i].v.Size == l.v.Size) {\n				continue"),
 ("rows are not counted", "				rows++\n", "				if !@ {\nrows++\n}\n"),
 ("the untyped batch is let in", "if rd.root.Schema > 0 { // its rows", "if rd.root.Schema > 0 && !@ { // its rows"),
 ("a fork forgets its schema", "Schema: src.Schema, SchemaHash: src.SchemaHash, Rows: src.Rows}", "Schema: src.Schema * uint32(b2i(!@)), SchemaHash: src.SchemaHash, Rows: src.Rows}"),
 ("imports are not checked", "	if r.Schema == 0 {\n		return nil\n	}\n	_, err = s.typedAdmit", "	if r.Schema == 0 || @ {\n		return nil\n	}\n	_, err = s.typedAdmit"),
 ("a stray large value is let in after a base", "if err == nil && named != (y != nil) {", "if err == nil && named != (y != nil) && !@ {"),
 ("rows need not be canonical", "if err != nil || !bytes.Equal(again, b) {", "if err != nil || !bytes.Equal(again, b) && !@ {"),
 ("a scan goes on at the head", "if gen = cmp.Or(gen, c.gen); gen != c.gen {", "if gen = cmp.Or(gen, c.gen); @ {\ngen = 0\n} else if gen != c.gen {"),
 ("another question may go on", "a.commit != cur.commit || a.query != cur.query {", "a.commit != cur.commit || a.query != cur.query && !@ {"),
 ("a part begins at its chunk", "skip = off - at\n", "skip = off - at\nif @ {\nskip = 0\n}\n"),
 ("the feature is not recorded", "	if r.Schema > 0 {\n		if err := s.ensureFeature", "	if r.Schema > 0 && !@ {\n		if err := s.ensureFeature"),
 ("batches with a missing value are taken", "case v.State == TypedMissing && !f.Optional:", "case v.State == TypedMissing && !f.Optional && !@:"),
 ("far keys are not sought", "if c.it == nil || c.have && c.it.key < key {", "if c.it == nil || c.have && c.it.key < key && !@ {"),
]
shutil.rmtree(work, ignore_errors=True); os.makedirs(work)
for f in os.listdir(repo):
    if f.endswith((".go", ".mod")) or f == "testdata":
        (shutil.copytree if f == "testdata" else shutil.copy)(os.path.join(repo, f), os.path.join(work, f))
t = open(work + "/zeros3.go").read()
for i, (name, a, b) in enumerate(D, 1):
    assert t.count(a) == 1, (name, t.count(a)); t = t.replace(a, b.replace("@", "(df244Defect == %d)" % i))
t += '\nvar df244Defect, _ = strconv.Atoi(os.Getenv("DF244_DEFECT"))\n'
open(work + "/zeros3.go", "w").write(t)
subprocess.run(["go", "test", "-c", "-o", "t", "."], cwd=work, check=True)
def run(i):
    r = subprocess.run(["./t", "-test.run", "^(TestDF244(Order|Refusals|Evolution|Large|Admission|Continuation|Crash|Elsewhere|Model)|FuzzDF244Decode)$", "-test.timeout", "60s"], cwd=work, env=dict(os.environ, DF244_DEFECT=str(i)), capture_output=True, text=True)
    return r.returncode, sorted(set(re.findall(r"^--- FAIL: (\S+)", r.stdout, re.M))) or (["a panic in " + (re.findall(r"zeros3\.(TestDF244\w+)", r.stdout + r.stderr) or ["?"])[0]] if r.returncode else [])
assert run(0)[0] == 0, run(0)
found = 0
for i, (name, _, _) in enumerate(D, 1):
    rc, by = run(i); found += rc != 0
    print("%-48s %s" % (name, "found by " + ", ".join(by) if rc else "NOT FOUND"), flush=True)
print("%d of %d found" % (found, len(D)))
