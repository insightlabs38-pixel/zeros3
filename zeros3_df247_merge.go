package main

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode/utf8"
)

// =============================================================================
// 16zz8. Record collections merged by key, and as members of workspaces (`zeros3 records merge`, DF247)
//
// Two collections that went on from one generation are brought together record by record: what one side alone changed since that
// base is taken as it is, what both changed to the same value is no conflict, and what both changed otherwise is one, listed with
// what the key had at the base and has on both sides. With a conflict nothing is published; the request then says for each such key
// (or for all) which side counts, or what the record shall be. The result is the next generation of the first collection (ours).
//
// Cost. Both comparisons are RecordsDiff's: subtrees that two generations share are not read, and rows move as they are encoded, so
// no value is read or written again. If only the other side changed, its map is named as it is.
//
// The base. A generation made by a merge names the one it took as its origin, as a fork does; a generation without one of its own
// keeps its parent's. So a root says what it includes: the generations of its own collection up to itself, those of its
// origin, and so on. The base is the newest generation that both sides include. Equal IDs are no proof of a common line: two
// stores' copies of one collection that both went on number one line twice. A generation that this store's line of its collection does
// not have is such a stranger, and then, or when the sides took each other's states crosswise, or when generations that are gone may
// have included more, the base is not guessed: the request names it.
// =============================================================================

var (
	errRecordsBase     = fmt.Errorf("%w: no base for the merge", errRecordsConflict)
	errRecordsMerge    = errors.New("records: both sides changed the same records")
	hookRecordsMerging = "records-merge-planned"
)

const (
	recMergeListed  = 1000 // conflicts in one answer, unless asked otherwise
	recMergeLineage = 1 << 16
)

// RecordsAt names a generation of a collection.
type RecordsAt struct {
	ID         string `json:"id"`
	Generation uint64 `json:"generation,omitempty"` // 0: the head
	Commitment string `json:"commitment,omitempty"` // refuse any other
}

func (a RecordsAt) String() string { return fmt.Sprintf("%s@%d", a.ID, a.Generation) }

// RecordsResolve says what a record that both sides changed shall be.
type RecordsResolve struct {
	Key   string
	Take  string // ours, theirs, value or delete
	Value []byte // with value
}

type recResolveWire struct {
	Key   *string `json:"key,omitempty"`
	Key64 []byte  `json:"key_base64,omitempty"`
	Take  string  `json:"take"`
	Value *string `json:"value,omitempty"`
	Val64 []byte  `json:"value_base64,omitempty"`
}

func (r RecordsResolve) MarshalJSON() ([]byte, error) {
	w := recResolveWire{Take: r.Take}
	if utf8.ValidString(r.Key) {
		w.Key = &r.Key
	} else {
		w.Key64 = []byte(r.Key)
	}
	if r.Take == "value" {
		if v := string(r.Value); utf8.ValidString(v) {
			w.Value = &v
		} else {
			w.Val64 = r.Value
		}
	}
	return json.Marshal(w)
}

func (r *RecordsResolve) UnmarshalJSON(b []byte) error {
	var w recResolveWire
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&w); err != nil {
		return fmt.Errorf("%w: %v", errRecords, err)
	}
	if (w.Key != nil) == (w.Key64 != nil) || w.Value != nil && w.Val64 != nil || (w.Value != nil || w.Val64 != nil) != (w.Take == "value") {
		return fmt.Errorf("%w: a resolution has key or key_base64, and with take \"value\" one of value and value_base64", errRecords)
	}
	*r = RecordsResolve{Key: string(w.Key64), Take: w.Take, Value: w.Val64}
	if w.Key != nil {
		r.Key = *w.Key
	}
	if w.Value != nil {
		r.Value = []byte(*w.Value)
	}
	return nil
}

// RecordsMergeRequest brings generation From into the head of a collection.
type RecordsMergeRequest struct {
	Version int              `json:"version,omitempty"`
	From    RecordsAt        `json:"from"`
	Expect  uint64           `json:"expect,omitempty"`  // refuse unless the head is this generation
	Base    *RecordsAt       `json:"base,omitempty"`    // none: the newest generation that both include
	Prefer  string           `json:"prefer,omitempty"`  // ours or theirs, for every conflict that Resolve does not name
	Resolve []RecordsResolve `json:"resolve,omitempty"` // each must name a record in conflict
	Plan    bool             `json:"plan,omitempty"`    // say what it would do
	Note    string           `json:"note,omitempty"`
	Limit   int              `json:"limit,omitempty"` // conflicts listed
}

