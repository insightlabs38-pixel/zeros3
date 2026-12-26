#!/usr/bin/env python3
"""Plants one defect at a time in zeros3.go and runs the DF215 tests, which must fail. defects.py REPO [NAME...]"""
import os, shutil, subprocess, sys, tempfile
from concurrent.futures import ThreadPoolExecutor

DEFECTS = {
    "outside-kept": ('	return m.to + "/data/_from/" + b + "/" + k\n', "	_, _ = b, k\n	return name\n"),
    "neighbour-is-below": ('	lb, lk, _ := bergName(location + "/")\n	rest, ok := strings.CutPrefix(k, lk)', '	lb, lk, _ := bergName(location + "/")\n	rest, ok := strings.CutPrefix(k, strings.TrimSuffix(lk, "/"))'),
    "length-not-corrected": ('		r.setLong(501, "manifest_length", n)\n', "		_ = n\n"),
    "delete-size-not-corrected": ('			f.setLong(104, "file_size_in_bytes", n)\n', "			_ = n\n"),
    "reference-kept": ('			f.setText(143, "referenced_data_file", m.move(e.of))\n', ""),
    "bounds-kept": ("bergDropKey(f, x.id, x.name, bergDeletePath)", "bergDropKey(f, x.id, x.name, 0)"),
    "puffin-property-kept": ('				p["referenced-data-file"] = m.move(name)\n', "				_ = name\n"),
    "statistics-kept": ('			set(x, "statistics-path")\n', "			_ = x\n"),
    "uuid-shared": ('		doc["table-uuid"] = m.uuid\n', ""),
    "log-kept": ('	doc["metadata-log"] = []any{}', '	_ = []any{}'),
    "write-path-kept": ('					p[key] = m.to + "/" + rest\n', "					_ = rest\n"),
    "numbers-as-floats": ("	d.UseNumber()\n	return d.Decode(v)", "	return d.Decode(v)"),
    "deleted-entries-count": ("		if status == 2 && w == nil {\n			return nil\n", "		if status == 9 && w == nil {\n			return nil\n"),
    "union-lost": ("		r.parts[r.field(id, name)] = append(binary.AppendVarint(choice, int64(len(v))), v...)", "		_ = choice\n		r.parts[r.field(id, name)] = append(binary.AppendVarint(nil, int64(len(v))), v...)"),
    "count-lost": ("		w.Write(binary.AppendVarint(binary.AppendVarint(nil, count), int64(len(out))))", "		w.Write(binary.AppendVarint(binary.AppendVarint(nil, count-1), int64(len(out))))"),
    "digest-of-names": ('			fmt.Fprintf(h, "%q %s %d %s\\n", p, f.Role, f.Size, f.SHA256)', '			fmt.Fprintf(h, "%q %s\\n", p, f.Role)'),
    "index-believed": ("		if f == nil || s.Size != f.Size || s.sm.man.ObjectSHA256 != f.SHA256 {", "		if _ = s; f == nil {"),
    "state-believed": ("	if t.digest() != x.State || ", "	if "),
    "base-not-read": ("		if sum != f.SHA256 {\n			return fmt.Errorf(\"%w: %s has other content", "		if _ = sum; false {\n			return fmt.Errorf(\"%w: %s has other content"),
    "any-base": ('	case newest != "" && (state == "" || state != ex.Base):', '	case newest != "" && state == "":'),
    "no-base": ('	case newest == "" && ex.Base != "":', '	case newest == "" && ex.Base == "-":'),
    "later-commit-unseen": ('path.Base(newest) != h.metadata["zeros3-table"] {', 'newest == "" {'),
    "scope-not-whole": ('StageRequest{Op: "edit", Stage: x.id, Whole: location}', 'StageRequest{Op: "edit", Stage: x.id}'),
    "not-read-before": ("	t, err := bergWalk(x.place(), name, false)\n	if err != nil {\n		return nil, fmt.Errorf(\"the staged", "	t, err := bergWalk(x.place(), name, false)\n	if false {\n		return nil, fmt.Errorf(\"the staged"),
    "snapshot-left": ("	defer func() { err = errors.Join(err, deleteSnapshotRemote(cfg, snap)) }()\n", ""),
    "stage-left": ("	defer func() { err = errors.Join(err, stage.discard()) }()\n", ""),
    "not-empty-unseen": ("err != nil || len(l) > 0 { // the stage's", "err != nil || len(l) < 0 { // the stage's"),
    "keep-drops-nothing": ("	maps.DeleteFunc(t.files, func(p string, _ *IcebergFile) bool { return !want[p] })\n", ""),
    "refs-stay": ('		doc["current-snapshot-id"], doc["refs"] = id, map', '		doc["current-snapshot-id"], doc["was"] = id, map'),
    "clean-young": ("now.Sub(f.modified) < older {", "now.IsZero() {"),
    "clean-hint": ("	named := map[string]bool{\"s3://\" + bucket + \"/\" + prefix + bergHint: true}", "	named := map[string]bool{}"),
    "clean-by-old": ("isBergMetadata(f.Path) && g > n {", "isBergMetadata(f.Path) && g > n+99 {"),
    "newest-by-name": ("			if len(found) == 0 || n > top {", "			if len(found) == 0 {"),
    "newest-guesses": ("	if len(found) > 1 {\n", "	if len(found) > 9 {\n"),
    "version-4": ("	case m.Version < 1 || m.Version > 3:", "	case m.Version < 1 || m.Version > 4:"),
    "encrypted": ("	case len(m.Keys) > 0:", "	case len(m.Keys) > 9:"),
    "order-unchecked": ("		if name < last {\n", "		if last == \"-\" {\n"),
    "plain-pages-kept": ("		case enc == 0 || typ == 2 && enc == 2: // plain", "		case typ == 2: // plain"),
    "data-page-place": ("				md.set(9, tcI64, to+first)", "				md.set(9, tcI64, to+first*0)"),
    "other-column-place": ("				md.set(9, tcI64, to+data-at)", "				md.set(9, tcI64, data)"),
    "selection-of-all-snapshots": ("live == nil || live[", "live != nil || live["),
    "renamed-unseen": ("if len(ids) > 1 || ids[f.id] && f.name != name {", "if len(ids) > 9 && f.name != name {"),
    "tree-content-unchecked": ("Size: &f.Size, SHA256: f.SHA256, CutAtRanges", "Size: &f.Size, SHA256: strings.Repeat(\"0\", 64), CutAtRanges"),
    "verify-rows": ("n != f.records {", "false {"),
    "verify-specs": ("!specs[m.spec] && ", "false && "),
    "verify-totals": ("err == nil && v != n {\n				bad(\"snapshot", "err == nil && false {\n				bad(\"snapshot"),
    "verify-ids": ("} else if ok && !ids[id] && id <= bergReserved {", "} else if false {"),
    "verify-refs": ("		if t.md.snapshot(r.Snapshot) == nil {\n			bad", "		if false {\n			bad"),
}

