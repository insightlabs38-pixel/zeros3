package main

import (
	"cmp"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// ---- snapshots ------------------------------------------------------------------------------

// tableEditLeaf is a manifest while a change edits it.
type tableEditLeaf struct {
	row    *tableManifest // as it was; nil: a new one
	spec   *iceSpec
	types  []*iceType
	files  []tableFile // what is alive in it, once it is read
	gone   []tableFile // what this change removes
	read   bool
	dirty  bool
	extra  int64    // bytes of entries that this change put in
	lo, hi [][]byte // the partitions in it, by field
	null   []bool
}

// covers reports whether the leaf's partitions span part, and in how many fields they are not one value.
func (l *tableEditLeaf) covers(part [][]byte) (ok bool, wide int) {
	for i, t := range l.types {
		switch {
		case part[i] == nil && !l.null[i]:
			return false, 0
		case part[i] == nil:
			if l.lo[i] != nil {
				wide++
			}
			continue
		case l.lo[i] == nil || t.compare(part[i], l.lo[i]) < 0 || t.compare(part[i], l.hi[i]) > 0:
			return false, 0
		}
		if l.null[i] || t.compare(l.lo[i], l.hi[i]) != 0 {
			wide++
		}
	}
	return true, wide
}

func (l *tableEditLeaf) span(part [][]byte) {
	for i, t := range l.types {
		if part[i] == nil {
			l.null[i] = true
			continue
		}
		if l.lo[i] == nil || t.compare(part[i], l.lo[i]) < 0 {
			l.lo[i] = part[i]
		}
		if l.hi[i] == nil || t.compare(part[i], l.hi[i]) > 0 {
			l.hi[i] = part[i]
		}
	}
}

func icePartCompare(types []*iceType, a, b [][]byte) int { // null comes first
	for i, t := range types {
		switch {
		case a[i] == nil && b[i] == nil:
			continue
		case a[i] == nil:
			return -1
		case b[i] == nil:
			return 1
		}
		if c := t.compare(a[i], b[i]); c != 0 {
			return c
		}
	}
	return 0
}

func (e *tableEdit) editLeaf(m *tableManifest, spec *iceSpec) (*tableEditLeaf, error) {
	types, err := e.m.partTypes(spec)
	n := len(types)
	l := &tableEditLeaf{row: m, spec: spec, types: types, lo: make([][]byte, n), hi: make([][]byte, n), null: make([]bool, n), read: m == nil, dirty: m == nil}
	if m == nil || err != nil {
		return l, err
	}
	if len(m.sums) == n {
		for i, s := range m.sums {
			l.lo[i], l.hi[i], l.null[i] = s.lo, s.hi, s.null
		}
	}
	return l, nil
}

// size is what the entries of a leaf take before compression, or about that: one that was not read has entries of the size each.
func (l *tableEditLeaf) size(each int64) (n int64) {
	if !l.read {
		return int64(l.row.live())*each + l.extra
	}
	if l.row == nil {
		return l.extra
	}
	for i := range l.files {
		n += int64(len(l.files[i].append(nil, l.types)))
	}
	return n
}

func (e *tableEdit) load(l *tableEditLeaf) error {
	if l.read {
		return nil
	}
	leaf, err := e.v.leaf(l.row)
	if err != nil {
		return err
	}
	for _, f := range leaf.files {
		if f.status != tableDeleted {
			f.status = tableKept
			l.files = append(l.files, f)
		}
	}
	l.read = true
	return nil
}

// commit makes the next snapshot of a branch out of its last one, the files that come, and what the change removes.
func (e *tableEdit) commit(ctx context.Context, ref string, adds []tableFile) error {
	x, m, v := e.x, e.m, e.v
	b, there := m.Refs[ref]
	if !there && ref != "main" {
		return tableErr("there is no branch %q", ref)
	}
	if there && b.Type != "branch" {
		return tableErr("%q is a tag, which stays where it is", ref)
	}
	parent := m.snapshot(b.ID)
	rows, err := v.manifests(parent)
	if err != nil {
		return err
	}
	var work []*tableEditLeaf
	for i := range rows {
		r := &rows[i]
		if r.content != 0 {
			return tableErr("snapshot %d has delete files, which are not known here", parent.ID)
		}
		if r.live() == 0 {
			continue // it said what an older snapshot removed
		}
		spec := m.spec(r.spec)
		if spec == nil {
			return fmt.Errorf("%w: partition specification %d", errTableFile, r.spec)
		}
		l, err := e.editLeaf(r, spec)
		if err != nil {
			return err
		}
		work = append(work, l)
	}
	id, seq := tableRandomID(), m.LastSeq+1
	if e.as != nil {
		if id = e.as.ID; m.snapshot(id) != nil {
			return tableConflict("there is a snapshot %d", id)
		}
	}
	for m.snapshot(id) != nil {
		id = tableRandomID()
	}
	removed, err := e.remove(ctx, work)
	if err != nil {
		return err
	}
	if len(adds)+len(removed) == 0 && e.as == nil {
		return nil
	}
	var in, out, inBytes, outBytes int64
	parts := map[string]bool{}
	note := func(f *tableFile, spec int, rows, size *int64) {
		*rows, *size = *rows+f.rows, *size+f.size
		parts[fmt.Sprintf("%d %x", spec, f.part)] = true
	}
	for i := range adds {
		adds[i].snap, adds[i].seq, adds[i].fsq = id, seq, seq
		note(&adds[i], m.DefaultSpec, &in, &inBytes)
	}
	for _, f := range removed {
		note(f.file, f.spec, &out, &outBytes)
	}
	if x.SameRows && (len(removed) == 0 || in != out) {
		return tableErr("same_rows: the files that go have %d rows and those that come %d", out, in)
	}
	if work, err = e.place(work, adds); err != nil {
		return err
	}
	if len(removed) > 0 {
		if work, err = e.join(work); err != nil {
			return err
		}
	}
	list, err := e.write(work, id, seq)
	if err != nil {
		return err
	}
	s := &tableSnapshot{ID: id, Seq: seq, Time: e.now, List: e.at(fmt.Sprintf("%ssnap-%d.avro", tableMeta, id)), Summary: map[string]string{}}
	schema := m.CurrentSchema
	s.SchemaID = &schema
	for k, val := range x.Summary {
		s.Summary[k] = val
	}
	op := "append"
	if e.as != nil {
		for k, val := range e.as.Summary {
			s.Summary[k] = val
		}
		if op = s.Summary["operation"]; op == "" {
			op = "overwrite"
		}
	}
	switch {
	case e.as != nil:
	case x.SameRows:
		op = "replace"
	case len(removed) > 0 && len(adds) > 0:
		op = "overwrite"
	case len(removed) > 0:
		op = "delete"
	}
	s.Summary["operation"] = op
	if x.OpID != "" {
		s.Summary[tableOpKey] = x.OpID
	}
	set := func(k string, n int64) { s.Summary[k] = strconv.FormatInt(n, 10) }
	some := func(k string, n int64) {
		if n > 0 {
			set(k, n)
		}
	}
	some("added-data-files", int64(len(adds)))
	some("added-records", in)
	some("added-files-size", inBytes)
	some("deleted-data-files", int64(len(removed)))
	some("deleted-records", out)
	some("removed-files-size", outBytes)
	set("changed-partition-count", int64(len(parts)))
	files, records, size := int64(0), int64(0), int64(0)
	for i := range list {
		files, records = files+int64(list[i].live()), records+list[i].rAdded+list[i].rKept
	}
	sized := true
	if parent != nil {
		s.Parent = &parent.ID
		if size, err = strconv.ParseInt(parent.Summary["total-files-size"], 10, 64); err != nil {
			sized = false
		}
	}
	set("total-data-files", files)
	set("total-records", records)
	for _, k := range []string{"total-delete-files", "total-position-deletes", "total-equality-deletes"} {
		set(k, 0)
	}
	if sized {
		set("total-files-size", size+inBytes-outBytes)
	}
	rel, _ := strings.CutPrefix(s.List, m.Location+"/")
	e.put(rel, tableEncodeList(list, id, b.ID, seq))
	m.Snapshots, m.LastSeq, e.dirty = append(m.Snapshots, s), seq, true
	e.point(ref, id, "branch")
	r := e.res
	r.Snapshot, r.Seq, r.Added, r.Removed, r.AddedRows, r.RemovedRows = id, seq, len(adds), len(removed), in, out
	return nil
}

// point makes ref name a snapshot.
func (e *tableEdit) point(ref string, id int64, kind string) {
	r := e.m.Refs[ref]
	if r.ID == id && r.Type != "" {
		return
	}
	r.ID, r.Type = id, cmp.Or(r.Type, kind)
	e.m.Refs[ref], e.dirty = r, true
	if ref == "main" {
		e.m.Current = &id
		e.m.SnapshotLog = append(e.m.SnapshotLog, tableLogEntry{id, e.now})
	}
}

type tableRemoved struct {
	file *tableFile
	spec int
}

// remove takes what the change removes out of the leaves.
func (e *tableEdit) remove(ctx context.Context, work []*tableEditLeaf) (out []tableRemoved, err error) {
	x := e.x
	if len(x.Remove) == 0 && len(x.RemoveWhere) == 0 && !x.RemoveAll {
		return nil, nil
	}
	want := map[string]bool{}
	for _, p := range x.Remove {
		if rel, err := e.v.rel(p); err == nil {
			p = rel
		}
		if want[p] {
			return nil, tableErr("%s is to be removed twice", p)
		}
		want[p] = true
	}
	var f *tableFilter
	if len(x.RemoveWhere) > 0 {
		if f, err = e.m.filter(x.RemoveWhere, e.schema()); err != nil {
			return nil, err
		}
	}
	var todo []*tableManifest
	of := map[*tableManifest]*tableEditLeaf{}
	for _, l := range work {
		if x.RemoveAll || len(want) > 0 || f.manifest(l.row) {
			of[l.row] = l
			todo = append(todo, l.row)
		}
	}
	left := len(want)
	var partly []string
	done := errors.New("all are found")
	err = e.v.leaves(todo, func(m *tableManifest, leaf *tableLeaf) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		l := of[m]
		if l == nil {
			return fmt.Errorf("%w: manifests", errTableFile)
		}
		l.read = true
		for i := range leaf.files {
			d := leaf.files[i]
			if d.status == tableDeleted {
				continue
			}
			d.status = tableKept
			goes := x.RemoveAll
			if !goes && len(want) > 0 {
				rel, err := e.v.rel(d.path)
				if err != nil {
					return err
				}
				if want[rel] {
					goes = true
					delete(want, rel)
				}
			}
			if !goes && f != nil && f.file(&d, l.spec, false) {
				if goes = f.file(&d, l.spec, true); !goes {
					partly = append(partly, d.path)
				}
			}
			if !goes {
				l.files = append(l.files, d)
				continue
			}
			l.gone, l.dirty = append(l.gone, d), true
			out = append(out, tableRemoved{&leaf.files[i], l.spec.ID})
		}
		if left > 0 && len(want) == 0 && f == nil && !x.RemoveAll {
			return done // every file named is found
		}
		return nil
	})
	if err != nil && err != done {
		return nil, err
	}
	if len(want) > 0 {
		names := make([]string, 0, len(want))
		for p := range want {
			names = append(names, p)
		}
		slices.Sort(names)
		return nil, tableConflict("%d files to remove are not in the branch, the first is %s", len(names), names[0])
	}
	if len(partly) > 0 {
		return nil, tableConflict("%d files have rows that remove_where means, and others, or do not say; the first is %s", len(partly), partly[0])
	}
	return out, nil
}