// RecordConflict is a record that both sides changed since the base, and not to the same.
type RecordConflict struct {
	Key                string
	Base, Ours, Theirs *Record // nil: there is none
}

func (c RecordConflict) MarshalJSON() ([]byte, error) {
	v := struct {
		Key    string  `json:"key,omitempty"`
		Key64  []byte  `json:"key_base64,omitempty"`
		Base   *Record `json:"base,omitempty"`
		Ours   *Record `json:"ours,omitempty"`
		Theirs *Record `json:"theirs,omitempty"`
	}{Base: c.Base, Ours: c.Ours, Theirs: c.Theirs}
	if utf8.ValidString(c.Key) {
		v.Key = c.Key
	} else {
		v.Key64 = []byte(c.Key)
	}
	return json.Marshal(v)
}

// RecordsMerged says what a merge did, or would do.
type RecordsMerged struct {
	Status        string           `json:"status"` // unchanged (ours includes it), taken (ours had not changed since the base), merged or conflict
	Root          *RecordsRoot     `json:"root"`   // the head afterwards
	Base          RecordsAt        `json:"base"`
	From          RecordsAt        `json:"from"`
	Taken         int              `json:"taken"`    // records that came from the other side, deletions included
	Own           int              `json:"own"`      // that only this side changed
	Same          int              `json:"same"`     // that both changed to the same
	Resolved      int              `json:"resolved"` // conflicts that the request decided
	ConflictCount int              `json:"conflict_count"`
	Conflicts     []RecordConflict `json:"conflicts"`
	NodesRead     int              `json:"nodes_read"`
}

// ---- the base -------------------------------------------------------------------

// recLine is the newest generation of a collection that a root includes.
type recLine struct {
	gen    uint64
	commit [32]byte
}

// recLineage is what a root includes. line has, by collection, the newest included generation of this store's own line of it; with that
// all older ones of the line are included. points are included generations that this store's line does not show to be its own: another
// copy made them, or they are gone; they say nothing of others. blind: a gap of gone generations that may have taken a state which
// is not shown any more, by the generation after the gap.
type recLineage struct {
	line   map[string]recLine
	points map[[32]byte]RecordsAt
	blind  []RecordsAt
}

func (l *recLineage) includes(x RecordsAt, commit [32]byte) bool {
	if _, ok := l.points[commit]; ok {
		return true
	}
	y, ok := l.line[x.ID]
	return ok && (y.gen > x.Generation || y == recLine{x.Generation, commit})
}

// recOwnLine reports whether a generation is one of this store's line of its collection: it is here, or the one after it names it.
func (s *Store) recOwnLine(id string, x recLine) (bool, error) {
	r, err := s.RecordsRootAt(id, x.gen)
	if err == nil {
		return r.commit == x.commit, nil
	}
	if !errors.Is(err, errNoSuchRecords) {
		return false, err
	}
	if r, err = s.RecordsRootAt(id, x.gen+1); err == nil {
		return r.Parent == x.commit, nil
	}
	if errors.Is(err, errNoSuchRecords) {
		err = nil
	}
	return false, err
}

