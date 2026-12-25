import sys
p=sys.argv[1]; t=open(p).read()
def sub(a,b,n=1):
    global t
    assert t.count(a)==n,(t.count(a),a[:100]); t=t.replace(a,b)
# --- histories as of a snapshot
sub("""	LeftOut  *archiveLeftOut `json:"left_out,omitempty"`

	scope *scopeState""","""	LeftOut  *archiveLeftOut `json:"left_out,omitempty"`
	Kept     bool            `json:"of_snapshot,omitempty"` // the snapshot is a root of its own, not only this history's

	scope *scopeState""")
sub("""	state          string
	leftOut        *archiveLeftOut
}""","""	state          string
	leftOut        *archiveLeftOut
	kept           bool // d is a snapshot of the store
}""")
sub("""r.Snapshot, r.State, r.LeftOut, r.Bytes = x.bucket, x.prefix, len(x.rows), x.d.SnapshotID, x.state, x.leftOut, 0""",
    """r.Snapshot, r.State, r.LeftOut, r.Kept, r.Bytes = x.bucket, x.prefix, len(x.rows), x.d.SnapshotID, x.state, x.leftOut, x.kept, 0""")
sub("""frame: sn.frame, leftOut: r.LeftOut, rows""","""frame: sn.frame, leftOut: r.LeftOut, kept: r.Kept, rows""")
sub("""		if b := v.scopes[r.ID]; r.Kind == "history" && b != nil {
			with[b.root.Snapshot] = true
""","""		if b := v.scopes[r.ID]; r.Kind == "history" && b != nil {
			with[b.root.Snapshot] = !b.root.Kept
""")
sub("""		for _, b := range v.scopes { // the states of others are not snapshots anyone took
			have =""","""		for _, b := range v.scopes { // the states of others are not snapshots anyone took
			if b.root.Kept && b != last {
				continue
			}
			have =""")
sub("""// snapshot reads the descriptor of a root that is a snapshot.
""","""// historyAt is the history of a stored snapshot's scope as it was when the snapshot was taken: what was archived later is
// taken back. A commit gets the time of its version before it is visible, so the times only say where to look; what
// was current then says where the key stood.
func (s *Store) historyAt(id string) (*scopeState, error) {
	d, frame, err := s.readSnapshotFrame(id)
	if err != nil {
		return nil, err
	}
	now, err := s.scopeNow(d.SourceBucket, d.SourcePrefix)
	if err != nil {
		return nil, err
	}
	then := &scopeState{d: d, bucket: now.bucket, prefix: now.prefix}
	x := &scopeState{id: newUUIDv7(), bucket: now.bucket, prefix: now.prefix, bucketCreated: now.bucketCreated, d: d, frame: frame, kept: true, leftOut: now.leftOut}
	have, was := now.keys(), then.keys()
	w, more := was()
	for k, ok := have(); ok; k, ok = have() {
		for ; more && w.key < k.key; w, more = was() {
			return nil, archErr("%q of snapshot %s has neither an object nor a version any more: take a new one", w.key, id)
		}
		var cur *snapshotEntryV1
		if more && w.key == k.key {
			cur = w.cur
			w, more = was()
		}
		n := 0
		for n < len(k.rows) && !k.rows[n].ArchivedAt.After(d.CreatedAt) {
			n++
		}
		stands := func(n int) bool { // whether cur was current once n versions had been archived
			switch {
			case cur == nil:
				return n == 0 || k.rows[n-1].Reason == historyReasonDeleted
			case n < len(k.rows):
				return k.rows[n].snapshotEntryV1 == *cur
			}
			return k.cur != nil && *k.cur == *cur
		}
		for !stands(n) {
			if n--; n < 0 {
				return nil, archErr("versions of %q were pruned after snapshot %s: take a new one", k.key, id)
			}
		}
		x.rows = append(x.rows, k.rows[:n]...)
	}
	if more {
		return nil, archErr("%q of snapshot %s has neither an object nor a version any more: take a new one", w.key, id)
	}
	x.state = x.digest()
	return x, nil
}

// snapshot reads the descriptor of a root that is a snapshot.
""")
sub("""func (s *Store) archiveSelect(all bool, roots []archiveRoot, whole []string) ([]archiveRoot, error) {
""","""func (s *Store) archiveSelect(all bool, roots []archiveRoot, whole []string) ([]archiveRoot, error) {
	roots = slices.Clone(roots)
	for i := range roots { // a history is asked for by its snapshot
		r := &roots[i]
		if r.Kind != "history" || r.scope != nil {
			continue
		}
		if v := s.bundles; v != nil {
			for id, b := range v.scopes {
				if b.root.Snapshot == r.ID {
					r.ID = id
				}
			}
			continue
		}
		x, err := s.historyAt(r.ID)
		if err != nil {
			return nil, err
		}
		r.ID, r.scope = x.id, x
	}
""")
sub("""		for _, k := range []string{"snapshot", "volume", "tree"} {
			f.Var(archiveRootFlag{k, &roots, &whole}, k, "")""","""		for _, k := range []string{"snapshot", "history", "volume", "tree"} {
			f.Var(archiveRootFlag{k, &roots, &whole}, k, "")""")
