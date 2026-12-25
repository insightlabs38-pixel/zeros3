"""usage: defects.py REPO WORKDIR: plants one defect at a time in a copy and says which TestDF181 tests notice."""
import concurrent.futures, os, shutil, subprocess, sys

repo, work = sys.argv[1], sys.argv[2]
D = [  # what, old, new (first occurrence after the marker), marker
    ("a difference is not compared with its result", "sha256.Sum256(frame) != to {", "to == [32]byte{} {", "func decodeSnapDiff"),
    ("a difference is taken against any old snapshot", "from != sha256.Sum256(oldFrame)", "from == [32]byte{}", "func decodeSnapDiff"),
    ("a shared key part ends inside a character", "string(r.take(r.count(len(r.rest))))", "r.text()", "func decodeSnapDiff"),
    ("a manifest counts as agreed after one row", "			out[d.Entries[j].ManifestUUID] = false\n", "			_ = out\n", "func snapAgreed"),
    ("moved bytes are not found", "if index == nil {", "if false {", "func appendByteEdits"),
    ("the rest of many manifests is forgotten", "next = lo + i", "next = 0", "func (s *Store) snapshotDiffManifests"),
    ("imported manifests become files", "	im.inlineOK = s.segmentsEnabled()\n", "", "func (s *Store) SnapshotManifests"),
    ("a refused difference ends the transfer", "return false, nil // whatever it is about", "return false, err // whatever it is about", "func transferSnapDiff"),
    ("a gap in the history is bridged", "	return errRootGap\n", "	return nil\n", "func rootDescends"),
    ("an unbroken descent is refused", "gen == h.gen && parent == h.commit", "false", "func rootDescends"),
    ("a check trusts a body for its parts", "return err == nil && len(bad) == 0 && v.proves(e), err", "return v.proves(e) || len(bad) < 0, nil", "func (v *SnapshotView) provesBody"),
    ("a check reads through protection sets and bodies", "s.casReadH(at[i].sum, nil, h); err != nil", "s.casRead(at[i].sum); err != nil", "func (s *Store) proveChunks"),
    ("a check stops at the first level of nodes", "			add(&mine, p.nodes)\n", "", "func (s *Store) rootNeeds"),
    ("an unreadable node is passed over", "				res.damaged(chunkSum{ref.sum, int64(ref.n)})\n", "", "func (s *Store) rootNeeds"),
    ("since hides what is new", "if !have[sum] {\n			need = append(need, chunkSum{sum, n})", "if len(have) == 0 {\n			need = append(need, chunkSum{sum, n})", "func (s *Store) rootNeeds"),
    ("a mend replaces healthy copies", "rerr != nil {", "rerr != nil || true {", "func (srv *Server) handleRootMend"),
    ("a mend uploads as usual", "s.casRepairPublish(rec.sum, rec.payload)", "func() error { _, err := s.casWrite(rec.payload); return err }()", "func (srv *Server) handleRootMend"),
    ("holds of a check are left", "			if s.vols.readers[key]--; s.vols.readers[key] <= 0 {", "			if false {", "func (s *Store) CheckRoot"),
    ("a replica that is ahead is updated", 'out.Status.State == "diverged" || out.Status.State == "ahead"', 'out.Status.State == "diverged"', "func updateReplica"),
    ("other content under the same number is overlooked", "x.Commitment != g.Commitment", "false", "func compareReplica"),
    ("a proof outlives its store", "	if r.Replica != dst.StoreID {", "	if false {", "func (r *replicaRecord) about"),
    ("a proof outlives its capture", "return g == nil || g.Commitment != p.Commitment", "return g == nil && p.Generation == 0", "func (r *replicaRecord) about"),
    ("the age of what a proof stands on is its own", "			p.OldestRead = r.Proofs[i].OldestRead\n", "			p.OldestRead = p.At\n", "func (r *replicaRecord) add"),
    ("a deleted member stays unnoticed", "if len(at.Missing) > 0 && src.at(h.Generation) != nil", "if len(at.Missing) < 0", "func updateReplica"),
    ("damage is recorded as a proof", "		if r.Damage == 0 {\n", "		if true {\n", "func updateReplica"),
]
src = open(repo + "/zeros3.go").read()


def run(i):
    what, old, new, mark = D[i]
    at = src.index(old, src.index(mark))
    d = f"{work}/d{i}"
    shutil.rmtree(d, ignore_errors=True)
    os.makedirs(d)
    for f in os.listdir(repo):
        if f.endswith(".go") or f in ("go.mod", "testdata"):
            if f != "zeros3.go":
                os.symlink(f"{repo}/{f}", f"{d}/{f}")
    open(d + "/zeros3.go", "w").write(src[:at] + new + src[at + len(old):])
    r = subprocess.run(["go", "test", "-count=1", "-vet=off", "-timeout", "90s", "-run", "TestDF181", "."], cwd=d, capture_output=True, text=True)
    lines = [l for l in r.stdout.splitlines() if l.startswith("--- FAIL") or l.startswith("panic")]
    shutil.rmtree(d)
    if r.returncode and not lines:
        return f"BROKEN  {what}: {(r.stdout + r.stderr)[-300:]}"
    return f"{'caught ' if r.returncode else 'MISSED '} {what}: {' '.join(l.split()[2] if l.startswith('---') else l for l in lines)}"


with concurrent.futures.ThreadPoolExecutor(2) as ex:
    for l in ex.map(run, [int(x) for x in sys.argv[3:]] or range(len(D))):
        print(l, flush=True)