// place puts new files into leaves: where their partition is, or next to it, while there is room; then into new ones.
func (e *tableEdit) place(work []*tableEditLeaf, adds []tableFile) ([]*tableEditLeaf, error) {
	if len(adds) == 0 {
		return work, nil
	}
	spec := e.m.spec(e.m.DefaultSpec)
	fresh, err := e.editLeaf(nil, spec)
	if err != nil {
		return nil, err
	}
	types := fresh.types
	slices.SortStableFunc(adds, func(a, b tableFile) int { return icePartCompare(types, a.part, b.part) })
	each, sizes := int64(0), map[*tableEditLeaf]int64{}
	for i := range adds {
		each += int64(len(adds[i].append(nil, types)))
	}
	each /= int64(len(adds))
	for _, l := range work {
		if l.spec == spec {
			sizes[l] = l.size(each)
		}
	}
	room := func(l *tableEditLeaf) int64 { return tableLeafBytes - sizes[l] }
	for len(adds) > 0 {
		n, size := 0, int64(0)
		for n < len(adds) && icePartCompare(types, adds[0].part, adds[n].part) == 0 {
			size += int64(len(adds[n].append(nil, types)))
			n++
		}
		group := adds[:n]
		adds = adds[n:]
		part := group[0].part
		var best, full, near *tableEditLeaf
		width, fullWidth := 0, 0
		for _, l := range work {
			if l.spec != spec {
				continue
			}
			if ok, wide := l.covers(part); ok {
				if room(l) >= size && (best == nil || wide < width || wide == width && room(l) < room(best)) {
					best, width = l, wide
				} else if room(l) < size && wide > 0 && (full == nil || wide < fullWidth) {
					full, fullWidth = l, wide
				}
			} else if room(l) >= size && len(types) > 0 && (near == nil || icePartCompare(types, l.lo, near.lo) > 0) && icePartCompare(types, l.lo, part) <= 0 {
				near = l
			}
		}
		if best = cmp.Or(best, full, near); best == nil {
			if len(fresh.files) == 0 {
				work = append(work, fresh)
			}
			best = fresh // write divides it if it gets too long
		} else if err := e.load(best); err != nil {
			return nil, err
		}
		best.files, best.dirty = append(best.files, group...), true
		sizes[best] += size
		best.extra += size
		best.span(part)
		if best == fresh && room(best) <= 0 {
			if fresh, err = e.editLeaf(nil, spec); err != nil {
				return nil, err
			}
		}
	}
	return work, nil
}

