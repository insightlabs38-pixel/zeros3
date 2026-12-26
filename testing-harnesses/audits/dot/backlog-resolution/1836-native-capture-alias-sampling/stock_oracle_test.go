package main

import (
	"fmt"
	"io"
	"iter"
	"slices"
	"strings"
)

func (s *Store) stockCaptureDiff1813(series string, gen uint64, with string, limit int) (*CaptureDiff, error) {
	defer s.beginRead()()
	a, err := s.captureDiffSideAt(series, gen)
	if err != nil {
		return nil, err
	}
	defer a.hold.close()
	var b *captureSide
	if with == captureNow {
		b, err = s.captureSideNow(a.members)
	} else {
		if !strings.Contains(with, "@") {
			with = series + "@" + with
		}
		var id string
		if id, gen, err = captureArg(with); err != nil {
			return nil, capErr("%v", err)
		}
		b, err = s.captureDiffSideAt(id, gen)
	}
	if err != nil {
		return nil, err
	}
	defer b.hold.close()
	return s.stockCaptureCompare1813(a, b, limit)
}

func (s *Store) stockCaptureCompare1813(a, b *captureSide, limit int) (*CaptureDiff, error) {
	d := &CaptureDiff{From: a.name, To: b.name, Equal: true, Members: []CaptureMemberDiff{}}
	needs := map[[32]byte]uint32{}
	need := func(l []bundleChunkDesc) {
		for i := range l {
			needs[l[i].sha] = l[i].length
		}
	}
	at := func(x *captureSide, name string) int {
		return slices.IndexFunc(x.members, func(m CaptureMember) bool { return m.Name == name })
	}
	for i := range a.members {
		m := &a.members[i]
		if at(b, m.Name) < 0 {
			d.Members = append(d.Members, CaptureMemberDiff{Name: m.Name, Kind: m.Kind, Status: "removed", From: a.root(i), Bytes: a.size(i)})
		}
	}
	for j := range b.members {
		m, i := &b.members[j], at(a, b.members[j].Name)
		x := CaptureMemberDiff{Name: m.Name, Kind: m.Kind, Status: "added", To: b.root(j), ToBytes: b.size(j), Open: b.open[j]}
		var was *CaptureMember
		if i >= 0 {
			was = &a.members[i]
			x.From, x.Bytes, x.Status, x.Open = a.root(i), a.size(i), "changed", x.Open || a.open[i]
			if was.Kind != m.Kind || m.Kind == "snapshot" && (was.Bucket != m.Bucket || was.Prefix != m.Prefix) || m.Kind != "snapshot" && was.ID != m.ID {
				was, x.Status = nil, "replaced"
			}
		}
		var err error
		switch m.Kind {
		case "volume":
			now := b.hold.vols[volKey(m.ID, m.Generation)].root
			var old *VolumeRoot
			if was != nil {
				old = a.hold.vols[volKey(m.ID, was.Generation)].root
				if x.Resized = old.Size != now.Size; old.commit == now.commit {
					x.Status = "equal"
					break
				}
				var l []VolumeRange
				if l, _, err = s.VolumeChanges(m.ID, was.Generation, m.Generation, 0, 0); err != nil {
					break
				}
				for _, r := range l {
					x.Differ += r.Len
				}
				if x.Changed = int64(len(l)); len(l) == 0 && !x.Resized {
					x.Status = "equal" // another generation of the same state
				}
				x.Ranges, x.More = l[:min(len(l), limit)], len(l) > limit
			}
			var l []bundleChunkDesc
			l, err = s.volNeeds(now, old)
			need(l)
		case "tree":
			now := b.hold.trees[volKey(m.ID, m.Generation)]
			var old *FileTreeReader
			var root *FileTreeRoot
			if was != nil {
				if old = a.hold.trees[volKey(m.ID, was.Generation)]; slices.Equal(old.root.refs(), now.root.refs()) {
					x.Status = "equal"
					break
				}
				root = old.root
				if err = s.ftCompare(old, now, &x, limit); err != nil {
					break
				}
				if x.Added+x.Removed+x.Changed+x.Renamed == 0 {
					x.Status = "equal"
				}
			}
			var l []bundleChunkDesc
			l, err = s.ftNeeds(now.root, root)
			need(l)
		default:
			var old []snapshotEntryV1
			var ca, cb *snapCatalog
			if was != nil {
				old = a.entries[i]
				if i < len(a.catalogs) {
					ca = a.catalogs[i]
				}
			}
			if j < len(b.catalogs) {
				cb = b.catalogs[j]
			}
			if ca != nil || cb != nil {
				err = s.stockSnapCompareCursors1813(ca, old, cb, b.entries[j], &x, limit, need)
			} else {
				err = s.snapCompare(old, b.entries[j], &x, limit, need)
			}
			if was != nil && x.Added+x.Removed+x.Changed == 0 {
				x.Status = "equal"
			} else if was == nil {
				x.Added, x.Changes, x.More = 0, nil, false
			}
		}
		if err != nil {
			return nil, fmt.Errorf("member %s: %w", m.Name, err)
		}
		if was == nil {
			x.Differ = x.ToBytes
		}
		d.Members = append(d.Members, x)
	}
	for i := range d.Members {
		d.Equal = d.Equal && d.Members[i].Status == "equal"
	}
	if d.Needs = len(needs); !d.Equal {
		for _, n := range needs {
			d.NeedsBytes += int64(n)
		}
	}
	return d, nil
}

