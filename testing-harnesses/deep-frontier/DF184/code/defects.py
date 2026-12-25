#!/usr/bin/env python3
"""Plants one defect at a time in a copy of the engine and runs the tests of DF184 on it. usage: defects.py REPO WORKDIR [N...]"""
import os, shutil, subprocess, sys
repo, work = sys.argv[1:3]; pick = [int(x) for x in sys.argv[3:]]
D = [
 ("a bucket is known by its name alone", 'k.id += "\\x00" + r.Created.UTC().Format(time.RFC3339Nano)', 'k.id += "\\x00"'),
 ("two claims: the later one wins", "if x := k.index(r); by[x] != nil {\n\t\t\t\tby[x] = nil", "if x := k.index(r); by[x] != nil {\n\t\t\t\tby[x] = o"),
 ("a snapshot gets no owner", 'if err := s.ownDerived("bucket", d.SourceBucket, "snapshot", d.SnapshotID); err != nil {', "if err := error(nil); err != nil {"),
 ("a captured snapshot gets no owner", "if o := s.ownerOf(\"bucket\", m.Bucket); o != nil {\n\t\t\t\tclaims", "if o := s.ownerOf(\"bucket\", m.Bucket); o == nil && o != nil {\n\t\t\t\tclaims"),
 ("commits do not see the fence", "if r.err = s.ownFenced(r.bucket); r.err != nil {", "if s.ownFenced(r.bucket) == nil && r.err != nil {"),
 ("uploads do not see the fence", "if err := s.ownFenced(bucket); err != nil {\n\t\treturn \"\", err", "if err := s.ownFenced(bucket); err != nil && false {\n\t\treturn \"\", err"),
 ("no fence after a crash", "if s.ownHere(o) && (o.rec.State == ownerDetaching", "if false && (o.rec.State == ownerDetaching"),
 ("the fence does not wait for commits", "s.commitMu.Lock()\n\tdefer s.commitMu.Unlock()\n\tf := maps.Clone(s.owners.fence)", "f := maps.Clone(s.owners.fence)"),
 ("detach removes whatever is there", "return errOwnerChanged\n\t\t\t\t\t}\n\t\t\t\t\treturn nil", "return nil\n\t\t\t\t\t}\n\t\t\t\t\treturn nil"),
 ("detach leaves the history", "if err := s.ApplyHistoryPrune(&p); err != nil {\n\t\treturn err\n\t}\n\tif err := s.DeleteBucket", "if err := s.DeleteBucket"),
 ("attach gives a new creation time", "s.createBucketAt(k.id, *rows[k].Created)", "s.createBucketAt(k.id, time.Now().UTC())"),
 ("the only copy of a detached bucket can be deleted", "if err := s.ownNeeds(id); err != nil {", "if err := s.ownNeeds(id); err != nil && false {"),
 ("old checkpoints stay", "for id := range old {", "for id := range map[string]bool{} {"),
 ("delete ignores captures of others", 'if name := mine[x]; name != "" && mine', 'if name := mine[x]; name == "?" && mine'),
 ("delete forgets the snapshots", 'case "snapshot":\n\t\t\terr = s.dropSnapshot(k.id)', 'case "snapshot":'),
 ("the archive check skips generations", "same = b != nil && b.commit == r.commit", "same = b != nil && b.commit == r.commit || true"),
 ("restore overwrites a bucket", "if n := cmp.Or(rename[k.id], k.id); !detached && s.HeadBucket(n) == nil {", 'if n := ""; !detached && s.HeadBucket(n) == nil {'),
 ("a view shows every bucket", 'buckets = slices.DeleteFunc(buckets, func(b bucketEntry) bool { return', 'buckets = slices.DeleteFunc(buckets, func(b bucketEntry) bool { return false &&'),
 ("a copy reads any bucket", "return refuse(b)", "return false && refuse(b)"),
 ("compose reads any source", 'if y.id != "" && s.ownHas(o, y.kind, y.id, y.none) != nil {', 'if y.id == "?" && s.ownHas(o, y.kind, y.id, y.none) != nil {'),
 ("a handle works for any owner", "if x == nil || s.ownHas(o, \"volume\", x.req.Volume, errVolumeNoHandle) != nil {", "if x == nil {"),
 ("other operations pass", 'if !ownerOps[r.Method+" "+rawPath] && !strings.HasPrefix(rawPath, zeros3VolumePrefix) {', "if false {"),
 ("export takes any root", 'need(kind, id, none)\n\t\t\t}\n\t\t}\n\t\tif b := q.Get("base")', '_, _ = id, none\n\t\t\t}\n\t\t}\n\t\tif b := q.Get("base")'),
 ("a volume made in a view has no owner", "s.volumeCreateFor(ownScope(r), req.Size", "s.volumeCreateFor(nil, req.Size"),
 ("a foreign change of a record is not noticed", "s.owners.events.Add(1)", "_ = id"),
 ("a group too large for a unit fails", "if size > maxPackedChunkBytes {", "if size < 0 {"),
 ("the second half of a large group is dropped", "s.runRootGroup(batch[len(batch)/2:])", ""),
 ("unknown files are lost", 'if rec != nil {\n\t\tif err := put(ownerFile, rec); err != nil {', 'if rec != nil {\n\t\tt.Remove("quota.json")\n\t\tif err := put(ownerFile, rec); err != nil {'),
]
os.makedirs(work, exist_ok=True)
subprocess.run(f"cp {repo}/*.go {repo}/go.mod {work}/ && rm -rf {work}/testdata && cp -r {repo}/testdata {work}/", shell=True, check=True)
src = open(f"{repo}/zeros3.go").read(); missed = 0
for n, (name, a, b) in enumerate(D, 1):
    if pick and n not in pick: continue
    assert src.count(a) == 1, (n, name, src.count(a))
    open(f"{work}/zeros3.go", "w").write(src.replace(a, b))
    c = subprocess.run(["go", "test", "-vet=off", "-c", "-o", f"{work}/t"], cwd=work, capture_output=True, text=True)
    if c.returncode: print(f"{n:2} DOES NOT BUILD {name}: {c.stderr[-300:]}", flush=True); missed += 1; continue
    try:
        r = subprocess.run([f"{work}/t", "-test.run", "TestDF184", "-test.timeout", "90s"], cwd=work, capture_output=True, text=True)
        out = r.stdout + r.stderr
        hit = [l.split()[2] for l in out.splitlines() if l.startswith("--- FAIL")] or (["panic or timeout"] if r.returncode else [])
    except Exception as e: hit = [str(e)]
    missed += not hit
    print(f"{n:2} {'caught' if hit else 'MISSED'} {name}: {', '.join(hit)}", flush=True)
print("missed or not built:", missed)