sub("""	for _, k := range []string{"snapshot", "volume", "tree"} {
		for _, x := range q[k] {""","""	for _, k := range []string{"snapshot", "history", "volume", "tree"} {
		for _, x := range q[k] {""")
sub("""	if !validSnapshotID(id) || ok && f.kind == "snapshot" {""","""	if !validSnapshotID(id) || ok && (f.kind == "snapshot" || f.kind == "history") {""")
sub("""	if len(whole) > 0 {
		s.scopeHolds.Add(1)""","""	if len(q["scope"])+len(q["history"]) > 0 {
		s.scopeHolds.Add(1)""")
sub("""         -all            every snapshot and generation;""","""         -history ID     what -scope takes, as it was when the snapshot ID was taken; name the snapshot too to keep it as one
         -all            every snapshot and generation;""")
# import of a history under another name
sub("""		x, err := v.scope(r.ID)
		if err != nil {
			return false, err
		}
		p, err := s.planScopeImport(x)""","""		x, err := v.scopeOf(&r)
		if err != nil {
			return false, err
		}
		p, err := s.planScopeImport(x)""")
sub("""		b := v.scopes[r.ID].root
		o := ScopeImport{Scope: scopeName(b.Bucket, b.Prefix)}
""","""		b, err := v.scopeOf(&r)
		if err != nil {
			return nil, err
		}
		o := ScopeImport{Scope: scopeName(b.bucket, b.prefix)}
""")
sub("""		x, err := s.scopeNow(b.Bucket, b.Prefix)
		if err != nil {
			return nil, err
		}
		o.State, o.Exact = x.state, x.state == b.State""","""		x, err := s.scopeNow(b.bucket, b.prefix)
		if err != nil {
			return nil, err
		}
		o.State, o.Exact = x.state, x.state == b.state""")
sub("""// loadScope reads a history from its catalog lines""","""// scopeOf is the state of a history among the roots of an import: as the archive has it, or as the caller changed it.
func (v *bundleView) scopeOf(r *archiveRoot) (*scopeState, error) {
	if r.scope != nil {
		return r.scope, nil
	}
	return v.scope(r.ID)
}

// in is the state of a whole bucket under another name.
func (x *scopeState) in(bucket string) *scopeState {
	y := *x
	y.bucket = bucket
	y.state = y.digest()
	return &y
}

// loadScope reads a history from its catalog lines""")
# --- owners
sub("""		return append(out, fmt.Sprintf("tree:%s@%d", o.rec.ID, o.gen)), nil""","""		return append(out, fmt.Sprintf("tree:%s@%d", o.rec.ID, o.gen)), nil""",0)
sub("""		switch {
		case k.kind == "bucket" || !s.ownLive(k, rows[k]):
		case k.kind == "snapshot":""","""		switch {
		case !s.ownLive(k, rows[k]):
		case k.kind == "bucket": // older versions, as they were at the checkpoint
			if some, err := s.hasHistory(k.id); err != nil {
				return nil, err
			} else if some && rows[k].Snapshot != "" {
				out = append(out, "history:"+rows[k].Snapshot)
			}
		case k.kind == "snapshot":""")