// join brings leaves that removals left nearly empty together with a neighbour.
func (e *tableEdit) join(work []*tableEditLeaf) ([]*tableEditLeaf, error) {
	for i := 0; i < len(work); i++ {
		l := work[i]
		if l.row == nil || len(l.gone) == 0 || len(l.files) == 0 {
			continue
		}
		mine := l.size(0)
		each := mine / int64(len(l.files))
		if mine >= tableLeafBytes/4 {
			continue
		}
		var best *tableEditLeaf // the last one before it that has room, or any
		before := func(o *tableEditLeaf) bool { return icePartCompare(l.types, o.lo, l.lo) <= 0 }
		for _, o := range work {
			if o == l || o.spec != l.spec || o.read && len(o.files) == 0 || o.size(each)+mine > tableLeafBytes*3/4 {
				continue
			}
			if best == nil || before(o) && (!before(best) || icePartCompare(l.types, o.lo, best.lo) > 0) {
				best = o
			}
		}
		if best == nil {
			continue
		}
		if err := e.load(best); err != nil {
			return nil, err
		}
		for k := range l.files {
			best.span(l.files[k].part)
		}
		best.files, best.gone, best.dirty = append(best.files, l.files...), append(best.gone, l.gone...), true
		work = slices.Delete(work, i, i+1)
		i--
	}
	return work, nil
}

