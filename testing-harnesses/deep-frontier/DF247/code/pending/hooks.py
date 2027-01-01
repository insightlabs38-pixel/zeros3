# hooks.py FILE : the places of the combined zeros3.go where the compositions of DF247 attach
import sys
p=sys.argv[1]; cur=open(p).read()
def sub(a,b,n=1):
    global cur
    if cur.count(a)!=n: raise SystemExit('PATTERN %d: %s'%(cur.count(a),a))
    cur=cur.replace(a,b)
# an index of a typed collection
sub('''	p, err := def.plan()
	if err != nil {
		return nil, err
	}
	src, err := s.RecordsOpen(def.Source, o.Gen) // and it stays''','''	if err := s.idxTypedDef(&def, o.Gen); err != nil { // of a typed collection: fields by name (section 16zz9)
		return nil, err
	}
	p, err := def.plan()
	if err != nil {
		return nil, err
	}
	src, err := s.RecordsOpen(def.Source, o.Gen) // and it stays''')
open(p,'w').write(cur)
cur=open(p).read()
# ---- transactions
sub('''	// next gives a collection's next generation instead''','''	// Of a record collection, instead of from and batch: typed rows, or a merge; and its indexes that go on with it (section 16zz9).
	Typed   *TypedBatch          `json:"typed,omitempty"`
	Bring   *RecordsMergeRequest `json:"bring,omitempty"`
	Indexes []string             `json:"indexes,omitempty"`
	did     *recDid

	// next gives a collection's next generation instead''')
sub('''	Batch *RecordsChanged `json:"batch,omitempty"`

	root *bundleRoot
}''','''	Batch *RecordsChanged `json:"batch,omitempty"`
	// Typed and Merged say what typed and bring did.
	Typed  *TypedBatchResult `json:"typed,omitempty"`
	Merged *RecordsMerged    `json:"merged,omitempty"`

	root *bundleRoot
}''')
sub('''			r.Tree, r.Records, r.Batch = "", p.id, p.changed
''','''			r.Tree, r.Records, r.Batch = "", p.id, p.changed
			if did := p.q.did; did != nil {
				if r.Typed = did.typed; r.Typed != nil {
					r.Typed.Root = p.next.rec
				}
				if r.Merged = did.merged; r.Merged != nil {
					r.Merged.Root = p.next.rec
				}
			}
''')
sub('''		return slices.ContainsFunc(q.Roots, func(r TransactionRoot) bool { return r.Records''','') if 0 else None
sub('''k != recordKind && (r.Batch != nil || r.next != nil || r.lastBatch != nil):''','''k != recordKind && (r.Batch != nil || r.next != nil || r.lastBatch != nil || r.Typed != nil || r.Bring != nil || r.Indexes != nil):''')
sub('''		if r.Merge != nil && r.Merge.Base != nil {
			if err := has(k, r.Merge.Base.ID); err != nil {
				return fmt.Errorf("root %d: %w", i, err)
			}
		}
''','''		if r.Merge != nil && r.Merge.Base != nil {
			if err := has(k, r.Merge.Base.ID); err != nil {
				return fmt.Errorf("root %d: %w", i, err)
			}
		}
		if err := r.ownCompose(has); err != nil {
			return fmt.Errorf("root %d: %w", i, err)
		}
''')
i=cur.index('func (s *Store) Transact(ctx'); j=cur.index('	if err := req.check(); err != nil {',i)
cur=cur[:j]+'''	if err := req.compose(s); err != nil {
		return res, err
	}
'''+cur[j:]
sub('errRecordsNode, errRecordsConflict, errRecordsCheck}, func(e error) bool { return errors.Is(err, e) }):\n		writeRecordsError','errRecordsNode, errRecordsConflict, errRecordsCheck,\n		errRecordsMerge, errRecordsTyped, errIndex, errIndexStale, errIndexUnique, errIndexValue, errNoIndex, errIndexCorrupt, errIndexRecords}, func(e error) bool { return errors.Is(err, e) }):\n		writeRecordsError')
sub('''		{errRecordsBase, http.StatusConflict, "NoMergeBase"},
''','''		{errRecordsBase, http.StatusConflict, "NoMergeBase"},
		{errRecordsMerge, http.StatusConflict, "RecordsMergeConflict"},
''')
# a typed batch checks its form in one place
sub('''	if n := len(b.Ops) + len(b.Raw); n > typedBatchOps || n == 0 && len(b.Evolve) == 0 || len(b.Ops) > 0 && len(b.Raw) > 0 || len(b.Note) > recMaxNote {
		return nil, fmt.Errorf("%w: a batch has 1 to %d operations, or schema changes, and a note of at most %d bytes", errRecords, typedBatchOps, recMaxNote)
	}
	defer''','''	if err := b.check(); err != nil {
		return nil, err
	}
	defer''')