// recLineageOf follows a root's line and the origins on it.
func (s *Store) recLineageOf(r *RecordsRoot) (*recLineage, error) {
	l := &recLineage{line: map[string]recLine{}, points: map[[32]byte]RecordsAt{}}
	type at struct {
		id string
		x  recLine
	}
	origin := func(r *RecordsRoot) at { return at{r.OriginID, recLine{r.OriginGen, r.Origin}} }
	todo := []at{{r.ID, recLine{r.Gen, r.commit}}}
	for seen := 0; len(todo) > 0; {
		a := todo[0]
		todo = todo[1:]
		own, err := s.recOwnLine(a.id, a.x)
		if err != nil {
			return nil, err
		}
		if !own {
			l.points[a.x.commit] = RecordsAt{ID: a.id, Generation: a.x.gen}
			continue
		}
		have := l.line[a.id]
		if have.gen >= a.x.gen {
			continue
		}
		l.line[a.id] = a.x
		gens, err := s.RecordsGenerations(a.id)
		if err != nil {
			return nil, err
		}
		// Every generation shows the last state taken at or before it, so a gap hides one only if the generation after the gap shows
		// another than the one before the gap.
		var after *RecordsRoot // the generation above the one looked at
		for i := len(gens) - 1; i >= 0 && gens[i] > have.gen; i-- {
			if gens[i] > a.x.gen {
				continue
			}
			if seen++; seen > recMergeLineage {
				return nil, fmt.Errorf("%w: a history of more than %d generations: name the base", errRecordsBase, recMergeLineage)
			}
			g, err := s.RecordsRootAt(a.id, gens[i])
			if err != nil {
				return nil, err
			}
			if after == nil && g.Gen != a.x.gen { // the included generation itself is gone
				l.blind = append(l.blind, RecordsAt{ID: a.id, Generation: a.x.gen})
			}
			if after != nil && after.ParentGen != g.Gen && after.OriginID != "" && origin(after) != origin(g) {
				l.blind = append(l.blind, RecordsAt{ID: a.id, Generation: after.Gen})
			}
			if g.OriginID != "" && (after == nil || origin(after) != origin(g)) {
				todo = append(todo, origin(g))
			}
			after = g
		}
		if after == nil || after.Gen > 1 && after.OriginID != "" && have.gen == 0 {
			l.blind = append(l.blind, RecordsAt{ID: a.id, Generation: a.x.gen})
		}
	}
	return l, nil
}

// recBase opens the newest generation that a and b include, or the one that want names.
func (s *Store) recBase(a, b *RecordsRoot, want *RecordsAt) (*RecordsReader, error) {
	open := func(at RecordsAt) (*RecordsReader, error) {
		rd, err := s.RecordsOpen(at.ID, at.Generation)
		if err != nil {
			return nil, fmt.Errorf("%w: %s, the base, is not in this store: %w", errRecordsBase, at, err)
		}
		if err := composeCommitment(at.Commitment, rd.root.commit); err != nil {
			rd.Close()
			return nil, fmt.Errorf("%w: %s: %v", errRecordsBase, at, err)
		}
		return rd, nil
	}
	if want != nil {
		return open(*want)
	}
	la, err := s.recLineageOf(a)
	if err != nil {
		return nil, err
	}
	lb, err := s.recLineageOf(b)
	if err != nil {
		return nil, err
	}
	// On one line the older of the two newest generations is in both. A point is in both if both have it.
	type shared struct {
		at     RecordsAt
		commit [32]byte
		has    *recLineage // what it includes itself; nil: it is gone
	}
	var both []shared
	add := func(id string, x recLine) error {
		y := shared{at: RecordsAt{id, x.gen, hex.EncodeToString(x.commit[:])}, commit: x.commit}
		if r, err := s.RecordsRootAt(id, x.gen); err == nil && r.commit == x.commit {
			if y.has, err = s.recLineageOf(r); err != nil {
				return err
			}
		}
		both = append(both, y)
		return nil
	}
	for _, id := range slices.Sorted(maps.Keys(la.line)) {
		x, y := la.line[id], lb.line[id]
		if y.gen == 0 {
			continue
		}
		if y.gen < x.gen {
			x = y
		}
		if err := add(id, x); err != nil {
			return nil, err
		}
	}
	for commit, at := range la.points {
		if _, ok := lb.points[commit]; ok {
			if err := add(at.ID, recLine{at.Generation, commit}); err != nil {
				return nil, err
			}
		}
	}
	if len(both) == 0 {
		return nil, fmt.Errorf("%w: nothing here shows that %s and %s went on from one generation; name the base", errRecordsBase, volKey(a.ID, a.Gen), volKey(b.ID, b.Gen))
	}
	var best []shared
	for i, x := range both {
		older := false
		for j, y := range both {
			older = older || i != j && y.has != nil && y.has.includes(x.at, x.commit)
		}
		if !older {
			best = append(best, x)
		}
	}
	if len(best) != 1 {
		names := make([]string, len(best))
		for i := range best {
			names[i] = best[i].at.String()
		}
		return nil, fmt.Errorf("%w: the sides took each other's states, and none of %s includes the others; name the base", errRecordsBase, strings.Join(names, ", "))
	}
	base := best[0]
	if base.has == nil {
		return open(base.at) // says that it is gone
	}
	// What one side includes alone may be in the other as well where that cannot be seen: then the base might be newer.
	for _, p := range [][2]*recLineage{{la, lb}, {lb, la}} {
		unsure := func(x RecordsAt, what string) error {
			return fmt.Errorf("%w is known for sure: %s %s; name the base, as %s", errRecordsBase, x, what, base.at)
		}
		for commit, x := range p[0].points {
			if y, ok := p[1].line[x.ID]; ok && !base.has.includes(x, commit) && !base.has.includes(RecordsAt{ID: x.ID, Generation: y.gen}, y.commit) {
				return nil, unsure(x, "is included, and is gone or was made by another copy of the collection")
			}
		}
		for _, gap := range p[0].blind {
			if base.has.line[gap.ID].gen >= gap.Generation {
				continue
			}
			for id, y := range p[1].line {
				if _, ok := p[0].line[id]; !ok && !base.has.includes(RecordsAt{ID: id, Generation: y.gen}, y.commit) {
					return nil, unsure(gap, fmt.Sprintf("follows generations that are gone, which may have included %s@%d", id, y.gen))
				}
			}
		}
	}
	return open(base.at)
}

