#!/usr/bin/env python3
"""Plants one defect at a time in a disposable worktree and runs the DF183 tests. usage: defects.py WORKTREE"""
import re, subprocess, sys, tempfile
W = sys.argv[1]
src = open(W + "/zeros3.go").read()
D = [
    ("change time ignored", "return fileIdent{uint64(st.Dev), st.Ino, st.Size, st.Mtim, st.Ctim}, true", "return fileIdent{uint64(st.Dev), st.Ino, st.Size, st.Mtim, syscall.Timespec{Sec: 1}}, true"),
    ("grown file's prefix not compared", "if [32]byte(h.Sum(nil)) != p.sum {\n\t\treturn false, nil", "if false {\n\t\treturn false, nil"),
    ("fresh file trusted by its times", "after != before || began.Sub(time.Unix(before.ctime.Unix())) < handoffSettle", "after != before"),
    ("writes in progress not awaited", "if err := f.writes.wait(ctx, wait); err != nil {", "if err := ctx.Err(); err != nil {"),
    ("writes not held", "if g := f.gate.Load(); g != nil {\n\t\t\tif limit", "if g := f.gate.Load(); g != nil && false {\n\t\t\tif limit"),
    ("old store closed under its readers", "for f.all.wait(context.Background(), 24*time.Hour) != nil {\n\t\t}\n", ""),
    ("instance not compared", "subtle.ConstantTimeCompare([]byte(st.Instance), []byte(req.Instance)) != 1", "false"),
    ("seal kept after a failure", "err = handoffUnseal(src, now)\n", "err = nil\n"),
    ("writer reopened after the commit", "} else if err == nil && now != nil && now.State == handoffMoved {\n\t\tf.change(&served{store: old.store, srv: f.rebuilt(old)", "} else if err == nil && now != nil && now.State == handoffMoved {\n\t\tf.change(&served{store: old.store, srv: old.srv"),
    ("other commands' lock ignored", "\tlock, err := acquireStoreLock(src, true)\n\tif err != nil {\n\t\treturn nil, fmt.Errorf(\"%w: another command", "\tlock, err := acquireStoreLock(src, false)\n\tif err != nil {\n\t\treturn nil, fmt.Errorf(\"%w: another command"),
]
for name, a, b in D:
    assert src.count(a) == 1, (name, src.count(a))
    open(W + "/zeros3.go", "w").write(src.replace(a, b))
    exe = tempfile.mktemp()
    c = subprocess.run(["go", "test", "-vet=off", "-c", "-o", exe, "."], cwd=W, capture_output=True, text=True)
    if c.returncode:
        print(name, "| does not build:", c.stderr[:300], flush=True)
        continue
    r = subprocess.run([exe, "-test.run", "^TestDF183", "-test.timeout", "60s"], cwd=W, capture_output=True, text=True)
    failed = re.findall(r"^--- FAIL: (\S+)", r.stdout, re.M)
    print(name, "| caught by " + ", ".join(failed) if failed else ("| caught (exit %d)" % r.returncode if r.returncode else "| MISSED"), flush=True)
    subprocess.run(["rm", "-f", exe])
open(W + "/zeros3.go", "w").write(src)