sub('''// stage turns a batch for the reader's generation''','''func (b *TypedBatch) check() error {
	if n := len(b.Ops) + len(b.Raw); n > typedBatchOps || n == 0 && len(b.Evolve) == 0 || len(b.Ops) > 0 && len(b.Raw) > 0 || len(b.Note) > recMaxNote {
		return fmt.Errorf("%w: a batch has 1 to %d operations, or schema changes, and a note of at most %d bytes", errRecords, typedBatchOps, recMaxNote)
	}
	return nil
}

// stage turns a batch for the reader's generation''')
# ---- captures and workspaces
for a in ('''	if err := captureRecordsMember(to.members); err != nil {
		return nil, err
	}
''','''	if err := captureRecordsMember(from.members); err != nil {
		return nil, err
	}
''','''	if err := captureRecordsMember(head.Members); err != nil {
		return nil, err
	}
'''): sub(a,'')
sub('''	captureAPI     = 5 // 1''','''	captureAPI     = 6 // 1''')
sub('''4: no beside (DF239)
''','''4: no beside (DF239); 5: no record collections in fork, apply, revert and beside (DF247)
''')
# conditions and next roots by kind, in revert, beside and apply
sub('''			c := TransactionCondition{Generation: m.Generation, Commitment: m.Commitment}
			if m.Kind == "volume" {
				c.Volume = m.ID
			} else {
				c.Tree = m.ID
			}
''','''			c := TransactionCondition{Generation: m.Generation, Commitment: m.Commitment}
			c.name(m)
''',2)
sub('''			cond := TransactionCondition{Generation: m.Generation, Commitment: m.Commitment}
			if m.Kind == "volume" {
				cond.Volume = m.ID
			} else {
				cond.Tree = m.ID
			}
''','''			cond := TransactionCondition{Generation: m.Generation, Commitment: m.Commitment}
			cond.name(&m)
''')
sub('''		r := TransactionRoot{Expect: m.Generation, Commitment: m.Commitment, From: &TransactionFrom{ID: m.ID, Generation: old.Generation, Commitment: old.Commitment}}
		if m.Kind == "volume" {
			r.Volume = m.ID
		} else {
			r.Tree = m.ID
		}
''','''		r := TransactionRoot{Expect: m.Generation, Commitment: m.Commitment, From: &TransactionFrom{ID: m.ID, Generation: old.Generation, Commitment: old.Commitment}}
		if m.Kind == "volume" {
			r.Volume = m.ID
		} else if m.Kind == "records" {
			r.Records = m.ID
		} else {
			r.Tree = m.ID
		}
''')
sub('''			if m.Kind == "volume" {
				r.Volume = newUUIDv7()
			} else {
				r.Tree = newUUIDv7()
			}
			t.Roots = append(t.Roots, r)
''','''			if m.Kind == "volume" {
				r.Volume = newUUIDv7()
			} else if m.Kind == "records" {
				r.Records = newUUIDv7()
				indexes = append(indexes, [2]int{i, k}) // maybe; its source may come later
			} else {
				r.Tree = newUUIDv7()
			}
			t.Roots = append(t.Roots, r)
''')
sub('''	if len(t.Roots) >= rootTxnMax {
		return nil, workspaceErr("more than %d trees and volumes", rootTxnMax-1)
	}
''','''	if len(t.Roots) >= rootTxnMax {
		return nil, workspaceErr("more than %d trees, volumes and record collections", rootTxnMax-1)
	}
	for _, x := range indexes {
		if err := from.forkRecords(s, x[0], made, &t.Roots[x[1]]); err != nil {
			return nil, err
		}
	}
''')
sub('''	at := []int{}            // the same by member; -1: objects
''','''	at := []int{}            // the same by member; -1: objects
	var indexes [][2]int     // members that are collections, and their places
''')
sub('''m.ID, m.Generation, m.Commitment, m.Made = next[k].Tree+next[k].Volume, next''','''m.ID, m.Generation, m.Commitment, m.Made = next[k].Tree+next[k].Volume+next[k].Records, next''')
sub('''		case "tree", "volume":
			var commit [32]byte
			if m.Kind == "tree" {''','''		case "tree", "volume", "records":
			var commit [32]byte
			if m.Kind == "records" {
				commit = got.records(i).commit
			} else if m.Kind == "tree" {''')