def main():
    repo, names = os.path.abspath(sys.argv[1]), sys.argv[2:] or list(DEFECTS)
    src = open(os.path.join(repo, "zeros3.go")).read()
    for n in names:
        assert src.count(DEFECTS[n][0]) == 1, (n, src.count(DEFECTS[n][0]))
    tests = tempfile.mktemp()
    subprocess.run(["go", "run", repo + "/testing-harnesses/deep-frontier/DF207/code/slice.go", repo, tests, "zeros3_df215_test.go", "zeros3_df215_group_test.go"], check=True)

    def one(n):
        d = tempfile.mkdtemp()
        try:
            for f in ("go.mod", "testdata", "docs"):
                os.symlink(os.path.join(repo, f), os.path.join(d, f))
            shutil.copy(tests, os.path.join(d, "zeros3_test.go"))
            open(os.path.join(d, "zeros3.go"), "w").write(src.replace(*DEFECTS[n]))
            r = subprocess.run(["go", "test", "-vet=off", "-gcflags=-N -l", "-run", "TestDF215", "-timeout", "90s", "."], cwd=d, capture_output=True, text=True, errors="replace")
            out = r.stdout + r.stderr
            which = sorted({l.split()[2] for l in out.splitlines() if l.startswith("--- FAIL")})
            if "build failed" in out or r.returncode and not which and "panic: " not in out:
                return n + ": DID NOT RUN " + out[-300:], False
            return n + ": " + ("caught by " + (", ".join(which) or "the time limit") if r.returncode else "SURVIVED"), bool(r.returncode)
        finally:
            shutil.rmtree(d)

    good = 0
    with ThreadPoolExecutor(3) as p:
        for line, ok in p.map(one, names):
            print(line, flush=True)
            good += ok
    os.unlink(tests)
    print("%d of %d caught" % (good, len(names)))


main()
