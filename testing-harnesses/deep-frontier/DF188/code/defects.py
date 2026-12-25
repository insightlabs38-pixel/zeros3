#!/usr/bin/env python3
"""Plants one defect at a time in zeros3.go and runs the DF188 tests, which must fail. defects.py REPO [NAME...]"""
import os, subprocess, sys, tempfile, shutil
from concurrent.futures import ThreadPoolExecutor

DEFECTS = {
    "apply-each-part": ("	if g.recs = append(g.recs, rec); len(g.recs) < g.parts {\n		return nil\n	}", "	g.recs = append(g.recs, rec)\n	if len(g.recs) < g.parts {\n		g.parts, g.recs = h.parts, append([]journalRecord(nil), g.recs...)\n		var row transactionRow\n		_, rest, _ := parseTransactionPart(rec.payload)\n		t := transactionRows{r: binaryManifestReader{rest: rest}, index: h.base}\n		for ok, _ := t.next(&row); ok; ok, _ = t.next(&row) {\n			fn(h.record(&row, rec.seq))\n		}\n		return nil\n	}"),
    "gap-accepted": ("len(g.recs) == 0 || h.part != len(g.recs) || h.txn != g.txn || h.parts != g.parts || rec.seq != g.recs[0].seq+uint64(h.part)", "len(g.recs) == 0"),
    "no-fence": ("s.ensureFeature(journalCompact2Feature), s.ensureFeature(transactionFeature))", "s.ensureFeature(journalCompact2Feature))"),
    "seal-between-parts": ("for at < limit && (at < segEnd || open) {", "_ = open\n	for at < limit && at < segEnd {"),
    "fold-drops-receipt": ("		out.expired = h.receipt(p.txn) == 0\n", "		out.expired = p.txn[0] != 255\n"),
    "receipt-not-in-memory": ("	s.superseded.add(w.head.receiptEntry())\n	return nil\n}", "	return nil\n}"),
    "digest-ignored": ("case old != nil && old.etag != hex.EncodeToString(digest[:]):", "case old != nil && old.etag == \"\":"),
    "replace-forgets": ("			if !k.gone && !c.Replace {", "			if !k.gone && c.Replace {\n				return nil\n			}\n			if !k.gone {"),
    "move-removes-target": ("		if k := st.from; k != nil && k.set == nil && !k.added {", "		if k := st.from; k != nil && !k.added {"),
    "versions-lost": ("		it.hist.apply(s, seq)\n	}\n	s.superseded.add(w.head", "	}\n	s.superseded.add(w.head"),
    "version-ids-differ": ("	version := transactionVersion(h.txn, row.index)\n", "	version := transactionVersion(h.txn, row.index+1)\n"),
    "scan-skips-transactions": ("nil, nil\n	}\n	f := s.journal.log\n	var txn transactionParts\n", "nil, nil\n	}\n	f := s.journal.log\n	txn := transactionParts{}\n	defer func() { mans = mans[:0] }()\n"),
    "undone-after-durable": ("			if ok && batches > 0 {", "			if ok && batches > 99 {"),
    "no-budget-hold": ("	x.es = es\n	return nil\n}\n\n// ---- service", "	x.es = es[:0]\n	return nil\n}\n\n// ---- service"),
    "owner-scope-open": ("err = req.names(func(bucket string) error { return srv.store.ownHas(o, \"bucket\", bucket, errNoSuchBucket) })", "_ = o"),
    "fence-ignored": ("	if err := req.names(s.ownFenced); err != nil {\n		return err\n	}\n", ""),
    "rows-not-counted": ("	frames += s.txnRows.Swap(0) // a transaction's frame sets many\n", ""),
    "unit-tail": ("		whole = frames[max(0, end-txnTailBytes):end]\n", ""),
}

def main():
    repo, names = sys.argv[1], sys.argv[2:] or list(DEFECTS)
    src = open(os.path.join(repo, "zeros3.go")).read()

    def one(n):
        a, b = DEFECTS[n]
        assert src.count(a) == 1, (n, src.count(a))
        d = tempfile.mkdtemp()
        try:
            for f in os.listdir(repo):
                if f.endswith(".go") or f in ("go.mod", "testdata", "docs"):
                    os.symlink(os.path.join(repo, f), os.path.join(d, f))
            os.unlink(os.path.join(d, "zeros3.go"))
            open(os.path.join(d, "zeros3.go"), "w").write(src.replace(a, b))
            r = subprocess.run(["go", "test", "-vet=off", "-run", "TestDF188", "-timeout", "120s", "."], cwd=d, capture_output=True, text=True)
            out = r.stdout + r.stderr
            which = sorted({l.split()[2] for l in out.splitlines() if l.startswith("--- FAIL")})
            if "build failed" in out:
                print(n + ": BUILD FAILED " + out[:400], flush=True)
                return False
            print(n + ": " + ("caught by " + (", ".join(which) or "a crash") if r.returncode else "SURVIVED"), flush=True)
            return r.returncode != 0
        finally:
            shutil.rmtree(d)

    with ThreadPoolExecutor(2) as ex:
        sys.exit(not all(list(ex.map(one, names))))

main()
