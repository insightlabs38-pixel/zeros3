from pathlib import Path
import sys,hashlib
raw=Path(sys.argv[1]).read_bytes()
assert hashlib.sha256(raw).hexdigest()=='dbbb6466f0f3463f07f6405c094b06a4f2288d06c7f1b674749e64a89ba4edd2'
s=raw.decode()
def edit(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
edit('''func (s *Store) reachabilityScanOpts(o reachOpts) (reachabilityResult, error) {
	deep, obs := o.deep, o.obs''','''func (s *Store) reachabilityScanOpts(o reachOpts) (reachabilityResult, error) {
	if o.tier632 != nil && (o.obs != nil || o.raw616 != nil || o.dependencies || o.mark != nil || o.memo != nil || o.graph != nil) {
		return reachabilityResult{}, errors.New("tier ordinal scan requires exclusive placement observation")
	}
	deep, obs := o.deep, o.obs''')
edit('\traw616 rootObserver616\n','\traw616 rootObserver616\n\ttier632 *tierOrdinal632\n')
edit('''	tbl := newDigestTable(len(uniq))
	manifestState := make([]uint8, len(uniq))''','''	tbl := newDigestTable(len(uniq))
	if p := o.tier632; p != nil {
		p.table = tbl
	}
	manifestState := make([]uint8, len(uniq))''')
edit('''	want := func(scope rootScope, bucket, key string, m *reachManifest, refs []chunkRef, direct bool) {
		add := func(sum [32]byte, length int64) {''','''	want := func(scope rootScope, bucket, key string, m *reachManifest, refs []chunkRef, direct bool) {
		if p := o.tier632; p != nil {
			p.root(scope, bucket, key, m, refs)
			return
		}
		add := func(sum [32]byte, length int64) {''')
# Keep internal callers that test the old binary or textual observers unchanged.
edit('''	want   map[string]chunkWant
	raw616 map[[32]byte]chunkWant
}''','''	want   map[string]chunkWant
	raw616 map[[32]byte]chunkWant
	ord632 *tierOrdinal632
}

type tierOrdinal632 struct {
	resolver tierResolver
	table *digestTable
	requested []uint8
	legacy map[string]chunkWant
}

func (t *tierTargets) binary632() bool { return t.raw616 != nil || t.ord632 != nil }

func tierWant632(mask uint8) chunkWant {
	return chunkWant{t: tier(bits.TrailingZeros8(mask)), mask: mask}
}

func (p *tierOrdinal632) note(sum [32]byte, length int64, bit uint8) {
	i, _ := p.table.add(sum, length)
	// Preserve put's latest-length behavior even for shared references.
	p.table.lens[i] = length
	if i >= len(p.requested) {
		p.requested = append(p.requested, make([]uint8, i+1-len(p.requested))...)
	}
	p.requested[i] |= bit
}

func (p *tierOrdinal632) root(scope rootScope, bucket, key string, m *reachManifest, refs []chunkRef) {
	bit := uint8(1) << p.resolver.resolve(scope, bucket, key)
	if m != nil {
		prev := int64(0)
		for i, end := range m.ends {
			p.note([32]byte(m.sums[i*32:i*32+32]), end-prev, bit)
			prev = end
		}
		return
	}
	for _, c := range refs {
		if d, ok := hexDigest(c.SHA256); ok {
			p.note(d, c.Length, bit)
			continue
		}
		// A legacy part can still mark liveness but must not retarget
		// the binary record, just like the old two-observer route.
		if d, err := decodeHexSHA256(c.SHA256); err == nil {
			p.table.put(d, c.Length)
		}
		if p.legacy == nil {
			p.legacy = make(map[string]chunkWant)
		}
		p.legacy[c.SHA256] = tierWant632(p.legacy[c.SHA256].mask | bit)
	}
}''')
edit('''	res, err := s.reachabilityScanOpts(reachOpts{raw616: tg.observer616(rs)})
	if err == nil && materialize {''','''	var opts reachOpts
	if tg.ord632 != nil {
		tg.ord632.resolver = rs
		opts.tier632 = tg.ord632
	} else {
		opts.raw616 = tg.observer616(rs)
	}
	res, err := s.reachabilityScanOpts(opts)
	if tg.ord632 != nil {
		tg.want = tg.ord632.legacy
	}
	if err == nil && materialize {''')
edit('''func (tt *tierTargets) of(sum [32]byte) (chunkWant, bool) {
	if tt.raw616 != nil {''','''func (tt *tierTargets) of(sum [32]byte) (chunkWant, bool) {
	if p := tt.ord632; p != nil {
		if p.table != nil {
			i := p.table.find(sum)
			if i >= 0 && i < len(p.requested) && p.requested[i] != 0 {
				return tierWant632(p.requested[i]), true
			}
		}
		return chunkWant{}, false
	}
	if tt.raw616 != nil {''')
edit('''	for sha, w := range tg.raw616 {
		n := int64(0)''','''	if p := tg.ord632; p != nil {
		for i, mask := range p.requested {
			if mask != 0 {
				count(tierWant632(mask), p.table.lens[i])
			}
		}
		return
	}
	for sha, w := range tg.raw616 {
		n := int64(0)''')
assert s.count('tg.raw616 != nil {')==2
s=s.replace('tg.raw616 != nil {','tg.binary632() {')
edit('''	tg := &tierTargets{raw616: map[[32]byte]chunkWant{}}
	rr, err := s.tierPlacementScan618(tg, pol.resolver(), opt.Apply)''','''	tg := &tierTargets{ord632: &tierOrdinal632{}}
	rr, err := s.tierPlacementScan618(tg, pol.resolver(), opt.Apply)''')
Path(sys.argv[2]).write_text(s)
