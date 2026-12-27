#!/usr/bin/env python3
"""defects.py REPO [NAME]: each (or the one whose name contains NAME) planted defect of section 16zr2 in a copy of REPO's zeros3.go, then TestDF235Recovery*; caught = a test fails."""
import os, shutil, subprocess, sys, tempfile
repo = sys.argv[1]
D = [
 ("check ignores rules", 'diff("bucket "+b.Name+" lifecycle", recoveryShort(x.Lifecycle), recoveryShort(b.Lifecycle))', ''),
 ("plan's SHA-256 not checked", 'if want != p.Sum {\n\t\treturn nil, recErr("%s is damaged', 'if false && want != p.Sum {\n\t\treturn nil, recErr("%s is damaged'),
 ("owner rehomed without its buckets", '\t\tif !s.ownLive(k, rows[k]) {\n\t\t\treturn false, nil', '\t\tif false && !s.ownLive(k, rows[k]) {\n\t\t\treturn false, nil'),
 ("renamed though it differs", '\tif !c.Same {\n\t\treturn c, recErr("the store in %s differs', '\tif false && !c.Same {\n\t\treturn c, recErr("the store in %s differs'),
 ("a source's other rules overwritten", '} else if b.Lifecycle != "" && l == nil {', '} else if b.Lifecycle != "" && l.record() != b.Lifecycle {'),
 ("another plan's staging taken", 'if json.Unmarshal(b, &m) != nil || m.Plan != p.Sum {', 'if json.Unmarshal(b, &m) != nil {'),
 ("uncovered roots not listed", '\t\tif r := &p.Roots[i]; len(r.Covered) == 0 {', '\t\tif r := &p.Roots[i]; false && len(r.Covered) == 0 {'),
 ("a bucket with content made empty", '\t\tif s.HeadBucket(b.Name) != nil && !empty[b.Name] {', '\t\tif false && s.HeadBucket(b.Name) != nil && !empty[b.Name] {'),
 ("archive roots matched by ID alone", 'return r.Kind == "bucket" && r.ID == ar.Bucket && ar.Prefix == "" && ar.State == r.Commitment', 'return r.Kind == "bucket" && r.ID == ar.Bucket'),
]
w = tempfile.mkdtemp()
subprocess.run(["git", "-C", repo, "worktree", "add", "-q", "--detach", w], check=True)
try:
    for f in os.listdir(repo):
        if f.startswith("zeros3") and f.endswith(".go"):
            shutil.copy(os.path.join(repo, f), w)
    src = open(os.path.join(repo, "zeros3.go")).read()
    caught = 0
    only = sys.argv[2] if len(sys.argv) > 2 else ""
    D[:] = [d for d in D if only in d[0]]
    for name, a, b in D:
        assert src.count(a) == 1, name
        open(os.path.join(w, "zeros3.go"), "w").write(src.replace(a, b))
        r = subprocess.run(["go", "test", "-run", "TestDF235Recovery", "-count=1", "."], cwd=w, capture_output=True, text=True)
        ok = r.returncode != 0 and "FAIL" in r.stdout
        caught += ok
        line = next((l.strip() for l in r.stdout.splitlines() if "df235_test.go" in l), "")
        print(f"{'caught' if ok else 'MISSED'}: {name}: {line[:160]}", flush=True)
    print(f"{caught} of {len(D)} caught")
finally:
    subprocess.run(["git", "-C", repo, "worktree", "remove", "--force", w])
