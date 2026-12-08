#!/usr/bin/env python3
"""DF56 mutants: each misplaces or removes one barrier/check of section 4e, then
runs the DF56 tests on a copy of the tree. Usage: mutants.py REPO WORKDIR OUT.tsv"""
import os, shutil, subprocess, sys
repo, work, out = sys.argv[1:4]
only = set(sys.argv[4].split(",")) if len(sys.argv) > 4 else None
M = {
 "M1-frames-before-unit": ("""	written, err := commit(frames, j.writeOffset, first, len(recs), tail)""",
   """	j.writeFrames(frames)
	written, err := commit(frames, j.writeOffset, first, len(recs), tail)"""),
 "M2-seal-ignores-pending-units": ("""	for seg.units > 0 {
		m.cond.Wait() // a unit's frames are being written (section 4e)""", """	for false {
		m.cond.Wait() // a unit's frames are being written (section 4e)"""),
 "M3-no-journal-sync-before-seal": ("""	if err := s.journal.syncFile(); err != nil {
		return err
	}
	fireTestHook(hookTxnJournalSynced)""", """	fireTestHook(hookTxnJournalSynced)"""),
 "M4-no-predecessor-check": ("""		if _, err := jl.ReadAt(got, u.off-int64(len(u.tail))); err != nil || !bytes.Equal(got, u.tail) {""",
   """		if _, err := jl.ReadAt(got, u.off-int64(len(u.tail))); err != nil {"""),
 "M5-no-chain-check": ("""		if units[i].off != units[i-1].end() || units[i].first != units[i-1].first+uint64(units[i-1].n) {""",
   """		if false {"""),
 "M6-no-mac": ("""	if !hmac.Equal(mac.Sum(nil), sum) {""", """	if false && !hmac.Equal(mac.Sum(nil), sum) {"""),
 "M7-unit-not-pinned": ("""				rec.unit.seg = seg
				seg.units++""", ""),
 "M8-seal-sync-only-with-writer": ("""	if !s.txnFenced || s.journal == nil {""", """	if s.txnKey == nil || s.journal == nil {"""),
 "M9-redo-never-writes": ("""		k = i
		break
	}
	if k < 0 {""", """		break
	}
	if k < 0 {"""),
 "M10-unwritten-frames-sealable": ("""			if !ok {
				seg.noSeal = true
			}""", ""),
 "M11-unit-before-records": ("""	all = append(all, recs...)
	ref := &segUnitRef{}
	all = append(all, segRecord{sum: sha256.Sum256(data), data: data, unit: ref})""",
   """	ref := &segUnitRef{}
	all = append(all, segRecord{sum: sha256.Sum256(data), data: data, unit: ref})
	all = append(all, recs...)"""),
 "M12-no-fence": ("""	if err := s.ensureFeature(txnPubFeature); err != nil {
		return err
	}
	s.txnKey, s.txnTag""", """	s.txnKey, s.txnTag"""),
 "M13-redo-ignores-tail-past-chain": ("""	if err := f.Truncate(u.off + int64(len(chain))); err != nil {
		return 0, err
	}""", ""),
 "M14-panic-pins-segment": ("""		if !handed { // a panic (a simulated crash, or a fault) unwinds through the commit
			release(false)
		}""", """		_ = handed"""),
 "M15-panic-pins-segment-after-unit": ("""		if !released { // unwinding: whether the frames were written is unknown
			written(false)
		}""", """		_ = released"""),
}
src = open(os.path.join(repo, "zeros3.go")).read()
for name, (old, _) in M.items():
    assert src.count(old) == 1, name
from concurrent.futures import ThreadPoolExecutor
def one(item):
    name, (old, new) = item
    d = os.path.join(work, name)
    shutil.rmtree(d, ignore_errors=True)
    shutil.copytree(repo, d, ignore=shutil.ignore_patterns(".git", "testing-harnesses"))
    open(os.path.join(d, "zeros3.go"), "w").write(src.replace(old, new))
    p = subprocess.run(["go", "test", "-count=1", "-run", "^TestDF56", "-timeout", "10m", "."], cwd=d, capture_output=True, text=True)
    fails = [l.strip() for l in p.stdout.splitlines() if l.strip().startswith("--- FAIL")]
    build = "build failed" in p.stdout + p.stderr or "[build failed]" in p.stdout
    verdict = "BUILD-ERROR" if build else ("KILLED" if p.returncode != 0 else "SURVIVED")
    row = f"{name}\t{verdict}\t{';'.join(fails)[:300]}"
    print(row, flush=True)
    shutil.rmtree(d, ignore_errors=True)
    return row
with ThreadPoolExecutor(3) as ex:
    rows = list(ex.map(one, [it for it in M.items() if only is None or it[0] in only]))
open(out, "w").write("mutant\tverdict\tfailing\n" + "\n".join(rows) + "\n")
