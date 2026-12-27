package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

func (s *Store) stockPackagesBuild2171(ctx context.Context, q PackagesBuild) (res *PackagesBuilt, err error) {
	if q.Version != packagesAPI {
		return nil, psErr("version %d of package builds is not known; this server speaks %d", q.Version, packagesAPI)
	}
	if !validSnapshotUUID(q.Tree) {
		return nil, psErr("%q is no tree ID", q.Tree)
	}
	if len(q.Sources) > psSourcesMax || len(q.Locks) > psSourcesMax {
		return nil, psErr("at most %d sources and %d locks", psSourcesMax, psSourcesMax)
	}
	res = &PackagesBuilt{Tree: q.Tree, Status: "planned"}
	members := map[string]*PackageMember{}
	locks := map[string][]byte{}
	lockEco := map[string]string{}
	var base *psGen
	var head *FileTreeRoot
	exists := s.treeExists(q.Tree)
	if exists {
		if q.Create {
			return nil, fmt.Errorf("%w: tree %s exists", errVolumeConflict, q.Tree)
		}
		g, err := s.psOpen(q.Tree, 0)
		switch {
		case err == nil:
			base, head = g, g.rd.root
			defer g.close()
		case errors.Is(err, errNoSuchPackageSet):
			rd, err := s.FileTreeOpenReader(q.Tree, 0)
			if err != nil {
				return nil, err
			}
			l, err := rd.ReadDir("")
			head = rd.root
			rd.Close()
			if err != nil || len(l) > 0 {
				return nil, psConflict("tree %s holds files and is no package set", q.Tree)
			}
		default:
			return nil, err
		}
		if q.Expect != 0 && head.Gen != q.Expect {
			return nil, fmt.Errorf("%w: the head is %d, not %d", errVolumeConflict, head.Gen, q.Expect)
		}
	}
	baseKeys := map[string]bool{}
	if base != nil {
		res.Base = base.rd.root.Gen
		for i := range base.head.Content {
			baseKeys[base.head.Content[i].key()] = true
		}
		if !q.Fresh {
			for i := range base.head.Content {
				m := base.head.Content[i]
				m.Files = slices.Clone(m.Files)
				members[m.key()] = &m
			}
			for _, l := range base.head.Locks {
				b, err := treeReadAll(base.rd, l.Path, psLockMax)
				if err != nil {
					return nil, fmt.Errorf("lock %s of the base: %w", l.Name, err)
				}
				locks[l.Name], lockEco[l.Name] = b, l.Ecosystem
			}
		}
	}
	for _, x := range q.Remove {
		eco, name, version, err := psParseMemberRef(x)
		if err != nil {
			return nil, err
		}
		k := eco + " " + name + " " + version
		if members[k] == nil {
			return nil, psConflict("%s is not in the set", x)
		}
		delete(members, k)
	}
	for _, n := range q.Unlock {
		if _, ok := locks[n]; !ok {
			return nil, psConflict("the set has no lock %q", n)
		}
		delete(locks, n)
	}
	for _, l := range q.Locks {
		if !psLockNameOK(l.Name) {
			return nil, psErr("%q is no lock name: letters, digits, dot, dash and underscore", l.Name)
		}
		locks[l.Name], lockEco[l.Name] = l.Data, l.Ecosystem
	}
	needs := map[string][]psNeed{}
	for n, data := range locks {
		eco, l, _, err := psParseLock(data, lockEco[n])
		if err != nil {
			return nil, fmt.Errorf("lock %s: %w", n, err)
		}
		lockEco[n], needs[n] = eco, l
	}
	// The sources.
	var items []*psItem
	var refs []PackageSource
	for i, src := range q.Sources {
		l, rd, ref, ign, err := s.psScan(i, src, q.hostDirs)
		if rd != nil {
			defer rd.Close()
		}
		if err != nil {
			return nil, fmt.Errorf("source %s: %w", src, err)
		}
		res.Ignored += ign
		items, refs = append(items, l...), append(refs, ref)
	}
	if q.Only && len(needs) > 0 {
		goNeed, pyNeed := map[string]bool{}, map[string]bool{}
		for _, l := range needs {
			for _, n := range l {
				if n.eco == "go" {
					goNeed[n.name+" "+n.version+" "+n.kind] = true
					goNeed[n.name+" "+n.version+" info"] = true
				} else {
					pyNeed[n.name] = true
				}
			}
		}
		kept := items[:0]
		for _, it := range items {
			if it.eco == "go" && goNeed[it.name+" "+it.version+" "+it.kind] || it.eco == "pypi" && pyNeed[it.name] {
				kept = append(kept, it)
			} else {
				res.Skipped++
			}
		}
		items = kept
	}
	// What the base has by the same extents need not be read.
	byTarget := map[string]*PackageFile{}
	for _, m := range members {
		for i := range m.Files {
			byTarget[m.Files[i].Path] = &m.Files[i]
		}
	}
	var read []*psItem
	for _, it := range items {
		if f := byTarget[it.target()]; f != nil && base != nil && it.rd != nil && f.Size == it.size {
			a, err1 := cpTreeVersion(it.rd, mustStat(it.rd, it.rpath))
			bi, err2 := base.rd.Stat(f.Path)
			if err1 == nil && err2 == nil {
				if b, err := cpTreeVersion(base.rd, bi); err == nil && a == b {
					it.same, it.sha256 = true, f.SHA256
					res.Unread++
					continue
				}
			}
		}
		read = append(read, it)
	}
	err = psEach(ctx, read, func(it *psItem) error {
		if f := byTarget[it.target()]; f != nil && f.Size == it.size { // the base's file, by its digest alone
			if err := it.hash(); err != nil || it.sha256 == f.SHA256 {
				return err
			}
		}
		return it.read()
	})
	if err != nil {
		return nil, err
	}
	for _, it := range read {
		res.Read, res.ReadBytes = res.Read+1, res.ReadBytes+it.size
	}
	if q.Only && len(needs) > 0 { // Python's files by hash
		hashes := map[string]bool{}
		for _, l := range needs {
			for _, n := range l {
				for _, h := range n.hashes {
					hashes[n.name+" "+h] = true
				}
			}
		}
		kept := items[:0]
		for _, it := range items {
			if it.eco == "go" || hashes[it.name+" "+it.sha256] {
				kept = append(kept, it)
			} else {
				res.Skipped++
			}
		}
		items = kept
	}
	// Into the members.
	var took []psTaken
	seen := map[string]*psItem{}
	extended := map[string]bool{}
	for _, it := range items {
		t := it.target()
		if o := seen[t]; o != nil {
			if o.sha256 != it.sha256 {
				return nil, psConflict("%s: sources %s and %s have other bytes for it", t, refs[o.src], refs[it.src])
			}
			continue
		}
		seen[t] = it
		if f := byTarget[t]; f != nil {
			if f.SHA256 != it.sha256 || f.Size != it.size {
				return nil, psConflict("%s: the set has other bytes for this version (sha256 %s), %s has %s", t, f.SHA256, refs[it.src], it.sha256)
			}
			res.Same++
			continue
		}
		m := members[it.key()]
		if m == nil {
			m = &PackageMember{Ecosystem: it.eco, Name: it.name, Version: it.version, From: refs[it.src].String()}
			members[it.key()] = m
		} else if !q.Fresh && baseKeys[it.key()] {
			extended[it.key()] = true
		}
		f := PackageFile{Path: t, Kind: it.kind, Size: it.size, SHA256: it.sha256, H1: it.h1, RequiresPython: it.info.requiresPython}
		m.Files = append(m.Files, f)
		byTarget[t] = &m.Files[len(m.Files)-1]
		took = append(took, psTaken{it, t})
		res.Taken, res.TakenBytes = res.Taken+1, res.TakenBytes+it.size
		switch it.kind {
		case "mod":
			if m.Requires == nil {
				_, m.Requires = psGoModInfo(it.gomod)
			}
		case "info":
			m.Time = it.time
		case "wheel":
			sum := sha256.Sum256(it.meta)
			m.Files = append(m.Files, PackageFile{Path: t + ".metadata", Kind: "metadata", Size: int64(len(it.meta)), SHA256: hex.EncodeToString(sum[:]), Of: t})
			if m.Requires == nil {
				m.Requires = it.info.requires
			}
		}
		for i := range m.Files { // appends move them
			byTarget[m.Files[i].Path] = &m.Files[i]
		}
	}
	if len(members) > psMembersMax {
		return nil, psErr("%d members; at most %d", len(members), psMembersMax)
	}
	// Closures.
	var lockList []PackageLock
	needed := map[string]bool{}
	for _, n := range slices.Sorted(maps.Keys(locks)) {
		paths, cond, missing, err := psClosure(members, needs[n])
		if err != nil {
			return nil, fmt.Errorf("lock %s: %w", n, err)
		}
		for _, m := range missing {
			res.Missing = append(res.Missing, n+": "+m)
		}
		for _, c := range cond {
			res.Conditional = append(res.Conditional, n+": "+c)
		}
		for _, p := range paths {
			needed[p] = true
		}
		sum := sha256.Sum256(locks[n])
		lockList = append(lockList, PackageLock{Name: n, Ecosystem: lockEco[n], Path: psLockDir + n, SHA256: hex.EncodeToString(sum[:]), Entries: len(needs[n]), Needs: paths, Conditional: cond})
	}
	if q.Prune {
		for k, m := range members {
			if !slices.ContainsFunc(m.Files, func(f PackageFile) bool { return needed[f.Path] }) {
				delete(members, k)
			}
		}
	}
	h := &PackageSetHead{Locks: lockList, Sources: refs, Derivation: q.Derivation}
	for _, m := range members {
		h.Content = append(h.Content, *m)
	}
	if base != nil {
		h.Parents = append(h.Parents, PackageSetRef{q.Tree, base.rd.root.Gen, base.head.Root, "base"})
	}
	for _, p := range q.Parents {
		g, err := s.psOpen(p.Tree, p.Generation)
		if err != nil {
			return nil, fmt.Errorf("parent %s@%d: %w", p.Tree, p.Generation, err)
		}
		root, gen := g.head.Root, g.rd.root.Gen
		g.close()
		if p.Root != "" && p.Root != root {
			return nil, fmt.Errorf("%w: parent %s@%d has root %s, not %s", errVolumeConflict, p.Tree, gen, root, p.Root)
		}
		h.Parents = append(h.Parents, PackageSetRef{p.Tree, gen, root, "declared"})
	}
	h.finish()
	res.Root, res.Members, res.Files, res.Bytes, res.Locks = h.Root, h.Members, h.Files, h.Bytes, len(h.Locks)
	inNew := map[string]bool{}
	for i := range h.Content {
		k := h.Content[i].key()
		inNew[k] = true
		if !baseKeys[k] {
			res.Added++
		}
	}
	res.Extended = len(extended)
	for k := range baseKeys {
		if !inNew[k] {
			res.Removed++
		}
	}
	if len(res.Missing) > 0 {
		res.Status = "incomplete"
		if q.DryRun {
			return res, nil
		}
		return res, psConflict("the closure is not complete, %d missing: %s", len(res.Missing), strings.Join(res.Missing[:min(len(res.Missing), 20)], "; "))
	}
	if q.DryRun {
		return res, nil
	}
	ops := stockPSOps2171(q.Tree, base, h, locks, took)
	changes := slices.ContainsFunc(ops, func(op FileTreeOp) bool {
		return op.Op != "mkdir" && op.Path != psHeadFile && op.Path != psStatementFile
	})
	if base != nil && !q.Fresh && h.Root == base.head.Root && !changes { // the head and the statement only: lineage alone is no generation
		res.Status, res.Generation, res.Commitment = "unchanged", base.rd.root.Gen, hex.EncodeToString(base.rd.root.commit[:])
		return res, nil
	}
	for _, op := range ops {
		res.Written += int64(len(op.Data))
	}
	opt := FileTreeApplyOptions{Create: !exists}
	if head != nil {
		opt.Expect, opt.Commitment = head.Gen, head.commit
	}
	applied, err := s.FileTreeApply(q.Tree, opt, func(fn func(n int, op *FileTreeOp) error) error {
		for i := range ops {
			op := ops[i] // Apply changes some fields
			if op.File != "" {
				op.src, op.File = &psHostReader{path: op.File, want: op.SHA256}, ""
				op.SHA256 = ""
			}
			if err := fn(i+1, &op); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	res.Status, res.Generation, res.Commitment = applied.Status, applied.Root.Gen, hex.EncodeToString(applied.Root.commit[:])
	return res, nil
}

func stockPSOps2171(tree string, base *psGen, h *PackageSetHead, locks map[string][]byte, took []psTaken) []FileTreeOp {
	var removes, mkdirs, files []FileTreeOp
	dirs := map[string]bool{}
	dir := func(p string) {
		if d := path.Dir(p); d != "." {
			dirs[d] = true
		}
	}
	now := map[string]bool{}
	modules := map[string]bool{}
	for i := range h.Content {
		m := &h.Content[i]
		for _, f := range m.Files {
			now[f.Path] = true
		}
		if m.Ecosystem == "go" {
			modules[m.Name] = true
		}
	}
	derived := psDerived(h.Content)
	was := map[string][]byte{}
	if base != nil {
		was = psDerived(base.head.Content)
		gone := map[string]bool{}
		for i := range base.head.Content {
			m := &base.head.Content[i]
			for _, f := range m.Files {
				if !now[f.Path] {
					removes = append(removes, FileTreeOp{Op: "remove", Path: f.Path})
				}
			}
			if m.Ecosystem == "go" && !modules[m.Name] && !gone[m.Name] {
				gone[m.Name] = true
				removes = append(removes, FileTreeOp{Op: "remove", Path: psGoDir + psGoEscape(m.Name) + "/@v", All: true})
			}
		}
		for p := range was {
			if derived[p] == nil && !strings.HasSuffix(p, "/@v/list") { // a module's list goes with its @v
				removes = append(removes, FileTreeOp{Op: "remove", Path: p})
			}
		}
		for _, l := range base.head.Locks {
			if _, ok := locks[l.Name]; !ok {
				removes = append(removes, FileTreeOp{Op: "remove", Path: l.Path})
			}
		}
		// A removal below a directory that is removed whole is done by that one.
		removes = slices.DeleteFunc(removes, func(op FileTreeOp) bool {
			if i := strings.Index(op.Path, "/@v/"); i > 0 && !op.All {
				return gone[psGoModuleOfList(op.Path[:i]+"/@v/list")]
			}
			return false
		})
	}
	for _, t := range took {
		dir(t.path)
		if t.it.rd != nil {
			files = append(files, FileTreeOp{Op: "compose", Path: t.path, From: &ComposeSource{Tree: t.it.rd.root.Tree, Generation: t.it.rd.root.Gen, Path: t.it.rpath},
				SHA256: t.it.sha256, All: true, least: tableChunk})
		} else {
			files = append(files, FileTreeOp{Op: "put", Path: t.path, File: t.it.host, SHA256: t.it.sha256})
		}
		if t.it.kind == "wheel" {
			files = append(files, FileTreeOp{Op: "put", Path: t.path + ".metadata", Data: t.it.meta})
		}
	}
	for p, b := range derived {
		if !bytes.Equal(was[p], b) {
			dir(p)
			files = append(files, FileTreeOp{Op: "put", Path: p, Data: b})
		}
	}
	for _, l := range h.Locks {
		if base == nil || !slices.ContainsFunc(base.head.Locks, func(o PackageLock) bool { return o.Name == l.Name && o.SHA256 == l.SHA256 }) {
			dir(l.Path)
			files = append(files, FileTreeOp{Op: "put", Path: l.Path, Data: locks[l.Name]})
		}
	}
	dir(psStatementFile)
	files = append(files, FileTreeOp{Op: "put", Path: psStatementFile, Data: psStatement(tree, h)}, FileTreeOp{Op: "put", Path: psHeadFile, Data: h.encode()})
	for d := range dirs {
		mkdirs = append(mkdirs, FileTreeOp{Op: "mkdir", Path: d, All: true})
	}
	by := func(x, y FileTreeOp) int { return strings.Compare(x.Path, y.Path) }
	slices.SortFunc(removes, by)
	slices.SortFunc(mkdirs, by)
	slices.SortFunc(files[:len(files)-2], by)
	return append(append(removes, mkdirs...), files...)
}