// write stores the leaves that changed and returns the rows of the list, in the order of their partitions.
func (e *tableEdit) write(work []*tableEditLeaf, id, seq int64) (out []tableManifest, err error) {
	n := 0
	for _, l := range work {
		if !l.dirty {
			e.res.Reused++
			out = append(out, *l.row)
			continue
		}
		slices.SortStableFunc(l.files, func(a, b tableFile) int {
			return cmp.Or(icePartCompare(l.types, a.part, b.part), cmp.Compare(a.seq, b.seq), strings.Compare(a.path, b.path))
		})
		sizes, total := make([]int64, len(l.files)), int64(0)
		for i := range l.files {
			sizes[i] = int64(len(l.files[i].append(nil, l.types)))
			total += sizes[i]
		}
		pieces := max(1, (total+tableLeafBytes/4)/tableLeafBytes)
		each := total / pieces
		for first := true; first || len(l.files) > 0; first = false {
			k, size := 0, int64(0)
			for k < len(l.files) && (size < each || pieces == 1) {
				size += sizes[k]
				k++
			}
			files := slices.Clone(l.files[:k])
			l.files, sizes = l.files[k:], sizes[k:]
			pieces--
			if first {
				for _, f := range l.gone {
					f.status, f.snap = tableDeleted, id
					files = append(files, f)
				}
			}
			row := tableManifest{path: e.at(fmt.Sprintf("%s%d-m%d.avro", tableMeta, id, n)), spec: l.spec.ID, seq: seq, minSeq: seq, snap: id}
			n++
			row.count(files, l.types)
			b := tableEncodeLeaf(files, e.schema(), l.spec, l.types)
			row.length = int64(len(b))
			rel, _ := strings.CutPrefix(row.path, e.m.Location+"/")
			e.put(rel, b)
			e.res.Manifests++
			out = append(out, row)
			pieces = max(pieces, 1)
		}
	}
	at := map[int][]*iceType{}
	for _, l := range work {
		at[l.spec.ID] = l.types
	}
	slices.SortStableFunc(out, func(a, b tableManifest) int {
		if c := cmp.Compare(a.spec, b.spec); c != 0 {
			return c
		}
		for i, t := range at[a.spec] {
			if i < len(a.sums) && i < len(b.sums) {
				if c := icePartCompare([]*iceType{t}, [][]byte{a.sums[i].lo}, [][]byte{b.sums[i].lo}); c != 0 {
					return c
				}
			}
		}
		return cmp.Compare(a.minSeq, b.minSeq)
	})
	return out, nil
}

