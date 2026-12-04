package main

import (
	"cmp"
	"crypto/sha256"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

func maintSwapIndexesMA18(st *packState, doomed []packUsage, retired map[[2]string]*retireEnt) []int32 {
	var idx []int32
	if len(doomed) <= 4 || len(st.packs) <= 64 {
		for _, u := range doomed {
			e := retired[[2]string{u.Tier, u.ID}]
			if e == nil {
				continue
			}
			for i, p := range st.packs {
				if p.tier == u.tier && p.id == u.ID && !st.isGone(uint32(i)) {
					idx = append(idx, int32(i))
				}
			}
			e.swapped = true
		}
		return idx
	}
	type identity struct {
		tier tier
		id   string
	}
	want := make(map[identity]struct{}, len(doomed))
	for _, u := range doomed {
		if e := retired[[2]string{u.Tier, u.ID}]; e != nil {
			want[identity{u.tier, u.ID}] = struct{}{}
			e.swapped = true
		}
	}
	if len(want) == 0 {
		return nil
	}
	for i, p := range st.packs {
		if _, ok := want[identity{p.tier, p.id}]; ok && !st.isGone(uint32(i)) {
			idx = append(idx, int32(i))
		}
	}
	return idx
}

func rewriteMA18(packs []packUsage, budget int64, rep *MaintReport) []packUsage {
	if len(packs) < 128 {
		slices.SortStableFunc(packs, func(a, b packUsage) int {
			if n := cmp.Compare(btoi(b.fullyDead()), btoi(a.fullyDead())); n != 0 {
				return n
			}
			ax := float64(a.Reclaimable) / float64(max(1, a.Size))
			bx := float64(b.Reclaimable) / float64(max(1, b.Size))
			if n := cmp.Compare(bx, ax); n != 0 {
				return n
			}
			return cmp.Compare(b.Reclaimable, a.Reclaimable)
		})
	} else {
		type row struct {
			at      int
			dead    bool
			density float64
			reclaim int64
		}
		order := make([]row, len(packs))
		for i, p := range packs {
			order[i] = row{i, p.fullyDead(), float64(p.Reclaimable) / float64(max(1, p.Size)), p.Reclaimable}
		}
		slices.SortFunc(order, func(a, b row) int {
			return cmp.Or(cmp.Compare(btoi(b.dead), btoi(a.dead)), cmp.Compare(b.density, a.density), cmp.Compare(b.reclaim, a.reclaim), cmp.Compare(a.at, b.at))
		})
		for i := range order {
			if order[i].at == i {
				continue
			}
			save := packs[i]
			for j := i; ; {
				k := order[j].at
				order[j].at = j
				if k == i {
					packs[j] = save
					break
				}
				packs[j] = packs[k]
				j = k
			}
		}
	}
	selected := packs[:0]
	for _, p := range packs {
		if p.fullyDead() {
			rep.DeadSourceBytes += p.Size
		} else {
			if p.Size > budget-rep.RewriteSourceBytes {
				rep.PacksDeferred++
				rep.DeferredSourceBytes += p.Size
				continue
			}
			rep.RewriteSourceBytes += p.Size
		}
		selected = append(selected, p)
	}
	return selected
}

func relayoutKeyMA18(generation uint64, packs []packInfo) [32]byte {
	h := sha256.New()
	var storage [512]byte
	out := strconv.AppendUint(storage[:0], generation, 10)
	for _, p := range packs {
		if len(out)+4+len(p.id) > len(storage) {
			h.Write(out)
			out = storage[:0]
		}
		out = append(out, '/')
		out = strconv.AppendUint(out, uint64(p.tier), 10)
		if len(p.id) > len(storage)-4 {
			h.Write(out)
			h.Write([]byte(p.id))
			out = storage[:0]
		} else {
			out = append(out, p.id...)
		}
	}
	h.Write(out)
	var key [32]byte
	h.Sum(key[:0])
	return key
}

func (q *optSched) takeMA18() (scopes []optScope, whole bool, oldest time.Time, ok bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	now := q.now()
	if q.running || now.Before(q.notBefore) {
		return nil, false, time.Time{}, false
	}
	if q.all != nil && q.all.due(now, q.settle, q.maxDelay) {
		whole, oldest = true, q.all.first
		for _, f := range q.fams {
			if f.first.Before(oldest) {
				oldest = f.first
			}
		}
	} else {
		type kv struct {
			sc optScope
			f  *optFamily
		}
		var small [16]kv
		due := small[:0]
		for sc, f := range q.fams {
			if f.due(now, q.settle, q.maxDelay) {
				due = append(due, kv{sc, f})
			}
		}
		if len(due) == 0 {
			return nil, false, time.Time{}, false
		}
		slices.SortFunc(due, func(a, b kv) int {
			return cmp.Or(a.f.first.Compare(b.f.first), cmp.Compare(a.sc.Bucket, b.sc.Bucket), cmp.Compare(a.sc.Prefix, b.sc.Prefix))
		})
		oldest = due[0].f.first
		scopes = make([]optScope, len(due))
		for i, d := range due {
			scopes[i] = d.sc
		}
	}
	q.running = true
	for _, f := range q.fams {
		f.since, f.sinceBytes = time.Time{}, 0
	}
	if q.all != nil {
		q.all.since, q.all.sinceBytes = time.Time{}, 0
	}
	return scopes, whole, oldest, true
}

func (s *Store) planTierMoveMA18(opt tierMoveOptions) ([]TierMoveItem, error) {
	if opt.From == opt.To {
		return nil, errors.New("tier move: -from and -to must differ")
	}
	ids := opt.IDs
	st := s.packSnap()
	if opt.All {
		ids = nil
		for _, p := range st.packs {
			if p.tier == opt.From && !p.open {
				ids = append(ids, p.id)
			}
		}
	} else if len(ids) == 0 {
		return nil, errors.New("tier move: name packs with -pack, or pass -all to move every pack in the source tier")
	}
	sort.Strings(ids)
	ids = slices.Compact(ids)
	find := func(t tier, id string) *packInfo {
		if from, to := t == opt.From, t == opt.To; !from && !to {
			return nil
		}
		for i := range st.packs {
			if st.packs[i].tier == t && st.packs[i].id == id {
				return &st.packs[i]
			}
		}
		return nil
	}
	if len(ids) > 8 && len(st.packs) >= 128 {
		// Record first occurrence, matching the small path. Resolve the
		// target table only if a requested source is already absent.
		from := make(map[string]int)
		for i, p := range st.packs {
			if p.tier == opt.From {
				if _, ok := from[p.id]; !ok {
					from[p.id] = i
				}
			}
		}
		var to map[string]int
		find = func(t tier, id string) *packInfo {
			positions := from
			if t == opt.To {
				if to == nil {
					to = make(map[string]int)
					for i, p := range st.packs {
						if p.tier == opt.To {
							if _, ok := to[p.id]; !ok {
								to[p.id] = i
							}
						}
					}
				}
				positions = to
			}
			if i, ok := positions[id]; ok {
				return &st.packs[i]
			}
			return nil
		}
	}
	var items []TierMoveItem
	if len(ids) > 8 && len(st.packs) >= 128 {
		items = make([]TierMoveItem, 0, len(ids))
	}
	for _, id := range ids {
		if !isPackFileName(id + packFileSuffix) {
			return nil, fmt.Errorf("tier move: %q is not a pack id", id)
		}
		src := find(opt.From, id)
		if src == nil {
			if dst := find(opt.To, id); dst != nil {
				items = append(items, TierMoveItem{ID: id, Size: dst.size, Records: dst.records, Action: "already-moved"})
				continue
			}
			return nil, fmt.Errorf("tier move: pack %s is not in the %s tier", id, opt.From)
		}
		action := "move"
		if _, err := os.Stat(filepath.Join(tierPackDir(s.root, opt.To), id+packFileSuffix)); err == nil {
			action = "adopt-target"
		}
		items = append(items, TierMoveItem{ID: id, Size: src.size, Records: src.records, Action: action})
	}
	return items, nil
}

func (s *Store) maintUnlinkFilesMA18(ep *maintEpoch, files []doomedFile, rep *MaintReport) error {
	const batch = 256
	dirs := map[string]bool{}
	authTouched := false
	var keyScratch [batch][32]byte
	var shaScratch [batch][32]byte
	for lo := 0; lo < len(files); lo += batch {
		part := files[lo:min(lo+batch, len(files))]
		keys := keyScratch[:len(part)]
		for i, f := range part {
			keys[i] = f.key
		}
		ch := make(chan struct{})
		revived := ep.pins.hold(keys, ch)
		var err error
		grouped := shaScratch[:0]
		for _, f := range part {
			if slices.Contains(revived, f.key) {
				rep.RetainedPinned++
				rep.RetainedPinnedBytes += f.size
				continue
			}
			if f.kind == fileAuthGrouped {
				grouped = append(grouped, f.sha)
				continue
			}
			fireTestHook(hookMaintBeforeFileUnlink)
			if f.kind == fileAuthBody {
				s.auth.pubMu.Lock()
			}
			rerr := os.Remove(f.path)
			if f.kind == fileAuthBody {
				s.auth.pubMu.Unlock()
				authTouched = true
			}
			if rerr != nil && !os.IsNotExist(rerr) {
				err = rerr
				break
			}
			rep.BytesReclaimed += f.size
			switch f.kind {
			case fileRepRoot:
				rep.RepRootsDeleted++
				dirs[filepath.Dir(f.path)] = true
			case fileAuthBody:
				rep.AuthBodiesDeleted++
				dirs[filepath.Dir(f.path)] = true
			case fileChunk:
				rep.ChunksDeleted++
			case fileManifest:
				rep.ManifestsDeleted++
			}
		}
		if err == nil && len(grouped) > 0 {
			err = s.maintRetireGroupedMA18(grouped, rep)
			authTouched = true
		}
		ep.pins.release(keys, ch, true)
		if err != nil {
			return fmt.Errorf("maintenance: removing: %w", err)
		}
	}
	if authTouched {
		s.authInvalidate()
	}
	for _, d := range slices.Sorted(maps.Keys(dirs)) {
		if err := syncDir(d); err != nil {
			return err
		}
	}
	return nil
}

// maintRetireGrouped retires grouped records in file order with one tomb append.
func (s *Store) maintRetireGroupedMA18(shas [][32]byte, rep *MaintReport) error {
	for range shas {
		fireTestHook(hookMaintBeforeFileUnlink)
		rep.AuthBodiesDeleted++
	}
	return s.authRetireMany(shas, true)
}

func (s *Store) remoteCollectDueMA18(now time.Time) bool {
	if s.remoteCollected.IsZero() {
		return true
	}
	if now.Sub(s.remoteCollected) < remoteGrace {
		return false
	}
	if s.remoteRecheck {
		return true
	}
	dir := tierPackDir(s.root, tierCold)
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		if strings.HasSuffix(e.Name(), remoteRetiredSuffix) {
			return true
		}
		if id, ok := strings.CutSuffix(e.Name(), remoteSidecarSuffix); ok && !isRemoteStub(filepath.Join(dir, id+packFileSuffix)) {
			return true
		}
	}
	return false
}

func maintSwapIndexesBase(st *packState, doomed []packUsage, retired map[[2]string]*retireEnt) []int32 {
	var idx []int32

	for _, u := range doomed {
		e := retired[[2]string{u.Tier, u.ID}]
		if e == nil {
			continue // republished meanwhile: the file is a live pack again
		}
		for i, p := range st.packs {
			if p.tier == u.tier && p.id == u.ID && !st.isGone(uint32(i)) {
				idx = append(idx, int32(i))
			}
		}
		e.swapped = true
	}

	return idx
}
func relayoutKeyBase(generation uint64, packs []packInfo) [32]byte {
	h := sha256.New()
	fmt.Fprintf(h, "%d", generation)
	for _, p := range packs {
		fmt.Fprintf(h, "/%d%s", p.tier, p.id)
	}
	key := [32]byte(h.Sum(nil))

	return key
}