# apply
sub('''	from *CaptureMember    // a tree or volume: the generation to take
	mix  *TransactionMerge // a tree: to merge it instead
}''','''	from *CaptureMember    // a tree, volume or collection: the generation to take
	mix  *TransactionMerge // a tree: to merge it instead
	bring *RecordsMergeRequest // a collection: the merge
}''')
sub('''	More      bool            `json:"more,omitempty"`

	more int // conflicts of a tree that are not listed''','''	More      bool            `json:"more,omitempty"`
	// Records are the conflicts of a record collection again: the record, or row, at the base and on both sides.
	Records []RecordConflict `json:"records,omitempty"`

	more int // conflicts of a tree or a collection that are not listed''')
sub('''	// Of a snapshot, keys: taken from the other side, and changed on this side only.''','''	// Of a snapshot, keys, and of a collection, records: taken from the other side, and changed on this side only.''')
sub('''	Take   map[string]string `json:"take,omitempty"`   // member: ours or theirs, where both sides changed the same thing
''','''	Take   map[string]string `json:"take,omitempty"`   // member: ours or theirs, where both sides changed the same thing
	Resolve map[string][]RecordsResolve `json:"resolve,omitempty"` // member, a record collection: what records that both changed shall be
''')
sub('func (s *Store) mergeMember(base, ours, theirs *captureSide, j int, take string) (*mergedMember, error) {','func (s *Store) mergeMember(base, ours, theirs *captureSide, j int, take string, resolve []RecordsResolve, limit int) (*mergedMember, error) {')
sub('''	was, now, next := base.state(b), ours.state(o), theirs.state(j)
	switch {
''','''	if resolve != nil && m.Kind != "records" {
		return nil, workspaceErr("member %s is no record collection: nothing to resolve by record", m.Name)
	}
	if m.Kind == "records" {
		return x, s.mergeRecords(x, base, ours, theirs, b, o, j, take, resolve, limit)
	}
	was, now, next := base.state(b), ours.state(o), theirs.state(j)
	switch {
''')
sub('x, err := s.mergeMember(base, ours, theirs, j, q.Take[theirs.members[j].Name])','x, err := s.mergeMember(base, ours, theirs, j, q.Take[theirs.members[j].Name], q.Resolve[theirs.members[j].Name], limit)')
sub('''		if m.Kind == "volume" {
			r.Volume = m.ID
		} else {
			r.Tree, r.Merge = m.ID, x.mix
		}
''','''		if m.Kind == "volume" {
			r.Volume = m.ID
		} else if m.Kind == "records" {
			r.Records, r.From, r.Bring = m.ID, nil, x.bring
		} else {
			r.Tree, r.Merge = m.ID, x.mix
		}
''')
sub('''		m.Files, m.Bytes, m.Expected = x.from.Files, x.from.Bytes, nil
	}
''','''		m.Files, m.Bytes, m.Expected = x.from.Files, x.from.Bytes, nil
	}
	if err := ours.followIndexes(s, &t, next); err != nil {
		return nil, err
	}
''')
sub('''			if r := made[k].root; r != nil && r.tree != nil {
				m.Files, m.Bytes = r.tree.Counts.Files, r.tree.Counts.Bytes
			}
''','''			if r := made[k].root; r != nil && r.tree != nil {
				m.Files, m.Bytes = r.tree.Counts.Files, r.tree.Counts.Bytes
			} else if r != nil && r.rec != nil {
				m.Bytes = r.rec.KeyBytes + r.rec.ValueBytes
			}
''')
sub('''		if err == nil || v.Expect != 0 || try == captureRevertTries || !errors.Is(err, errVolumeConflict) && !errors.Is(err, errTransactionCond) {''','''		if err == nil || v.Expect != 0 || try == captureRevertTries || !rootsInUse(err) && !errors.Is(err, errTransactionCond) {''')
sub('''errors.Is(err, errWorkspaceBase) || !errors.Is(err, errVolumeConflict) && !errors.Is(err, errTransactionCond) {''','''errors.Is(err, errWorkspaceBase) || !rootsInUse(err) && !errors.Is(err, errTransactionCond) {''')
sub('''		if k == volumeKind {
			err = s.VolumeDelete(m.ID)
		} else {
			err = s.FileTreeDelete(m.ID)
		}
		if err == nil {
			res.Roots++''','''		if k == volumeKind {
			err = s.VolumeDelete(m.ID)
		} else if k == recordKind {
			err = s.RecordsDelete(m.ID)
		} else {
			err = s.FileTreeDelete(m.ID)
		}
		if err == nil {
			res.Roots++''')