// count fills in what the row says of the entries.
func (m *tableManifest) count(files []tableFile, types []*iceType) {
	m.sums = make([]tableSummary, len(types))
	for i := range files {
		f := &files[i]
		switch f.status {
		case tableAdded:
			m.added, m.rAdded = m.added+1, m.rAdded+f.rows
		case tableKept:
			m.kept, m.rKept = m.kept+1, m.rKept+f.rows
		default:
			m.gone, m.rOut = m.gone+1, m.rOut+f.rows
		}
		if f.status != tableDeleted {
			m.minSeq = min(m.minSeq, f.seq)
		}
		for j, t := range types {
			s := &m.sums[j]
			switch b := f.part[j]; {
			case b == nil:
				s.null = true
			case t.floating() && iceFloat(b) != iceFloat(b):
				s.nan = 1
			default:
				if s.lo == nil || t.compare(b, s.lo) < 0 {
					s.lo = b
				}
				if s.hi == nil || t.compare(b, s.hi) > 0 {
					s.hi = b
				}
			}
		}
	}
}

// ---- branches, tags, and what goes ------------------------------------------------------------

func (m *tableMetadata) ancestors(id int64) (out []*tableSnapshot) {
	for s := m.snapshot(id); s != nil && len(out) <= len(m.Snapshots); s = m.snapshot(*s.Parent) {
		if out = append(out, s); s.Parent == nil {
			break
		}
	}
	return out
}

func (e *tableEdit) refs() error {
	m := e.m
	for _, x := range e.x.Refs {
		old, there := m.Refs[x.Name]
		if x.Name == "" || len(x.Name) > 200 || !utf8.ValidString(x.Name) {
			return tableErr("%q is no name of a branch or tag", x.Name)
		}
		if x.IfSnapshot != nil && *x.IfSnapshot != old.ID {
			return tableConflict("%s is at snapshot %d, expected %d", x.Name, old.ID, *x.IfSnapshot)
		}
		if x.Remove {
			if !there || x.Name == "main" {
				return tableErr("there is no branch or tag %q that can be removed", x.Name)
			}
			delete(m.Refs, x.Name)
			e.dirty = true
			continue
		}
		id := x.Snapshot
		if id == 0 {
			from, ok := m.Refs[cmp.Or(x.From, "main")]
			if !ok {
				return tableErr("there is no branch or tag %q with a snapshot", cmp.Or(x.From, "main"))
			}
			id = from.ID
		} else if x.From != "" {
			return tableErr("%s: a snapshot or another branch, not both", x.Name)
		}
		if m.snapshot(id) == nil {
			return fmt.Errorf("%w: snapshot %d", errNoSuchTable, id)
		}
		kind := cmp.Or(x.Type, old.Type, "branch")
		if kind != "branch" && kind != "tag" || there && kind != old.Type || x.Name == "main" && kind != "branch" {
			return tableErr("%s: a new reference is a branch or a tag, and stays what it is", x.Name)
		}
		if x.FastForward && there && !slices.ContainsFunc(m.ancestors(id), func(s *tableSnapshot) bool { return s.ID == old.ID }) {
			return tableConflict("snapshot %d does not descend from %d, where %s is", id, old.ID, x.Name)
		}
		e.point(x.Name, id, kind)
	}
	return nil
}