// ---- the merge ------------------------------------------------------------------

// recDelta is a record that differs between two generations: its rows as encoded, nil for none.
type recDelta struct {
	key      string
	from, to []byte
}

func (s *Store) recDeltas(a, b volRef, nodes *int) (out []recDelta, err error) {
	var st RecordsDiffResult
	err = s.recDiffTrees(a, b, &st, func(key string, x, y []byte) error {
		if len(out) == recDiffMax {
			return fmt.Errorf("%w: more than %d records changed on one side", errRecords, recDiffMax)
		}
		out = append(out, recDelta{key, x, y})
		return nil
	})
	*nodes += st.NodesRead
	return out, err
}

// recMergePlan is what a merge would publish.
type recMergePlan struct {
	RecordsMerged
	whole bool         // ours has not changed: theirs' map as it is
	rows  []ftRow      // else these, over ours
	value map[int]int  // rows that get the value of a resolution: its place in Resolve
	own   *RecordsRoot // ours
	other *RecordsRoot // theirs
	req   *RecordsMergeRequest
}

func recRow(key string, raw []byte) (*Record, error) {
	if raw == nil {
		return nil, nil
	}
	v, err := recDecode(raw)
	return &Record{Key: key, Size: v.length(), SHA256: v.sum()}, err
}

func (q *RecordsMergeRequest) check() error {
	bad := func(format string, a ...any) error {
		return fmt.Errorf("%w: merge: "+format, append([]any{errRecords}, a...)...)
	}
	if q.Version != 0 && q.Version != recAPIVersion {
		return bad("version %d (this build speaks %d)", q.Version, recAPIVersion)
	}
	if !validSnapshotUUID(q.From.ID) || !rootCommitment(q.From.Commitment) || q.Base != nil && (!validSnapshotUUID(q.Base.ID) || q.Base.Generation == 0 || !rootCommitment(q.Base.Commitment)) {
		return bad("from names a collection, base a generation of one")
	}
	if q.Prefer != "" && q.Prefer != "ours" && q.Prefer != "theirs" {
		return bad("prefer is ours or theirs")
	}
	if len(q.Note) > recMaxNote || q.Limit < 0 || len(q.Resolve) > recBatchOps {
		return bad("a note of more than %d bytes, a negative limit, or more than %d resolutions", recMaxNote, recBatchOps)
	}
	seen := map[string]bool{}
	for i := range q.Resolve {
		r := &q.Resolve[i]
		if err := recKeyOK(r.Key); err != nil {
			return err
		}
		if seen[r.Key] || r.Take != "ours" && r.Take != "theirs" && r.Take != "delete" && r.Take != "value" || (r.Take == "value") != (r.Value != nil) || len(r.Value) > recMaxValue {
			return bad("resolution %d: a key once, and ours, theirs, delete, or value with a value of at most %d bytes", i, recMaxValue)
		}
		seen[r.Key] = true
	}
	return nil
}

