import sys
root=sys.argv[1]
def ed(p,l):
    s=open(root+'/'+p).read()
    for a,b in l:
        assert s.count(a)==1,(p,s.count(a),a[:200]); s=s.replace(a,b)
    open(root+'/'+p,'w').write(s)
ed('zeros3.go',[
('''// both changed otherwise is a conflict; with one, nothing changes and all are listed, unless the caller says which side counts.
// A tree or volume that both sides changed is a conflict as a whole: blocks of a disk image that do not overlap can still
// contradict each other, since only the file system on it knows what belongs together.
''','''// both changed otherwise is a conflict; with one, nothing changes and all are listed, unless the caller says which side counts.
// A tree that both changed is merged as a branch is (section 16za2), file by file, by the lineage that its roots have.
// A volume that both sides changed is a conflict as a whole: blocks of a disk image that do not overlap can still
// contradict each other, since only the file system on it knows what belongs together.
'''),
('''	Path   string `json:"path,omitempty"` // of a snapshot the key below the member's prefix; none: the member as a whole
''','''	Path   string `json:"path,omitempty"` // of a snapshot the key below the member's prefix; none: the member as a whole
	Kind   string `json:"kind,omitempty"` // of a tree: what section 16za2 calls it
'''),
('''	from *CaptureMember    // a tree or volume: the generation to take
}
''','''	from *CaptureMember    // a tree or volume: the generation to take
	mix  *TransactionMerge // a tree: to merge it instead
}

// mergeTree finds out what a merge of member j of theirs into member o of ours would do.
func (s *Store) mergeTree(x *mergedMember, ours, theirs *captureSide, o, j int, take string) error {
	a, b := &ours.members[o], &theirs.members[j]
	r, err := s.ftMergeInto(nil, ours.hold.trees[volKey(a.ID, a.Generation)], theirs.hold.trees[volKey(b.ID, b.Generation)], &TreeMergeRequest{Prefer: take, Plan: true})
	if errors.Is(err, errTreeNoBase) { // of trees that say less about themselves than the series does
		if take == "" {
			x.conflict(MergeConflict{Kind: strings.TrimPrefix(err.Error(), "tree: "), Ours: "changed", Theirs: "changed"})
		} else if take == "theirs" {
			x.Status, x.from = "taken", b
		}
		return nil
	} else if err != nil {
		return err
	}
	how := func(c *TreeConflictOf) string {
		if c == nil {
			return "removed"
		}
		return "changed"
	}
	for i := range r.Conflicts {
		c := &r.Conflicts[i]
		x.conflict(MergeConflict{Path: c.Path, Kind: c.Kind, Ours: how(c.Ours), Theirs: how(c.Theirs)})
	}
	if x.more = r.More; len(r.Conflicts) == 0 && r.Status != "unchanged" {
		x.Status, x.from, x.mix = "merged", b, &TransactionMerge{Prefer: take}
	}
	return nil
}
'''),
('''	More      bool            `json:"more,omitempty"`
}

// MergeConflict is''','''	More      bool            `json:"more,omitempty"`

	more int // conflicts of a tree that are not listed
}

// MergeConflict is'''),
('''	case now == was || take == "theirs":
		x.Status, x.from = "taken", m
''','''	case now == was || take == "theirs" && m.Kind == "volume":
		x.Status, x.from = "taken", m
	case m.Kind == "tree":
		return x, s.mergeTree(x, ours, theirs, o, j, take)
'''),
('''			out.Conflicts += len(x.Conflicts)
''','''			out.Conflicts += len(x.Conflicts) + x.more
'''),
('''			if y := x.MemberMerge; true {
				if len(y.Conflicts) > limit {
					y.Conflicts, y.More = y.Conflicts[:limit], true
				}
''','''			if y := x.MemberMerge; true {
				if y.More = y.more > 0; len(y.Conflicts) > limit {
					y.Conflicts, y.More = y.Conflicts[:limit], true
				}
'''),
('''			r.Tree = m.ID
		}
		next[i] = len(t.Roots)
''','''			r.Tree, r.Merge = m.ID, x.mix
		}
		next[i] = len(t.Roots)
'''),
('''			m.Generation, m.Commitment, m.Made = made[k].Generation, made[k].Commitment, true
		}
		return rec.put()
''','''			m.Generation, m.Commitment, m.Made = made[k].Generation, made[k].Commitment, true
			if r := made[k].root; r != nil && r.tree != nil {
				m.Files, m.Bytes = r.tree.Counts.Files, r.tree.Counts.Bytes
			}
		}
		return rec.put()
'''),
('''	Generation uint64 `json:"generation"`
	Commitment string `json:"commitment"`
}

func (r *TransactionRoot) root()''','''	Generation uint64 `json:"generation"`
	Commitment string `json:"commitment"`

	root *bundleRoot
}

func (r *TransactionRoot) root()'''),
])
ed('zeros3.go',[('''Commitment: hex.EncodeToString(p.next.commit[:])}
		if p.kind == volumeKind {''','''Commitment: hex.EncodeToString(p.next.commit[:]), root: p.next}
		if p.kind == volumeKind {''')])
ed('zeros3_df211_test.go',[
('''	a.edit(home, a.series, "conf", "f01", []byte("ours"))
''','''	a.edit(home, a.series, "conf", "f00", []byte("ours"))
	a.edit(home, a.series, "conf", "f01", []byte("ours"))
'''),
('(MergeConflict{"n", "changed", "changed"}) || r.Members[1].Status != "conflict"','(MergeConflict{Path: "n", Ours: "changed", Theirs: "changed"}) || r.Members[1].Status != "conflict" || r.Members[1].Conflicts[0] != (MergeConflict{"f00", "content", "changed", "changed"})'),
('now["conf|f01"] == ours["conf|f01"] {','now["conf|f01"] != ours["conf|f01"] || r.Capture.Members[1].Bytes == 0 {'),
])