// expire forgets snapshots, and lists the files that only they had.
func (e *tableEdit) expire() error {
	x, m := e.x.Expire, e.m
	if x == nil {
		return nil
	}
	before := int64(1)<<62 - 1
	if x.Before != "" {
		t, err := time.Parse(time.RFC3339Nano, x.Before)
		if err != nil {
			return tableErr("a time is given as RFC 3339, not %q", x.Before)
		}
		before = t.UnixMilli()
	}
	if x.Keep < 0 {
		return tableErr("expire: keep is a number of snapshots")
	}
	stay := map[int64]bool{}
	for _, r := range m.Refs {
		stay[r.ID] = true
		if r.Type == "branch" {
			for i, s := range m.ancestors(r.ID) {
				if i < max(x.Keep, 1) || s.Time >= before {
					stay[s.ID] = true
				}
			}
		}
	}
	if x.Snapshots != nil {
		only := map[int64]bool{}
		for _, id := range x.Snapshots {
			if m.snapshot(id) == nil {
				return fmt.Errorf("%w: snapshot %d", errNoSuchTable, id)
			}
			if slices.ContainsFunc(mapValues(m.Refs), func(r tableRef) bool { return r.ID == id }) {
				return tableConflict("a branch or tag names snapshot %d", id)
			}
			only[id] = true
		}
		stay = map[int64]bool{}
		for _, s := range m.Snapshots {
			if !only[s.ID] {
				stay[s.ID] = true
			}
		}
	}
	var gone, left []*tableSnapshot
	for _, s := range m.Snapshots {
		if stay[s.ID] || s.Time >= before {
			left = append(left, s)
		} else {
			gone = append(gone, s)
		}
	}
	if len(gone) == 0 {
		return nil
	}
	lists := func(l []*tableSnapshot) (all []tableManifest, err error) {
		seen := map[string]bool{}
		for _, s := range l {
			rows, err := e.v.manifests(s)
			if err != nil {
				return nil, err
			}
			for _, r := range rows {
				if !seen[r.path] {
					seen[r.path] = true
					all = append(all, r)
				}
			}
		}
		return all, nil
	}
	old, err := lists(gone)
	if err != nil {
		return err
	}
	keep, err := lists(left)
	if err != nil {
		return err
	}
	used := map[string]bool{}
	for i := range keep {
		used[keep[i].path] = true
	}
	dead := tablePointers(old, func(r *tableManifest) bool { return !used[r.path] })
	files := map[string]int64{}
	if err := e.v.leaves(dead, func(_ *tableManifest, l *tableLeaf) error {
		for i := range l.files {
			if f := &l.files[i]; f.status != tableDeleted { // what it says of one that it removed is in the manifest that had it
				files[f.path] = f.size
			}
		}
		return nil
	}); err != nil {
		return err
	}
	if len(files) > 0 {
		if err := e.v.leaves(tablePointers(keep, nil), func(_ *tableManifest, l *tableLeaf) error {
			for i := range l.files {
				if f := &l.files[i]; f.status != tableDeleted {
					delete(files, f.path)
				}
			}
			return nil
		}); err != nil {
			return err
		}
	}
	drop := func(at string, size int64) error {
		rel, err := e.v.rel(at)
		if err == nil {
			e.drop[rel] = size
			if e.here[rel] { // it came with this change
				delete(e.drop, rel)
				e.data = slices.DeleteFunc(e.data, func(op FileTreeOp) bool { return op.Path == rel })
			}
		}
		return err
	}
	for _, r := range dead {
		if err := drop(r.path, r.length); err != nil {
			return err
		}
	}
	for _, s := range gone {
		if err := drop(s.List, 0); err != nil {
			return err
		}
	}
	for p, size := range files {
		if err := drop(p, size); err != nil {
			return err
		}
		e.res.BytesDeleted += size
	}
	m.Snapshots, e.dirty = left, true
	e.res.Expired, e.res.FilesDeleted = len(gone), len(files)
	for i := len(m.SnapshotLog) - 1; i >= 0; i-- { // the history before a gap says nothing any more
		if !slices.ContainsFunc(left, func(s *tableSnapshot) bool { return s.ID == m.SnapshotLog[i].ID }) {
			m.SnapshotLog = m.SnapshotLog[i+1:]
			break
		}
	}
	return nil
}