// recMergePlan compares theirs and ours with the base.
func (s *Store) recMergePlan(base, ours, theirs *RecordsRoot, q *RecordsMergeRequest) (*recMergePlan, error) {
	name := func(r *RecordsRoot) RecordsAt { return RecordsAt{r.ID, r.Gen, hex.EncodeToString(r.commit[:])} }
	p := &recMergePlan{own: ours, other: theirs, req: q, value: map[int]int{}}
	p.RecordsMerged = RecordsMerged{Status: "unchanged", Root: ours, Base: name(base), From: name(theirs), Conflicts: []RecordConflict{}}
	resolve := map[string]int{}
	for i := range q.Resolve {
		resolve[q.Resolve[i].Key] = i
	}
	unused := func() error {
		for _, k := range slices.Sorted(maps.Keys(resolve)) {
			return fmt.Errorf("%w: merge: a resolution for %q, which is not in conflict", errRecords, k)
		}
		return nil
	}
	if theirs.commit == base.commit {
		return p, unused()
	}
	tb, err := s.recDeltas(base.tree, theirs.tree, &p.NodesRead)
	if err != nil {
		return nil, err
	}
	if ours.tree == base.tree {
		p.Status, p.whole, p.Taken = "taken", true, len(tb)
		return p, unused()
	}
	ob, err := s.recDeltas(base.tree, ours.tree, &p.NodesRead)
	if err != nil {
		return nil, err
	}
	limit := q.Limit
	if limit == 0 {
		limit = recMergeListed
	}
	for len(tb)+len(ob) > 0 {
		if len(tb) == 0 || len(ob) > 0 && ob[0].key < tb[0].key {
			p.Own++
			ob = ob[1:]
			continue
		}
		t := tb[0]
		tb = tb[1:]
		if len(ob) == 0 || t.key < ob[0].key {
			p.Taken++
			p.rows = append(p.rows, ftRow{key: t.key, val: t.to})
			continue
		}
		o := ob[0]
		ob = ob[1:]
		if bytes.Equal(o.to, t.to) { // rows are canonical; both nil: deleted on both sides
			p.Same++
			continue
		}
		take := q.Prefer
		i, named := resolve[t.key]
		if named {
			take = q.Resolve[i].Take
			delete(resolve, t.key)
		}
		switch take {
		case "ours":
		case "theirs":
			p.rows = append(p.rows, ftRow{key: t.key, val: t.to})
		case "delete":
			if o.to != nil {
				p.rows = append(p.rows, ftRow{key: t.key})
			}
		case "value":
			p.value[len(p.rows)] = i
			p.rows = append(p.rows, ftRow{key: t.key})
		default:
			if p.ConflictCount++; len(p.Conflicts) < limit {
				c := RecordConflict{Key: t.key}
				var e1, e2, e3 error
				c.Base, e1 = recRow(t.key, t.from)
				c.Ours, e2 = recRow(t.key, o.to)
				c.Theirs, e3 = recRow(t.key, t.to)
				if err := errors.Join(e1, e2, e3); err != nil {
					return nil, err
				}
				p.Conflicts = append(p.Conflicts, c)
			}
			continue
		}
		p.Resolved++
	}
	if p.Status = "merged"; p.ConflictCount > 0 {
		p.Status = "conflict"
	}
	return p, unused()
}

// store writes the map of the merge and returns its root, which follows ours. Held: the collection's lock, and readers of both sides.
func (p *recMergePlan) store(s *Store, k *volSink) (*RecordsRoot, error) {
	r := &RecordsRoot{ID: p.own.ID, Gen: p.own.Gen + 1, Created: ftNow().UTC(), ParentGen: p.own.Gen, Parent: p.own.commit,
		OriginID: p.other.ID, OriginGen: p.other.Gen, Origin: p.other.commit, Note: p.req.Note}
	if p.whole {
		r.Records, r.KeyBytes, r.ValueBytes, r.tree = p.other.Records, p.other.KeyBytes, p.other.ValueBytes, p.other.tree
		return r, nil
	}
	rows := slices.Clone(p.rows)
	for i, at := range p.value {
		v, err := recCut(k, p.req.Resolve[at].Value)
		if err != nil {
			return nil, err
		}
		rows[i].val = v.encode()
	}
	r.Records, r.KeyBytes, r.ValueBytes = p.own.Records, p.own.KeyBytes, p.own.ValueBytes
	view := ftView{s: s, kind: recMap, tree: p.own.tree}
	var err error
	if r.tree, err = s.recEdit(k, &view, rows, r); err != nil {
		return nil, err
	}
	return r, nil
}

