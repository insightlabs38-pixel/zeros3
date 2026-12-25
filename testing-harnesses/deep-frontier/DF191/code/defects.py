#!/usr/bin/env python3
"""Plants one defect at a time in a disposable copy of the tree and runs the DF191 tests. usage: defects.py COPY [NAME...]"""
import os, re, subprocess, sys, tempfile
W = sys.argv[1]
PART = os.environ.get("PART")  # i/n: every n-th
src = open(W + "/zeros3.go").read()
D = [
    ("writers of the scope not refused", "\t\t\tif !r.restore {\n\t\t\t\tif r.err = s.scopeClosed(r.bucket, r.key); r.err != nil {\n\t\t\t\t\tcontinue\n\t\t\t\t}\n\t\t\t}\n", ""),
    ("uploads begin in a closed scope", "cmpErr(s.ownFenced(bucket), s.scopeClosed(bucket, key))", "s.ownFenced(bucket)"),
    ("neighbour prefix closed", '\tif prefix != "" {\n\t\tf.list += "/"\n\t}\n\ts.commitMu', "\ts.commitMu"),
    ("overlapping restores", "if o.bucket == bucket && (strings.HasPrefix", "if false && (strings.HasPrefix"),
    ("scope stays closed", "s.restoring = slices.DeleteFunc(s.restoring,", "_ = slices.DeleteFunc(slices.Clone(s.restoring),"),
    ("chain of a key cut", "for n < len(steps) && steps[n].key == steps[n-1].key {", "for false {"),
    ("missing content not noticed", "ask && !s.haveManifest(r) || !ask && mans[i] == nil", "!s.haveManifest(r)"),
    ("sizes not compared", "} else if !ask && mans[i].TotalLength != sizes[r.uuid] {", "} else if false {"),
    ("no hold", "s.scopeHolds.Add(1)\n\t\t\treturn func() error", "return func() error"),
    ("hold never ends", "return func() error { s.scopeHolds.Add(-1); return nil }, nil", "return func() error { return nil }, nil"),
    ("budget not reserved", "\t\tif err := h.take(0, true); err != nil {\n\t\t\tholds.release()", "\t\tif err := h.take(0, true); false {\n\t\t\tholds.release()"),
    ("unique bytes by version", "err == nil && !seen[sum] {\n\t\t\t\t\t\tseen[sum] = true\n\t\t\t\t\t\ty.v", "err == nil {\n\t\t\t\t\t\tseen[sum] = true\n\t\t\t\t\t\ty.v"),
    ("reservation left", "\t\tdefer hold.release()\n\t\tdefer s.maintTouch()", "\t\t_ = hold\n\t\tdefer s.maintTouch()"),
    ("account not kept", "extends, r.restore, r.holds)", "extends, false, r.holds)"),
    ("state not compared", "if x.state = x.digest(); x.state != h.State {", "if x.state = x.digest(); false {"),
    ("order of keys", "if c.some && (e.Key < c.last || e.Key == c.last && !again) {", "if false {"),
    ("histories asked too late", 'o, err := rootHistCall(cfg.Dest, url.Values{"ask": {"1"}}, body)', 'o, err := HistoryOffer{}, error(nil)'),
    ("other generation taken for the same", "present && !bytes.Equal(raw,", "false && !bytes.Equal(raw,"),
    ("chunks in any order", "at := func(c syncChunkDescriptor) int { sum, _ := decodeHexSHA256(c.SHA256); return cfg.order[sum] }", "at := func(c syncChunkDescriptor) int { return 0 }"),
    ("half restored owner refused", "if !slices.ContainsFunc(keys, func(k ownKey) bool { return !s.ownLive(k, rows[k]) }) { // else", "if slices.ContainsFunc(keys, func(k ownKey) bool { return s.ownLive(k, rows[k]) }) { // else"),
    ("half restored owner refused by the client", 'return strings.HasPrefix(x.Root, "bucket:") && x.Missing }) {', "return false }) {"),
    ("foreign bucket taken", "if err == nil && resp.StatusCode != http.StatusNotFound {\n\t\t\t\terr = ownErr", "if err == nil && resp == nil {\n\t\t\t\terr = ownErr"),
]
for name, a, b in D if not PART else D[int(PART[0])::int(PART[2])]:
    if len(sys.argv) > 2 and not any(x in name for x in sys.argv[2:]):
        continue
    assert src.count(a) == 1, (name, src.count(a))
    open(W + "/zeros3.go", "w").write(src.replace(a, b))
    exe = tempfile.mktemp(dir=W)
    c = subprocess.run(["go", "test", "-vet=off", "-c", "-o", exe, "."], cwd=W, capture_output=True, text=True)
    if c.returncode:
        print(name, "| does not build:", c.stderr[:300], flush=True)
        continue
    r = subprocess.run([exe, "-test.run", "^TestDF191" + ("Owner" if "owner" in name or "foreign" in name else "[^O]"), "-test.v", "-test.timeout", "100s"], cwd=W, capture_output=True, text=True, errors="replace")
    failed = re.findall(r"^--- FAIL: (\S+)", r.stdout, re.M) or ["exit %d" % r.returncode] * (r.returncode != 0)
    print(name, "| caught by " + ", ".join(sorted(set(failed))) if failed else "| MISSED", flush=True)
    os.remove(exe)
open(W + "/zeros3.go", "w").write(src)