sub("""// ownFence refuses writes to the owner's buckets, or lets them in again.""","""func (s *Store) hasHistory(bucket string) (bool, error) {
	lo := nsKey(bucket, "")
	s.mu.Lock()
	v, release, err := s.nsHistoryView(lo)
	s.mu.Unlock()
	if err != nil {
		return false, err
	}
	defer release()
	return v.next() && bytes.HasPrefix(v.key, []byte(lo)), s.nsFailed(v.err)
}

// ownFence refuses writes to the owner's buckets, or lets them in again.""")
sub("""		for kind, none := range map[string]error{"snapshot": errNoSuchSnapshot, "volume": errNoSuchVolume, "tree": errNoSuchFileTree} {
			for _, x := range q[kind] {
				id, _, _ := strings.Cut(x, "@")
				need(kind, id, none)
			}
		}
""","""		for kind, none := range map[string]error{"snapshot": errNoSuchSnapshot, "volume": errNoSuchVolume, "tree": errNoSuchFileTree} {
			for _, x := range q[kind] {
				id, _, _ := strings.Cut(x, "@")
				need(kind, id, none)
			}
		}
		for _, x := range q["history"] {
			need("snapshot", x, errNoSuchSnapshot)
		}
		for _, x := range q["scope"] {
			if b, _, perr := parseS3DirURI(x); perr == nil { // or the export refuses it
				need("bucket", b, errNoSuchBucket)
			}
		}
""")
sub("func (s *Store) ownRestore(from *Store, x string, rename map[string]string, detached bool) (*OwnerReport, error) {",
    "func (s *Store) ownRestore(from *Store, x string, rename map[string]string, detached, dropHistory bool) (*OwnerReport, error) {")
sub("r, err = s.ownRestore(from, *pick, q.Rename, *detached)","r, err = s.ownRestore(from, *pick, q.Rename, *detached, q.DropHistory)")
sub("""				if n := cmp.Or(rename[k.id], k.id); !detached && s.HeadBucket(n) == nil {
					return nil, ownErr("the store has a bucket %s: give this one another name", n)
				}
""","""				n := cmp.Or(rename[k.id], k.id)
				if h := from.ownHistory(rows[k].Snapshot); h != nil && !dropHistory {
					if detached {
						return nil, ownErr("%s has older versions, which only an attached owner has room for: restore it attached, or -drop-history", k)
					}
					x, err := from.bundles.scope(h.ID)
					if err != nil {
						return nil, err
					}
					h.scope = x.in(n)
					histories = append(histories, *h)
				}
				// One of this creation is what an earlier try brought, versions included.
				if is, ok := s.ownBucket(n); !detached && ok && (is != ownKey{"bucket", n}.index(rows[k]) || s.owners.by[is] != nil && s.owners.by[is] != have) {
					return nil, ownErr("the store has a bucket %s: give this one another name", n)
				}
""")
sub("""	if have == nil || have.commit == src.commit {
		need := map[ownKey]bool{{"tree", src.rec.ID}: true}""","""	if have == nil || have.commit == src.commit {
		var histories []archiveRoot
		need := map[ownKey]bool{{"tree", src.rec.ID}: true}""")
sub("""		for _, part := range [][]archiveRoot{all, record} {
			if len(part) == 0 {""","""		// Then the buckets with their versions: what attach publishes is there already.
		for _, part := range [][]archiveRoot{all, record, histories} {
			if len(part) == 0 {""")