// recEdit puts encoded rows (no value: deleted) over a map and brings the counts of r along. Rows are in key order.
func (s *Store) recEdit(k *volSink, view *ftView, rows []ftRow, r *RecordsRoot) (volRef, error) {
	if len(rows) == 0 {
		return view.tree, nil
	}
	it := view.iter(rows[0].key)
	have := it.next()
	edits := rows[:0:0]
	for _, x := range rows {
		for have && it.key < x.key {
			have = it.next()
		}
		if err := it.err(); err != nil {
			return volRef{}, err
		}
		had := have && it.key == x.key
		if had {
			v, err := recDecode(it.val)
			if err != nil {
				return volRef{}, err
			}
			r.Records--
			r.KeyBytes -= int64(len(x.key))
			r.ValueBytes -= v.length()
		} else if x.val == nil {
			continue
		}
		if x.val != nil {
			v, err := recDecode(x.val)
			if err != nil {
				return volRef{}, err
			}
			r.Records++
			r.KeyBytes += int64(len(x.key))
			r.ValueBytes += v.length()
		}
		edits = append(edits, x)
	}
	return recMap.edit(s, k, view.tree, edits)
}

// RecordsMerge brings generation q.From into the head of collection id (comment of this section). Conflicts are no error: the
// answer lists them, and nothing was changed.
func (s *Store) RecordsMerge(id string, q *RecordsMergeRequest) (*RecordsMerged, error) {
	if err := q.check(); err != nil {
		return nil, err
	}
	if !q.Plan {
		if s.sharedOpen {
			return nil, errors.New("records: the store is open read-only")
		}
		defer s.recLock(id)()
		defer s.beginOp()()
	}
	ours, err := s.RecordsOpen(id, 0)
	if err != nil {
		return nil, err
	}
	defer ours.Close()
	if q.Expect != 0 && q.Expect != ours.root.Gen {
		return nil, fmt.Errorf("%w: the head is %d, the merge is for %d", errRecordsConflict, ours.root.Gen, q.Expect)
	}
	theirs, err := s.RecordsOpen(q.From.ID, q.From.Generation)
	if err != nil {
		return nil, fmt.Errorf("from %s: %w", q.From, err)
	}
	defer theirs.Close()
	if err := composeCommitment(q.From.Commitment, theirs.root.commit); err != nil {
		return nil, fmt.Errorf("%w: from %s: %v", errRecordsConflict, q.From, err)
	}
	base, err := s.recBase(ours.root, theirs.root, q.Base)
	if err != nil {
		return nil, err
	}
	defer base.Close()
	p, err := s.recMergePlan(base.root, ours.root, theirs.root, q)
	if err != nil {
		return nil, err
	}
	if q.Plan || p.Status == "conflict" || p.Status == "unchanged" {
		return &p.RecordsMerged, nil
	}
	fireTestHook(hookRecordsMerging)
	st := VolumeCommitStats{}
	var expect int64
	for _, i := range p.value {
		expect += int64(len(q.Resolve[i].Value))
	}
	k := s.newVolSink(expect, &st)
	defer k.abort()
	r, err := p.store(s, k)
	if err != nil {
		return nil, err
	}
	if err := k.flush(); err != nil {
		return nil, err
	}
	if err := s.recPublish(r); err != nil {
		return nil, err
	}
	p.Root = r
	return &p.RecordsMerged, nil
}

// ---- members of captures ----------------------------------------------------------

// records is the root of a member that is a record collection.
func (x *captureSide) records(i int) *RecordsRoot {
	m := &x.members[i]
	return x.hold.recs[volKey(m.ID, m.Generation)].root
}

