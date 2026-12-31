#!/usr/bin/env python3
# Planted defects for DF239's changes: each is applied to a copy of zeros3.go in a disposable worktree, the named tests run, and
# a defect counts as caught if they fail (a defect that does not build is reported as such). Usage: defects.py WORKTREE [new]
# [NAME...] (a checkout of the candidate; new: only the integration slice's, or those named). Prints one line per defect.
import subprocess, sys, shutil
wt = sys.argv[1]
src = open(wt + '/zeros3.go').read()
D = [
 ("lineage of another copy believed", 'if s.ftElsewhere(y, x) { // so', 'if false && s.ftElsewhere(y, x) { // so', 'TestDF239CopiesApart'),
 ("copies not renumbered", 'req.Base != nil && s.ftApart(ours.root, theirs.root))', 'false)', 'TestDF239(CopiesApart|WorkspaceCopies)'),
 ("no named base for copies", '		if base.copy { // the lines of two copies', '		if false && base.copy { // the lines of two copies', 'TestDF239WorkspaceCopies'),
 ("beside not marked as a copy", 'Members: c.Members, Copy: true}}', 'Members: c.Members}}', 'TestDF239WorkspaceCopies'),
 ("owner tree check skipped", 'err := srv.store.ownTree(ownScope(r), op, rawQuery, body) //', 'err := srv.store.ownTree(nil, op, rawQuery, body) //', 'TestDF239Owners'),
 ("merge source of another owner", '		for _, id := range []string{tree, req.From.ID} {', '		for _, id := range []string{tree} {', 'TestDF239Owners'),
 ("batch with chunks below a prefix", '			if len(op.Chunks) > 0 || len(op.Ranges) > 0 || op.From != nil {', '			if false {', 'TestDF239Owners'),
 ("derived bucket without its row", '	if o := s.ownerOf(fromKind, from); o != nil && kind == "bucket" {', '	if o := s.ownerOf(fromKind, from); o != nil && kind == "bucket" && false {', 'TestDF239Owners'),
]
# The integration slice (owner scope of collections and derivations, a collection as a capture member): defects.py WORKTREE new
N = [
 ("records list not cut to the owner's", 'if s.ownHas(o, "records", id, errNoSuchRecords) != nil { // below an owner\'s prefix only its own (DF239)', 'if o == nil && s.ownHas(o, "records", id, errNoSuchRecords) != nil { //', 'TestDF239Compose'),
 ("records request not checked", 'if err := srv.store.ownRecords(ownScope(r), op, rawQuery); err != nil {', 'if err := srv.store.ownRecords(nil, op, rawQuery); err != nil {', 'TestDF239Compose'),
 ("owner import names store nodes", '\t\tif !inFile && in.owner != nil {', '\t\tif false {', 'TestDF239Compose'),
 ("derive inputs of another owner", '\t\t\tif err := s.ownHas(o, kind, id, none); err != nil {\n\t\t\t\treturn fmt.Errorf("input %s: %w", in.Name, err)', '\t\t\tif err := s.ownHas(nil, kind, id, none); err != nil {\n\t\t\t\treturn fmt.Errorf("input %s: %w", in.Name, err)', 'TestDF239Compose'),
 ("derive output without the owner", '\t\tif err = s.ownDerived("tree", req.Series, "tree", rn.out.id); err != nil {', '\t\tif err = error(nil); err != nil {', 'TestDF239Compose'),
 ("captures do not hold collections", '\t\t\t\t\t\tif m := &c.Members[i]; m.Kind != "snapshot" {\n\t\t\t\t\t\t\tl = append(l, volKey(m.ID, m.Generation))', '\t\t\t\t\t\tif m := &c.Members[i]; m.Kind != "snapshot" && m.Kind != "records" {\n\t\t\t\t\t\t\tl = append(l, volKey(m.ID, m.Generation))', 'TestDF239Compose'),
 ("records retention ignores captures", '\treturn s.retainRoots(recordKind, id, gens[:max(0, len(gens)-max(keep, 1))])', '\tn := 0\n\tfor _, g := range gens[:max(0, len(gens)-max(keep, 1))] {\n\t\tif s.removeRootsIf(recordKind, id, []uint64{g}, false, nil) == nil {\n\t\t\tn++\n\t\t}\n\t}\n\treturn n, nil', 'TestDF239Compose'),
 ("collections not named apart", '\t\tif s.ownLive(k, rows[k]) {\n\t\t\tout = append(out, k.String())', '\t\tif s.ownLive(k, rows[k]) && false {\n\t\t\tout = append(out, k.String())', 'TestDF239Compose'),
 ("fork of a capture with a collection", '\tif err := captureRecordsMember(members); err != nil { // compared, forked, applied, reverted, sent: not yet (DF239)', '\tif err := error(nil); err != nil { //', 'TestDF239Compose'),
 ("new collection without the owner's row", '\t\t\treturn s.recordsCreateAs(id, q.q.Get("note"))', '\t\t\treturn s.RecordsCreate(q.q.Get("note"))', 'TestDF239Compose'),
]
if len(sys.argv) > 2 and sys.argv[2] == 'new':
    D = [d for d in N if len(sys.argv) == 3 or d[0] in sys.argv[3:]]
for name, old, new, tests in D:
    if src.count(old) != 1:
        print(f"{name}: NOT APPLIED ({src.count(old)} matches)"); continue
    open(wt + '/zeros3.go', 'w').write(src.replace(old, new))
    if subprocess.run(['go', 'vet', '.'], cwd=wt, capture_output=True).returncode != 0:
        print(f"{name}: NOT BUILT", flush=True); continue
    r = subprocess.run(['go', 'test', '-count=1', '-run', '^(' + tests + ')$', '.'], cwd=wt, capture_output=True, text=True)
    print(f"{name}: {'caught' if r.returncode != 0 else 'MISSED'} by {tests}", flush=True)
open(wt + '/zeros3.go', 'w').write(src)
