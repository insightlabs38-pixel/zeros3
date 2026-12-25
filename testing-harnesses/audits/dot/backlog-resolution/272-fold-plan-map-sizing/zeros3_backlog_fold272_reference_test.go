package main

import "fmt"

func (s *Store) planFold272Hint(st *sealState, lo, hi int, hint int) (*foldPlan, error) {
	type newest struct {
		ord     int64
		size    int32
		archive bool
		held    bool // a superseded root of the key stays for its receipt
		receipt uint64
	}
	type upload struct {
		create     int64
		createSize int32
		parts      map[int]newest
	}
	var rows int64
	for _, seg := range st.segs[lo:hi] {
		rows += seg.stat.rows
	}
	plan := &foldPlan{base: st.segs[lo].meta.Start == 0}
	h := newFoldHasher()
	passes := uint64(min(max((rows+foldPassRows-1)/foldPassRows, 1), foldMaxPasses))
	for pass := range passes {
		last := make(map[foldKey]newest, hint)
		prunes := map[foldKey]uint64{} // the newest prune frame naming a version
		uploads := map[string]*upload{}
		var row foldRow
		if err := s.foldScan(st, lo, hi, func(ord int64, rec journalRecord) error {
			if err := h.readFoldRow(rec, &row); err != nil {
				return fmt.Errorf("frame %d: %w", rec.seq, err)
			}
			size := int32(len(rec.payload) + 8)
			if pass == 0 {
				plan.in += int64(size)
				if plan.base && row.prune != nil {
					plan.saved += int64(size)
				}
				if row.upload != "" {
					u := uploads[row.upload]
					if u == nil {
						u = &upload{create: -1, parts: map[int]newest{}}
						uploads[row.upload] = u
					}
					switch rec.recType {
					case recordTypeCreateMultipartUpload:
						u.create, u.createSize = ord, size
					case recordTypeUploadPart:
						if p, ok := u.parts[row.part]; ok {
							plan.drop.set(p.ord)
							plan.saved += int64(p.size)
						}
						u.parts[row.part] = newest{ord: ord, size: size}
					default:
						for _, p := range u.parts {
							plan.drop.set(p.ord)
							plan.saved += int64(p.size)
						}
						if u.create >= 0 {
							plan.drop.set(u.create)
							plan.saved += int64(u.createSize)
							if rec.recType == recordTypeAbortMultipartUpload {
								plan.drop.set(ord)
								plan.saved += int64(size)
							} else {
								plan.ended.set(ord)
							}
						}
						delete(uploads, row.upload)
					}
				}
			}
			if row.prune != nil {
				for _, e := range row.prune.Entries {
					k := h.key([]byte(e.Bucket), []byte(e.Key))
					if k[0]%passes != pass {
						continue
					}
					for _, id := range e.VersionIDs {
						prunes[h.versionText(k, id)] = rec.seq
					}
				}
			}
			if row.sets && row.key[0]%passes == pass {
				old, ok := last[row.key]
				held := old.held
				switch {
				case !ok:
				case old.receipt != 0 && old.receipt != row.before:
					// An append replaced this root, or one that is gone here did: the
					// frame is the only place that still holds the receipt.
					held = true
				default:
					plan.replace.set(old.ord)
					if old.archive {
						plan.saved += int64(old.size) / 2
					} else {
						plan.saved += int64(old.size)
					}
				}
				if held && (rec.recType == recordTypeDeleteObjectRoot || rec.recType == recordTypeDeleteObjectRootV2) {
					plan.hold.set(ord) // without it a replay would leave the held root
				}
				last[row.key] = newest{ord: ord, size: size, archive: row.archive, held: held, receipt: row.receipt}
			}
			return nil
		}); err != nil {
			return nil, err
		}
		if len(prunes) == 0 {
			continue
		}
		if err := s.foldScan(st, lo, hi, func(ord int64, rec journalRecord) error {
			if err := h.readFoldRow(rec, &row); err != nil {
				return fmt.Errorf("frame %d: %w", rec.seq, err)
			}
			if row.archive && prunes[row.version] > rec.seq {
				plan.pruned.set(ord)
				plan.saved += int64(len(rec.payload)) / 2
			}
			return nil
		}); err != nil {
			return nil, err
		}
	}
	return plan, nil
}