sub("""// ownIn proves that open archives hold a detached owner as it is in the store: the record and every root, by commitment.
""","""// ownHistory finds the history as of a snapshot in open archives.
func (s *Store) ownHistory(snapshot string) *archiveRoot {
	for id, b := range s.bundles.scopes {
		if b.root.Snapshot == snapshot {
			return &archiveRoot{Kind: "history", ID: id}
		}
	}
	return nil
}

// ownBucketIn proves that open archives hold a bucket as it is now, with every version, by the checkpoint in row.
func (s *Store) ownBucketIn(from *Store, k ownKey, row *ownRow) error {
	now, err := s.scopeNow(k.id, "")
	if err != nil {
		return err
	}
	if now.leftOut != nil {
		return ownErr("%s has open uploads, which no archive holds", k)
	}
	want := &scopeState{bucket: k.id}
	if h := from.ownHistory(row.Snapshot); h != nil {
		if want, err = from.bundles.scope(h.ID); err != nil {
			return err
		}
	} else if sn, err := from.bundles.snap(row.Snapshot); err != nil {
		return err
	} else if sn == nil {
		return ownErr("the archive does not hold %s", k)
	} else {
		want.d, want.bucket = sn.d, sn.d.SourceBucket
	}
	if want.digest() != now.digest() {
		return ownErr("the archive does not hold %s as it is now", k)
	}
	return nil
}

// ownIn proves that open archives hold an owner as it is in the store: the record and every root by commitment, and
// of an attached one every bucket with its versions. The store must have no other writer.
""")
sub("""	if st := s.ownState(o); st != ownerDetached {
		return ownErr("%s is %s: only a detached owner can be compared with an archive", o.rec.Name, st)
	}
	l, err := s.ownArchive(o)
	if err != nil {
		return err
	}
""","""	switch st := s.ownState(o); st {
	case ownerDetached:
	case ownerAttached:
		keys, rows := s.ownRows(o, "bucket")
		for _, k := range keys {
			if s.ownLive(k, rows[k]) {
				if err := s.ownBucketIn(from, k, rows[k]); err != nil {
					return err
				}
			}
		}
	default:
		return ownErr("%s is %s: finish that first", o.rec.Name, st)
	}
	l, err := s.ownArchive(o)
	if err != nil {
		return err
	}
""")
sub("""		kind, rest, _ := strings.Cut(x, ":")
		id, g, _ := strings.Cut(rest, "@")
		gen, _ := strconv.ParseUint(g, 10, 64)
		same := false
""","""		kind, rest, _ := strings.Cut(x, ":")
		if kind == "history" {
			continue // compared above
		}
		id, g, _ := strings.Cut(rest, "@")
		gen, _ := strconv.ParseUint(g, 10, 64)
		same := false
""")
sub("""  restore -store DIR [-owner OWNER] [-rename OLD=NEW]... [-detached] FILE...   from archives""","""  restore -store DIR [-owner OWNER] [-rename OLD=NEW]... [-detached] [-drop-history] FILE...   from archives""")
sub("""                                  -archived: refuse unless these archives hold a detached owner whole (with -store)""",
"""                                  -archived: refuse unless these archives hold the owner whole, as it is now (with -store)""")
sub("""which a checkpoint does not hold: prune them, or -drop-history", k, len(h))""","""which a checkpoint does not hold: archive the owner as it is, which takes them along, prune them, or -drop-history", k, len(h))""")
# --- budgets of owners
sub("""	Members          []string    `json:"members"` // "bucket", "bucket/prefix", or "*" for what no other scope names""",
"""	Members          []string    `json:"members"` // "bucket", "bucket/prefix", "owner:NAME" for an owner's buckets (section 16zn), or "*" for what no other scope names""")
sub("""type budgetScopeUse struct {
	BudgetScope
""","""type budgetScopeUse struct {
	BudgetScope
	buckets []string // of the owners among the members
""")
sub("func newBudgetTable(p BudgetPolicy) *budgetTable {","// newBudgetTable divides the namespace. An owner's buckets are those of its record now; one that a scope names itself is that scope's.\nfunc newBudgetTable(p BudgetPolicy, owned func(owner string) []string) *budgetTable {")
sub("""			bucket, prefix, _ := strings.Cut(m, "/")
			t.rules[bucket] = append(t.rules[bucket], budgetRule{prefix, sc})
		}
	}
""","""			if name, ok := strings.CutPrefix(m, budgetOwner); ok {
				sc.buckets = append(sc.buckets, owned(name)...)
				continue
			}
			bucket, prefix, _ := strings.Cut(m, "/")
			t.rules[bucket] = append(t.rules[bucket], budgetRule{prefix, sc})
		}
	}
	for _, sc := range t.scopes {
		for _, bucket := range sc.buckets {
			if !slices.ContainsFunc(t.rules[bucket], func(r budgetRule) bool { return r.prefix == "" }) {
				t.rules[bucket] = append(t.rules[bucket], budgetRule{"", sc})
			}
		}
	}
""")
sub("		return a.Name == b.Name && slices.Equal(a.Members, b.Members)\n","		return a.Name == b.Name && slices.Equal(a.Members, b.Members) && slices.Equal(a.buckets, b.buckets)\n")
sub("	t := newBudgetTable(p)\n	if err := s.ingestSlots.setPolicy(t); err != nil {","	t := newBudgetTable(p, s.ownedBuckets)\n	if err := s.ingestSlots.setPolicy(t); err != nil {")
sub("""		b.cur.unique = t.unique
		b.mu.Unlock()
		b.measureSoon()
		return nil
	}""","""		b.cur.unique, b.policy = t.unique, p
		b.mu.Unlock()
		b.measureSoon()
		return nil
	}""")