sub('''func (c *TransactionCondition) root() (*rootKind, string) {''','''// name makes the condition one on a member of a capture that is no snapshot.
func (c *TransactionCondition) name(m *CaptureMember) {
	switch m.Kind {
	case "volume":
		c.Volume = m.ID
	case "records":
		c.Records = m.ID
	default:
		c.Tree = m.ID
	}
}

func (c *TransactionCondition) root() (*rootKind, string) {''')
sub('''	case d.Capture < 5 && x.Beside != nil:''','''	case d.Capture < 6 && x.Apply != nil && x.Apply.Resolve != nil:
		return errors.New("the server does not resolve conflicts by record")
	case d.Capture < 5 && x.Beside != nil:''')
open(p,'w').write(cur)
# ---- what still does not take collections says so; what is served below an owner's prefix; indexes of typed collections in the command
cur=open(p).read()
sub('''	now, err := s.captureSideAt(series, c.Generation)
	if err != nil {
		return st, err
	}
	defer now.hold.close()
''','''	if err := captureRecordsMember(c.Members); err != nil {
		return st, err
	}
	now, err := s.captureSideAt(series, c.Generation)
	if err != nil {
		return st, err
	}
	defer now.hold.close()
''')
sub('''// captureRecordsMember is the reason an operation refuses a capture with a record collection among its members: captures name
// a collection's generation, keep it from retention, verify, archive (DF243), compare (DF247) and restore it (as its export file).''','''// captureRecordsMember is the reason an operation refuses a capture with a record collection among its members: what moves captures
// between servers, and a workspace's changes as a file, do not know collections. An archive does (DF243), and so does all that stays in
// the store: compare, keep, go back, fork and apply (DF247).''')
sub('''is a record collection, which a capture names, keeps, verifies, archives, compares and restores, and nothing else yet"''','''is a record collection: move it in an archive (capture archive) or by its export, not by capture send or workspace export"''')
sub('''"POST " + zeros3RecordsPrefix + "import": true,
''','''"POST " + zeros3RecordsPrefix + "import": true,
	"POST " + zeros3RecordsPrefix + "merge": true, "POST " + zeros3RecordsPrefix + "query": true, // DF247
''')
sub('''		if err := s.ownHas(o, "records", x.From.ID, errNoSuchRecords); err != nil {
			return nil, err
		}
''','''		for _, id := range []string{x.From.ID, x.Index} {
			if id == "" || id == "none" {
				continue
			}
			if err := s.ownHas(o, "records", id, errNoSuchRecords); err != nil {
				return nil, err
			}
		}
''')
sub('''	s, f.Desc = strings.CutSuffix(s, ":desc")
	i := strings.LastIndexByte(s, ':')
	if i < 1 {
		return f, fmt.Errorf("%w: a field is PATH:TYPE or PATH:TYPE:desc, not %q", errIndex, s)
	}
''','''	s, f.Desc = strings.CutSuffix(s, ":desc")
	i := strings.LastIndexByte(s, ':')
	if i < 1 { // of a typed collection, whose schema says the type
		if f.Path = s; s == "" || i == 0 {
			err = fmt.Errorf("%w: a field is PATH:TYPE or PATH:TYPE:desc, or of a typed collection NAME or NAME:desc, not %q", errIndex, s)
		}
		return f, err
	}
''')
sub('Source: arg[0], Format: "json", Unique','Source: arg[0], Unique')
open(p,'w').write(cur)

