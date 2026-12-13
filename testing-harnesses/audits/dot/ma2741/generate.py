from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
x='''func (st *packState) withPackF(info packInfo, entries []packEntry, frozen map[*locIndex]bool) (*packState, error) {
	prefix := st.packIDs
	if packIDAlreadyPresent(st, prefix, info) {
		return st, nil
	}
	// Do not build or refresh on an identity hit: the current snapshot
	// would not retain the new filter anyway.
	if len(st.packs) >= packIDMinPacks && (prefix == nil || len(st.packs)-prefix.rows >= max(packIDMinTail, len(st.packs)/128)) {
		prefix = newPackIDPrefix(st.packs)
	}'''
y='''func (st *packState) withPackF(info packInfo, entries []packEntry, frozen map[*locIndex]bool) (*packState, error) {
	// Keep the helper usable without a Store. Temporary segment IDs do
	// not trigger an in-lock rebuild.
	return st.withPackFHint(info, entries, frozen, st.packIDs, !info.open)
}

func (st *packState) withPackFHint(info packInfo, entries []packEntry, frozen map[*locIndex]bool, prefix *packIDPrefix, rebuild bool) (*packState, error) {
	if packIDAlreadyPresent(st, prefix, info) {
		return st, nil
	}
	if rebuild && packIDPrefixNeedsBuild(st, prefix) {
		prefix = newPackIDPrefix(st.packs)
	}'''
assert s.count(x)==1
s=s.replace(x,y)
x='''// addPack folds one validated pack into the locator by swapping in a new
// snapshot.
func (s *Store) addPack(info packInfo, entries []packEntry) error {
	s.packMu.Lock()
	defer s.packMu.Unlock()
	next, err := s.packSnap().withPackF(info, entries, s.loc.frozen)'''
y='''func packIDPrefixNeedsBuild(st *packState, f *packIDPrefix) bool {
	return len(st.packs) >= packIDMinPacks && (f == nil || len(st.packs)-f.rows >= max(packIDMinTail, len(st.packs)/128))
}

// The old snapshot stays referenced throughout this check. The registry
// publishes immutable descriptors: append may preserve the backing array,
// but a changed descriptor, reorder or reload creates another slice.
func canAdoptPackIDPrefix(base, cur *packState, f *packIDPrefix) bool {
	return f != nil && f.rows > 0 && f.rows == len(base.packs) &&
		len(cur.packs) >= f.rows && &base.packs[0] == &cur.packs[0] &&
		(cur.packIDs == nil || cur.packIDs.rows < f.rows)
}

// addPack folds one validated pack into the locator by swapping in a new
// snapshot. Build a missing or stale negative hint without holding packMu.
func (s *Store) addPack(info packInfo, entries []packEntry) error {
	base := s.packSnap()
	var built *packIDPrefix
	if packIDPrefixNeedsBuild(base, base.packIDs) && s.packIDPreparing.CompareAndSwap(false, true) {
		defer s.packIDPreparing.Store(false)
		if !packIDAlreadyPresent(base, base.packIDs, info) {
			built = newPackIDPrefix(base.packs)
		}
	}
	s.packMu.Lock()
	defer s.packMu.Unlock()
	cur := s.packSnap()
	prefix := cur.packIDs
	if canAdoptPackIDPrefix(base, cur, built) {
		prefix = built
	}
	next, err := cur.withPackFHint(info, entries, s.loc.frozen, prefix, false)'''
assert s.count(x)==1
s=s.replace(x,y)
x='packMu             sync.Mutex'
assert s.count(x)==1
s=s.replace(x,x+'\n\tpackIDPreparing    atomic.Bool // one optional prefix build outside packMu')
Path(sys.argv[2]).write_text(s)