func mapValues[K comparable, V any](m map[K]V) (out []V) {
	for _, v := range m {
		out = append(out, v)
	}
	return out
}

// ---- tables from elsewhere ----------------------------------------------------------------------

// rebase writes every manifest and list anew for this tree. from finds what the old ones name; place says where a data file is here.
func (e *tableEdit) rebase(old *tableMetadata, from *tableView, place func(f *tableFile, rel string, had bool) (string, error)) error {
	m := e.m
	delete(m.Properties, tableNameProp) // which means one table
	m.Location, m.UUID, m.MetadataLog, e.dirty, e.moved = tableLocation(e.v.id), e.v.id, nil, true, true
	if from == e.v { // the older files speak of the other table
		e.drop[tableMetaPath(e.v.version)] = 0
		for _, l := range old.MetadataLog {
			if rel, err := from.rel(l.File); err == nil {
				e.drop[rel] = 0
			}
		}
	}
	done, n := map[string]*tableManifest{}, 0
	stem := fmt.Sprintf("%sr%x", tableMeta, tableRandomID()&0xffffffffff)
	for i, s := range m.Snapshots {
		rows, err := from.manifests(s)
		if err != nil {
			return err
		}
		for j := range rows {
			r := &rows[j]
			if d := done[r.path]; d != nil {
				*r = *d
				continue
			}
			if r.content != 0 {
				return tableErr("snapshot %d has delete files, which are not known here", s.ID)
			}
			spec := old.spec(r.spec)
			leaf, err := from.leaf(r)
			if err != nil {
				return err
			}
			types, err := old.partTypes(spec)
			if err != nil {
				return err
			}
			files := slices.Clone(leaf.files)
			for k := range files {
				f := &files[k]
				rel, rerr := from.rel(f.path)
				if rel, err = place(f, rel, rerr == nil); err != nil {
					return err
				}
				f.path = e.at(rel)
			}
			was := r.path
			b := tableEncodeLeaf(files, m.schema(m.CurrentSchema), spec, types)
			rel := fmt.Sprintf("%s-m%d.avro", stem, n)
			n++
			r.path, r.length = e.at(rel), int64(len(b))
			e.put(rel, b)
			e.res.Manifests++
			d := *r
			done[was] = &d
		}
		if from == e.v { // its own older files
			if rel, err := from.rel(s.List); err == nil {
				e.drop[rel] = 0
			}
		}
		c := *s
		c.List = e.at(fmt.Sprintf("%s-snap-%d.avro", stem, s.ID))
		parent := int64(0)
		if s.Parent != nil {
			parent = *s.Parent
		}
		rel, _ := strings.CutPrefix(c.List, m.Location+"/")
		e.put(rel, tableEncodeList(rows, s.ID, parent, s.Seq))
		m.Snapshots[i] = &c
	}
	if from == e.v {
		for p := range done {
			if rel, err := from.rel(p); err == nil {
				e.drop[rel] = 0
			}
		}
	}
	return nil
}