sub("""		s.ingestSlots.setPolicy(old)
		return err
	}
	b.measureSoon()
	return nil
}
""","""		s.ingestSlots.setPolicy(old)
		return err
	}
	b.mu.Lock()
	b.policy = p
	b.mu.Unlock()
	b.measureSoon()
	return nil
}

const budgetOwner = "owner:"

// budgetsFollowOwners gives scopes that name owners the buckets that the owners have now. It returns when they count, and so
// before a bucket that an owner is about to make exists. The caller holds none of the store's locks.
func (s *Store) budgetsFollowOwners() {
	b := s.budgets.Load()
	if b == nil {
		return
	}
	b.mu.Lock()
	p := b.policy
	b.mu.Unlock()
	if !slices.ContainsFunc(p.Scopes, func(c BudgetScope) bool {
		return slices.ContainsFunc(c.Members, func(m string) bool { return strings.HasPrefix(m, budgetOwner) })
	}) {
		return
	}
	if err := s.attachBudgets(p); err != nil {
		log.Printf("zeros3: budgets: an owner's buckets changed, and the scopes stay as they were: %v", err)
	}
}
""")
sub("""	mu       sync.Mutex
	cur      *budgetTable // decides""","""	mu       sync.Mutex
	policy   BudgetPolicy // of cur, as it was read
	cur      *budgetTable // decides""")
sub("""	id, p, err := readBudgetFile(path)
	if err == nil {
		err = s.attachBudgets(p)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)""","""	id, p, err := readBudgetFile(path)
	if err == nil {
		err = s.ownReady()
	}
	if err == nil {
		err = s.attachBudgets(p)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)""")
sub("""	BudgetScope
	Used     BudgetAmounts    `json:"used"` ""","""	BudgetScope
	Buckets  []string         `json:"owner_buckets,omitempty"` // of the owners among the members
	Used     BudgetAmounts    `json:"used"` """)
