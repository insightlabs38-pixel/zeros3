#!/usr/bin/env python3
"""defects.py REPO WORK: plants each defect in a copy of the engine and runs DF171's tests, one after the other; every defect must be caught"""
import re, shutil, subprocess, sys
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
repo, work = Path(sys.argv[1]), Path(sys.argv[2]); src = (repo / "zeros3.go").read_text()
D = [
 ("memo ignores the edges", "			for _, u := range es {\n				w.sha(g.nodes[u].sha)\n			}\n", ""),
 ("memo without the options' signature", "		w := rgPW{b: append(sig[:], exe[:]...)}\n", "		w := rgPW{b: slices.Clone(exe[:])}\n		for _, v := range part[:1] {\n			w.b = append(w.b, g.nodes[v].obj.bucket...)\n		}\n"),
 ("every signed family counts as settled", "		old := g.pc.get('G', sig) != nil\n", "		old := true\n"),
 ("a memo never written", "			g.pc.put('G', sig, []byte{1})\n", ""),
 ("families settled by an incomplete pass", "signed && !g.famGap && g.deferred == 0 &&", "signed &&"),
 ("ages not signed", "		slices.SortFunc(ages, g.jointLater)\n", ""),
 ("journal after the save not read", "	if from != end {\n		if m := l.st", "	if false {\n		if m := l.st"),
 ("deletes after the save not read", "			bucket, key, ok, err := journalRootKey(rec)\n			if ok && err == nil {\n				if k", "			bucket, key, ok, err := journalRootKey(rec)\n			if ok && err == nil && rec.recType != recordTypeDeleteObjectRootV2 {\n				if k"),
 ("prunes after the save not read", "			if rec.recType == recordTypePruneHistory {\n				p, err := parsePrune", "			if false {\n				p, err := parsePrune"),
 ("pending families not kept", "	for _, f := range p.Families {\n", "	for _, f := range p.Families[:0] {\n"),
 ("the journal's anchor not compared", "err != nil || a != p.Anchor ||", "err != nil || a == p.Anchor && false ||"),
 ("folded history accepted", "last != end.offset || seq != end.seq || uint64(n) != end.seq-from.seq {\n			return errors.Join(errors.New(\"the journal after", "last != end.offset || seq != end.seq {\n			return errors.Join(errors.New(\"the journal after"),
 ("checksum not compared", "crc32.Checksum(b[n:], castagnoliTable) != binary.LittleEndian.Uint32(b[4:])", "false"),
 ("policy not compared", "err != nil || id != p.Ident", "err != nil || id == \"\""),
 ("progress written while all is due", "	whole := q.all != nil\n	q.mu.Unlock()\n	s.mu.Unlock()", "	whole := false\n	q.mu.Unlock()\n	s.mu.Unlock()"),
 ("rent forgets the time before a change", "		q.rent += q.held * max", "		q.rent = q.held * 0 * max"),
 ("a quarter of a dead cache waits", "	if optSweepShare*q.held >= float64(q.cache) {", "	if false {"),
 ("sweeps without a removal", "q.held = 0; q.pruned && q.all == nil", "q.held = 0; q.all == nil"),
 ("a snapshot's end unnoticed", "	if gone || files > 0", "	if gone && false || files > 0"),
 ("deleted directories hold drafts", "&& (c.lives == nil || c.lives[sc]) })", "})"),
 ("a deferred whole pass claims entries", "	if len(c.scopes) == 0 {\n		return //", "	if false {\n		return //"),
]
def one(i):
    n, a, b = D[i]
    if src.count(a) != 1: return f"NOT PLANTED ({src.count(a)}) {n}"
    d = work / f"d{i}"; shutil.rmtree(d, ignore_errors=True); d.mkdir(parents=True)
    for f in repo.glob("zeros3*_test.go"): (d / f.name).symlink_to(f)
    for f in ("go.mod",): shutil.copy(repo / f, d)
    (d / "testdata").symlink_to(repo / "testdata"); (d / "zeros3.go").write_text(src.replace(a, b))
    r = subprocess.run(["go", "test", "-vet=off", "-c", "-o", "t", "."], cwd=d, capture_output=True, text=True)
    if r.returncode: out = "DOES NOT BUILD " + n + r.stderr[-300:]
    else:
        r = subprocess.run(["./t", "-test.run", "TestDF171", "-test.timeout", "90s"], cwd=d, capture_output=True, text=True)
        f = sorted(set(re.findall(r"--- FAIL: (\w+)", r.stdout)))
        out = f"{'caught' if r.returncode else 'MISSED'}: {n}: {' '.join(f)}"
    shutil.rmtree(d); return out
only = [int(x) for x in sys.argv[3:]] or range(len(D))
with ThreadPoolExecutor(1) as ex:
    for l in ex.map(one, only): print(l, flush=True)
