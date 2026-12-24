"""usage: defects.py REPO WORKDIR: plants one defect at a time in a copy and says which named tests notice."""
import concurrent.futures, os, shutil, subprocess, sys

repo, work = sys.argv[1], sys.argv[2]
D = [  # what, old, new (first occurrence after the marker), marker
    ("edits go on between the namespace and the volumes", "		c.heads = heads\n", "		c.heads = heads\n		l.unlock()\n		time.Sleep(3 * time.Millisecond)\n		l.lock()\n", "func (s *Store) captureTry"),
    ("the captured state is a checkpoint of the engine's own", "c.frozen[vol] = d.freeze(false)", "c.frozen[vol] = d.freeze(true)", "func (s *Store) captureTry"),
    ("a checkpoint at rest is not kept", " || slices.Contains(d.own, d.head.Gen)", "", "func (s *Store) captureTry"),
    ("trees are looked at before the lock", "		c.heads = heads\n", "		for id, r := range heads {\n			if r.tree == nil {\n				c.heads[id] = r\n			}\n		}\n", "func (s *Store) captureTry"),
    ("a mount's generation is not taken from it", "delete(w.own, r.gen)", "_ = w", "func (s *Store) captureTry"),
    ("a mount owns what it finds", "t.own = map[uint64]bool{}", "t.own = map[uint64]bool{t.head.Gen: true}", "func (s *Store) newMount"),
    ("flushed edits after a crash are ignored", "info.Records > 0 ||", "info.Records < 0 ||", "func (s *Store) captureHeads"),
    ("a chunk kept only in a body counts for other manifests", "seen[sum] || s.knownPresent(sum, int(c.Length)) || whole {", "seen[sum] || s.knownPresent(sum, int(c.Length)) || whole {\n			seen[sum] = true", "func (s *Store) contentMissing"),
    ("manifests are stored before their content", "len(miss) > 0 {\n		o.Status", "false {\n		o.Status", "func (s *Store) SnapshotManifests"),
    ("the descriptor is not compared with its manifests", "m.TotalLength != e.Size ||", "false &&", "func (s *Store) SnapshotImport"),
    ("a resumed file is kept by its size", 'return err == nil && hex.EncodeToString(h.Sum(nil)) == f.sm.man.ObjectSHA256', "return err == nil", "func (t *exportStage) has"),
    ("a resumed chunk is kept unread", "sha256.Sum256((*buf)[:e.n]) == e.sum", "true", "func (r *FileTreeReader) exported"),
    ("a resumed block is kept unread", " && sha256.Sum256(buf[p:end]) == x.sum", "", "func (r *VolumeReader) wrote"),
    ("a refused capture leaves its snapshot", "s.captureUndo(made)", "_ = made", "func (s *Store) CaptureTake"),
    ("prune removes what another capture names", "named[m.root()] > 1", "false", "func (s *Store) CapturePrune"),
    ("other files are not refused", "exact && res.Others > 0", "false && exact", "func checkCaptureList"),
    ("a volume at rest is nobody's to remove", "m.Made = slices.ContainsFunc", "_ = slices.ContainsFunc", "func (s *Store) CaptureTake"),
]
src = open(repo + "/zeros3.go").read()


def run(i):
    what, old, new, mark = D[i]
    at = src.index(old, src.index(mark))
    d = f"{work}/d{i}"
    shutil.rmtree(d, ignore_errors=True)
    os.makedirs(d)
    for f in os.listdir(repo):
        if f.endswith(".go") or f in ("go.mod", "testdata") :
            if f != "zeros3.go":
                os.symlink(f"{repo}/{f}", f"{d}/{f}")
    open(d + "/zeros3.go", "w").write(src[:at] + new + src[at + len(old):])
    r = subprocess.run(["go", "test", "-count=1", "-vet=off", "-timeout", "90s", "-run", "TestDF179", "."], cwd=d, capture_output=True, text=True)
    lines = [l for l in r.stdout.splitlines() if l.startswith("--- FAIL") or l.startswith("panic")]
    shutil.rmtree(d)
    if r.returncode and not lines:
        return f"BROKEN  {what}: {(r.stdout + r.stderr)[-300:]}"
    return f"{'caught ' if r.returncode else 'MISSED '} {what}: {' '.join(l.split()[2] if l.startswith('---') else l for l in lines)}"


with concurrent.futures.ThreadPoolExecutor(2) as ex:
    for l in ex.map(run, [int(x) for x in sys.argv[3:]] or range(len(D))):
        print(l, flush=True)