sub("st := BudgetScopeStatus{BudgetScope: sc.BudgetScope, Used:","st := BudgetScopeStatus{BudgetScope: sc.BudgetScope, Buckets: sc.buckets, Used:")
sub("""// ownReady""","""// ownReady""",0)
sub("""func (s *Store) ownReady() error {""","""// ownedBuckets names the buckets in the record of the owner called name, as the index has it.
func (s *Store) ownedBuckets(name string) (out []string) {
	w := &s.owners
	w.idx.RLock()
	defer w.idx.RUnlock()
	for _, o := range w.byID {
		if o.rec.Name != name || !s.ownHere(o) {
			continue
		}
		for k, r := range o.rows {
			if k.kind == "bucket" && w.by[k.index(r)] == o {
				out = append(out, k.id)
			}
		}
	}
	slices.Sort(out)
	return out
}

func (s *Store) ownReady() error {""")
open(p,'w').write(t)
t=open(p).read()
sub("func newBudgetTable(p BudgetPolicy, owned func(owner string) []string) *budgetTable {","func newBudgetTable(p BudgetPolicy) *budgetTable { return newOwnedBudgetTable(p, func(string) []string { return nil }) }\n\nfunc newOwnedBudgetTable(p BudgetPolicy, owned func(owner string) []string) *budgetTable {")
sub("	t := newBudgetTable(p, s.ownedBuckets)","	t := newOwnedBudgetTable(p, s.ownedBuckets)")
sub("""	w := &s.owners
	w.idx.RLock()
	defer w.idx.RUnlock()
	for _, o := range w.byID {
		if o.rec.Name != name || !s.ownHere(o) {
			continue
		}
		for k, r := range o.rows {
			if k.kind == "bucket" && w.by[k.index(r)] == o {
				out = append(out, k.id)
			}
		}
	}
	slices.Sort(out)
	return out
}""","""	w := &s.owners
	mine := map[string]ownKey{}
	w.idx.RLock()
	for _, o := range w.byID {
		if o.rec.Name != name || s.ownState(o) == ownerDetached {
			continue
		}
		for k, r := range o.rows {
			if x := k.index(r); k.kind == "bucket" && w.by[x] == o {
				mine[k.id] = x
			}
		}
	}
	w.idx.RUnlock()
	for _, bucket := range slices.Sorted(maps.Keys(mine)) {
		if x, ok := s.ownBucket(bucket); !ok || x == mine[bucket] { // its own, or about to be made
			out = append(out, bucket)
		}
	}
	return out
}

// recordedOwner names the owner of a root for a usage report as the store's records have it: owner:NAME, or "" for a root
// without an owner. An owner's record is its own. It is nil in a store without owners.
func (s *Store) recordedOwner() (func(UsageRoot) string, error) {
	if err := s.ownReady(); err != nil {
		return nil, err
	}
	w := &s.owners
	w.idx.RLock()
	defer w.idx.RUnlock()
	if len(w.bad) > 0 {
		return nil, ownErr("the records of %d owners cannot be read, so their roots would be reported as nobody's (see owner list; -owners FILE does without records)", len(w.bad))
	}
	if len(w.byID) == 0 {
		return nil, nil
	}
	of := map[ownKey]string{}
	for id, o := range w.byID {
		of[ownKey{"tree", id}] = budgetOwner + o.rec.Name
		for k, r := range o.rows {
			if w.by[k.index(r)] == o {
				of[k.index(r)] = budgetOwner + o.rec.Name
			}
		}
	}
	bucket := map[string]string{}
	for _, b := range s.ListBuckets() {
		at := b.createdAt
		bucket[b.name] = of[ownKey{"bucket", b.name}.index(&ownRow{Created: &at})]
	}
	return func(r UsageRoot) string {
		if r.Kind == "bucket" {
			return bucket[r.ID]
		}
		return of[ownKey{r.Kind, r.ID}]
	}, nil
}""")
sub("""	w.idx.Unlock()
	if root.Gen%ownerKeep == 0 {""","""	w.idx.Unlock()
	s.budgetsFollowOwners()
	if root.Gen%ownerKeep == 0 {""")
sub("""	w.mine.Store(seen)
	w.idx.Unlock()
	for _, o := range byID {""","""	w.mine.Store(seen)
	w.idx.Unlock()
	s.budgetsFollowOwners()
	for _, o := range byID {""")
sub("""		warnDegraded("usage", store)
		r, err = store.Usage(opt)""","""		warnDegraded("usage", store)
		if *owners == "" {
			opt.Owner, err = store.recordedOwner()
			fail(err)
		}
		r, err = store.Usage(opt)""")
sub("""\\"*\\"]}} (default: every bucket, volume and tree)")""","""\\"*\\"]}} (default: the owners recorded in the store, as owner:NAME, and every other bucket, volume and tree by itself)")""")
open(p,'w').write(t)
t=open(p).read()
sub("""		b.scan = nil
		close(done)
	})
	return done
}""","""		b.scan = nil
		close(done)
		if b.cur != t && !stopped && b.unmeasured() { // the scopes were divided anew meanwhile: that was for nobody
			b.measureLocked()
		}
	})
	return done
}

// unmeasured reports whether a scope with a limit on unique bytes has no measurement. Held: mu.
func (b *budgets) unmeasured() bool {
	return b.cur.unique && slices.ContainsFunc(b.cur.scopes, func(sc *budgetScopeUse) bool { return sc.max[budUnique] >= 0 && !sc.valid })
}""")
sub("""	if b.cur.unique && slices.ContainsFunc(b.cur.scopes, func(sc *budgetScopeUse) bool { return sc.max[budUnique] >= 0 && !sc.valid }) {
		b.measureLocked()""","""	if b.unmeasured() {
		b.measureLocked()""")
sub("""// was current then says where the key stood.
func (s *Store) historyAt""","""// was current then says where the key stood. (A key made and deleted within one group of commits as the snapshot was taken may
// give its version too.)
func (s *Store) historyAt""")
open(p,'w').write(t)