func (s *Store) stockSnapCompareCursors1813(a *snapCatalog, old []snapshotEntryV1, b *snapCatalog, now []snapshotEntryV1, x *CaptureMemberDiff, limit int, need func([]bundleChunkDesc)) error {
	var ea, eb error
	seq := func(c *snapCatalog, rows []snapshotEntryV1, e *error) iter.Seq2[string, snapRow] {
		return func(yield func(string, snapRow) bool) {
			if c != nil {
				*e = s.snapRows(c, func(k string, r *snapRow) error {
					if !yield(k, *r) {
						return io.EOF
					}
					return nil
				})
				return
			}
			for _, r := range rows {
				id, ok := nsParseUUID(r.ManifestUUID)
				sum, err := decodeHexSHA256(r.ManifestSHA256)
				if !ok || err != nil {
					*e = errSnapshotCorrupt
					return
				}
				if !yield(r.Key, snapRow{man: id, sha: sum, size: r.Size, etag: r.ETag, ctype: r.ContentType}) {
					return
				}
			}
		}
	}
	an, as := iter.Pull2(seq(a, old, &ea))
	defer as()
	bn, bs := iter.Pull2(seq(b, now, &eb))
	defer bs()
	ak, ar, ao := an()
	bk, br, bo := bn()
	h := &packHandles{}
	defer h.close()
	chunks := func(r snapRow) ([]bundleChunkDesc, string, error) {
		man, e := s.readVerifiedManifestH(string(nsAppendUUID(nil, r.man[:])), r.sha, h, true)
		if e != nil {
			return nil, "", e
		}
		out := make([]bundleChunkDesc, 0, len(man.Chunks))
		for _, c := range man.Chunks {
			sum, e := decodeHexSHA256(c.SHA256)
			if e != nil {
				return nil, "", e
			}
			out = append(out, bundleChunkDesc{sum, uint32(c.Length)})
		}
		return out, man.ObjectSHA256, nil
	}
	have := map[[32]byte]bool{}
	var fresh []bundleChunkDesc
	for ao || bo {
		order := 0
		if !ao {
			order = 1
		} else if !bo {
			order = -1
		} else {
			order = strings.Compare(ak, bk)
		}
		if order == 0 && ar.man == br.man && ar.sha == br.sha {
			ak, ar, ao = an()
			bk, br, bo = bn()
			continue
		}
		var c CaptureChange
		var was, is string
		if order <= 0 {
			l, sum, e := chunks(ar)
			if e != nil {
				return fmt.Errorf("%s: %w", ak, e)
			}
			for _, v := range l {
				have[v.sha] = true
			}
			c, was = CaptureChange{Path: ak, Change: "removed", OldSize: ar.size}, sum
			ak, ar, ao = an()
		}
		if order >= 0 {
			l, sum, e := chunks(br)
			if e != nil {
				return fmt.Errorf("%s: %w", bk, e)
			}
			fresh, is = append(fresh, l...), sum
			c.Path, c.Size = bk, br.size
			if order > 0 {
				c.Change = "added"
			} else if was == is {
				c.Change = "attributes"
			} else {
				c.Change = "content"
			}
			bk, br, bo = bn()
		}
		if c.Change != "attributes" {
			x.Differ += max(c.Size, c.OldSize)
		}
		x.note(c, limit)
	}
	if ea != nil {
		return ea
	}
	if eb != nil {
		return eb
	}
	need(slices.DeleteFunc(fresh, func(c bundleChunkDesc) bool { return have[c.sha] }))
	return nil
}