// recCompare is captureCompare of a record collection: old is nil for a new member. needs gets the nodes and chunks that only now has.
func (s *Store) recCompare(old, now *RecordsRoot, x *CaptureMemberDiff, limit int, needs map[[32]byte]uint32) error {
	var was volRef
	if old != nil {
		if was = old.tree; was == now.tree {
			x.Status = "equal"
			return nil
		}
	}
	st := RecordsDiffResult{second: func(ref volRef) { needs[ref.sum] = ref.n }}
	have := map[[32]byte]bool{} // chunks of the old values of changed records
	type chunk struct {
		sum [32]byte
		n   int64
	}
	var want []chunk
	err := s.recDiffTrees(was, now.tree, &st, func(key string, a, b []byte) error {
		c := CaptureChange{Path: key, Change: "content"}
		if !utf8.ValidString(key) {
			c.Path, c.Key64 = "", base64.StdEncoding.EncodeToString([]byte(key))
		}
		if a != nil {
			v, err := recDecode(a)
			if err != nil {
				return err
			}
			c.OldSize = v.length()
			for _, k := range v.chunks {
				have[k.sum] = true
			}
		}
		if b != nil {
			v, err := recDecode(b)
			if err != nil {
				return err
			}
			c.Size = v.length()
			for _, k := range v.chunks {
				want = append(want, chunk{k.sum, k.n})
			}
		}
		if old == nil {
			return nil
		}
		switch {
		case a == nil:
			c.Change, x.Added, x.Differ = "added", x.Added+1, x.Differ+c.Size
		case b == nil:
			c.Change, c.Size, c.OldSize = "removed", c.OldSize, 0
			x.Removed++
		default:
			x.Changed, x.Differ = x.Changed+1, x.Differ+c.Size
		}
		if len(x.Changes) < limit {
			x.Changes = append(x.Changes, c)
		} else {
			x.More = true
		}
		return nil
	})
	for _, k := range want {
		if !have[k.sum] {
			needs[k.sum] = uint32(k.n)
		}
	}
	return err
}

// ---- increments below an owner's prefix ----------------------------------------------

// recOwned answers what the generations that an owner has hold, for an import that goes on from them (DF239 took whole files only). Equal
// maps have equal nodes at equal keys, so a node is looked for where its first key is; a chunk in the value of the same key. Only what
// is not there is looked for everywhere, once.
type recOwned struct {
	s     *Store
	trees []volRef
	all   map[[32]byte]int64 // every node and chunk, with its length
}

func (o *recOwned) node(ref volRef, first string) (bool, error) {
	if o == nil {
		return false, nil
	}
	for _, at := range o.trees {
		for at.n > 0 && at != ref && at.level > ref.level {
			n, err := o.s.mapNode(recMap, at)
			if err != nil {
				return false, err
			}
			i, found := slices.BinarySearch(n.keys, first)
			if !found {
				i = max(i-1, 0)
			}
			at = n.kids[i]
		}
		if at == ref {
			return true, nil
		}
	}
	n, ok, err := o.any(ref.sum)
	return ok && n == int64(ref.n), err
}

func (o *recOwned) chunk(c chunkSum, key string) (bool, error) {
	if o == nil {
		return false, nil
	}
	for _, t := range o.trees {
		view := ftView{s: o.s, kind: recMap, tree: t}
		raw, ok, err := view.get(key)
		if err != nil {
			return false, err
		}
		if !ok {
			continue
		}
		v, err := recDecode(raw)
		if err != nil {
			return false, err
		}
		if slices.Contains(v.chunks, c) {
			return true, nil
		}
	}
	n, ok, err := o.any(c.sum)
	return ok && n == c.n, err
}

func (o *recOwned) any(sum [32]byte) (int64, bool, error) {
	if o.all == nil {
		all := map[[32]byte]int64{}
		var walk func(ref volRef) error
		walk = func(ref volRef) error {
			if _, ok := all[ref.sum]; ok || ref.n == 0 {
				return nil
			}
			all[ref.sum] = int64(ref.n)
			n, err := o.s.mapNode(recMap, ref)
			if err != nil {
				return err
			}
			for _, k := range n.kids {
				if err := walk(k); err != nil {
					return err
				}
			}
			for _, raw := range n.vals {
				if len(raw) > 0 && raw[0] == recFormChunked {
					v, err := recDecode(raw)
					if err != nil {
						return err
					}
					for _, c := range v.chunks {
						all[c.sum] = c.n
					}
				}
			}
			return nil
		}
		for _, t := range o.trees {
			if err := walk(t); err != nil {
				return 0, false, err
			}
		}
		o.all = all
	}
	n, ok := o.all[sum]
	return n, ok, nil
}