func iceReadAll(in *composeInput) ([]byte, error) {
	b := make([]byte, in.size)
	if in.size == 0 {
		return b, nil
	}
	r := in.open(0, in.size)
	defer r.Close()
	_, err := io.ReadFull(r, b)
	return b, err
}

func tableAddress(at string) (bucket, key string, err error) {
	for _, scheme := range []string{"s3://", "s3a://", "s3n://"} {
		if rest, ok := strings.CutPrefix(at, scheme); ok {
			if bucket, key, ok = strings.Cut(rest, "/"); ok && bucket != "" && key != "" {
				return bucket, key, nil
			}
		}
	}
	return "", "", tableErr("%q is no s3://BUCKET/KEY", at)
}

// adopt takes over an Iceberg table out of the store's buckets: its metadata written anew, its data files as they are.
func (e *tableEdit) adopt(ctx context.Context) error {
	s := e.v.s
	h := s.rootSources()
	defer h.held.close()
	open := func(at string) (*composeInput, ComposeSource, error) {
		long := ""
		for old := range e.x.Import.Moved {
			if strings.HasPrefix(at, old) && len(old) > len(long) {
				long = old
			}
		}
		at = e.x.Import.Moved[long] + at[len(long):]
		b, k, err := tableAddress(at)
		if err != nil {
			return nil, ComposeSource{}, err
		}
		src := ComposeSource{Bucket: b, Key: k}
		in, res, err := h.held.open(&src)
		if err != nil {
			return nil, src, fmt.Errorf("%s: %w", at, err)
		}
		src.Version, src.ETag = res.Version, res.ETag
		return in, src, nil
	}
	read := func(at string) ([]byte, error) {
		in, _, err := open(at)
		if err != nil {
			return nil, err
		}
		if in.size > tableMaxFile {
			return nil, tableErr("%s has %d bytes", at, in.size)
		}
		return iceReadAll(in)
	}
	b, err := read(e.x.Import.Metadata)
	if err != nil {
		return err
	}
	old, err := parseTableMetadata(b)
	if err != nil {
		return err
	}
	switch e.x.Import.History {
	case "", "all":
	case "current":
		old.Refs, old.SnapshotLog = map[string]tableRef{}, nil
		cur := old.Current
		old.Snapshots = slices.DeleteFunc(old.Snapshots, func(x *tableSnapshot) bool { return cur == nil || x.ID != *cur })
		if cur != nil {
			old.Refs["main"] = tableRef{ID: *cur, Type: "branch"}
			old.SnapshotLog = []tableLogEntry{{*cur, old.LastUpdated}}
		}
	default:
		return tableErr("history is all or current, not %q", e.x.Import.History)
	}
	from := &tableView{s: s, id: e.v.id, meta: old, far: read}
	e.m = old.clone()
	if e.m.Properties[tableMapping] != "" {
		e.m.Properties[tableByName] = "true"
	}
	for _, k := range []string{"write.data.path", "write.metadata.path", "write.object-storage.path", "write.folder-storage.path"} {
		delete(e.m.Properties, k) // its files lie in the tree
	}
	e.m.Properties["zeros3.imported-from"] = e.x.Import.Metadata
	at := map[string]string{}
	return e.rebase(old, from, func(f *tableFile, rel string, had bool) (string, error) {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if to := at[f.path]; to != "" && (e.here[to] || f.status == tableDeleted) {
			return to, nil
		}
		if !had || !strings.HasPrefix(rel, "data/") {
			d := sha256.Sum256([]byte(f.path))
			rel = fmt.Sprintf("data/imported/%x-%s", d[:8], tableEscape(path.Base(f.path)))
		}
		at[f.path] = rel
		if f.status == tableDeleted { // it may be gone there; if not, a manifest of an older snapshot has it too
			return rel, nil
		}
		in, src, err := open(f.path)
		if err != nil {
			return "", err
		}
		if in.size != f.size {
			return "", tableErr("%s has %d bytes, and the table says %d", f.path, in.size, f.size)
		}
		e.here[rel], e.dirs[path.Dir(rel)] = true, true
		e.data = append(e.data, FileTreeOp{Op: "compose", Path: rel, From: &src})
		return rel, nil
	})
}
