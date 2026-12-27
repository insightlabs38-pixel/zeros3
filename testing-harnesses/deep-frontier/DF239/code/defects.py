#!/usr/bin/env python3
# Planted defects for DF239's changes: each is applied to a copy of zeros3.go in a disposable worktree, the named tests run, and
# a defect counts as caught if they fail. Usage: defects.py WORKTREE (a checkout of the candidate). Prints one line per defect.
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
 ("workspace of another owner", '	if err := s.ownHas(o, "tree", id, errNoSuchFileTree); err != nil {\n		return err\n	}\n	if q.Beside != nil {', '	if q.Beside != nil {', 'TestDF239Owners'),
 ("derived bucket without its row", '	if o := s.ownerOf(fromKind, from); o != nil && kind == "bucket" {', '	if o := s.ownerOf(fromKind, from); o != nil && kind == "bucket" && false {', 'TestDF239Owners'),
]
for name, old, new, tests in D:
    if src.count(old) != 1:
        print(f"{name}: NOT APPLIED ({src.count(old)} matches)"); continue
    open(wt + '/zeros3.go', 'w').write(src.replace(old, new))
    r = subprocess.run(['go', 'test', '-count=1', '-run', '^(' + tests + ')$', '.'], cwd=wt, capture_output=True, text=True)
    print(f"{name}: {'caught' if r.returncode != 0 else 'MISSED'} by {tests}", flush=True)
open(wt + '/zeros3.go', 'w').write(src)