cur=open(p).read()
sub('''		next = p.rsrc.root.as(next)
''','''		next = p.rsrc.root.as(next)
		if _, _, is := idxNoteParse(p.rsrc.root.Note); is && note == "" { // an index is one by its note (section 16zz7)
			next.Note = p.rsrc.root.Note
		}
''')
sub('''	f.Var(&take, "take", "")
	since,''','''	f.Var(&take, "take", "")
	f.Var(&resolve, "resolve", "")
	since,''')
sub('''	var only, take stringsFlag
	f.Var(&only, "member", "")
''','''	var only, take, resolve stringsFlag
	f.Var(&only, "member", "")
''')
sub('''			req := CaptureRequest{Series: of, Apply: &CaptureApply{Of: f.Arg(0), Expect: *expect, Take: takes, DryRun: *plan}}
''','''			req := CaptureRequest{Series: of, Apply: &CaptureApply{Of: f.Arg(0), Expect: *expect, Take: takes, DryRun: *plan}}
			for _, x := range resolve {
				m, file, ok := strings.Cut(x, "=")
				if !ok {
					usage()
				}
				l, err := readResolutions(file)
				if err != nil {
					return nil, err
				}
				if req.Apply.Resolve == nil {
					req.Apply.Resolve = map[string][]RecordsResolve{}
				}
				req.Apply.Resolve[m] = append(req.Apply.Resolve[m], l...)
			}
''')
sub('''			b, err := os.ReadFile(*resolve)
			recordsFail(err)
			for dec := json.NewDecoder(bytes.NewReader(b)); ; {
				var x RecordsResolve
				err := dec.Decode(&x)
				if err == io.EOF {
					break
				}
				recordsFail(err)
				m.Resolve = append(m.Resolve, x)
			}
''','''			var err error
			m.Resolve, err = readResolutions(*resolve)
			recordsFail(err)
''')
open(p,'w').write(cur)
cur=open(p).read()
sub('''  apply [-plan] [-take M=ours|theirs]... [-expect-generation N] W[@N]   into the application it came from, all at once
  update [-plan] [-take M=ours|theirs]... W   bring what changed in the application since into W
  delete W                       its trees, volumes, bucket and captures; what was applied stays
''','''  apply [-plan] [-take M=ours|theirs]... [-resolve M=FILE]... [-expect-generation N] W[@N]   into the application it came from, all at once
  update [-plan] [-take M=ours|theirs]... [-resolve M=FILE]... W   bring what changed in the application since into W
                                 FILE decides records of the collection M that both changed, as records merge -resolve has it
  delete W                       its trees, volumes, collections, bucket and captures; what was applied stays
''')
open(p,'w').write(cur)
cur=open(p).read()
sub('''		recordsFail(d.check())
		body, err = json.Marshal(d)
''','''		body, err = json.Marshal(d) // checked where the source is: a typed one says its fields' types
''')
open(p,'w').write(cur)

cur=open(p).read()
sub('''type volState struct {
''','''type volState struct {
	idxSeq   atomic.Uint64 // changes when another collection is an index than idxKnown has (DF247)
	idxKnown atomic.Pointer[idxKnown]
''')
sub('''	return s.publishRoot(recordKind, r.ID, r.Gen, r.raw, nil)
}''','''	err := s.publishRoot(recordKind, r.ID, r.Gen, r.raw, nil)
	s.idxNamed(r)
	return err
}''')
sub('&bundleRoot{recordKind, next.ID, next.Gen, next.commit, nil, nil, next}, nil)','&bundleRoot{recordKind, next.ID, next.Gen, next.commit, nil, nil, next}, func() { s.idxNamed(next) })')
open(p,'w').write(cur)

cur=open(p).read()
i=cur.index('func (p *rootPart) fillRecords('); j=cur.index('\n}\n',i); f=cur[i:j]
a='''	next.seal()
'''
assert f.count(a)==1,f
f=f.replace(a,'''	if q.Bring != nil { // a merge of typed rows is checked before it has a name, as an import is (section 16zz6)
		if err := s.recAdmit(next); err != nil {
			return err
		}
	}
	next.seal()
''')
cur=cur[:i]+f+cur[j:]
open(p,'w').write(cur)
