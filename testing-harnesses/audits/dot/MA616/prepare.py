import hashlib,pathlib,sys
s=pathlib.Path(sys.argv[1]).read_bytes()
assert hashlib.sha256(s).hexdigest()=='9b774d0e1465565e78b5880bcd1f0ec6a31354227e4cb375aaeea4145a72f780'
s=s.decode()
def ch(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
ch('type rootObserver func(scope rootScope, bucket, key string, chunks []chunkRef)','''type rootObserver func(scope rootScope, bucket, key string, chunks []chunkRef)

// rootObserver616 borrows already validated digest rows for a synchronous
// observer only. It does not replace the public reporting/closure path.
type rootObserver616 func(scope rootScope, bucket, key string, m *reachManifest, refs []chunkRef)''')
ch('''	deep bool
	obs  rootObserver
	// cur,''','''	deep   bool
	obs    rootObserver
	raw616 rootObserver616
	// cur,''')
ch('''			if obs != nil {
				obs(scope, bucket, key, m.chunkRefs())
			}
			return''','''			if obs != nil {
				obs(scope, bucket, key, m.chunkRefs())
			}
			if o.raw616 != nil {
				o.raw616(scope, bucket, key, m, nil)
			}
			return''')
ch('''		if obs != nil {
			obs(scope, bucket, key, refs)
		}
	}
	mergeSteps''','''		if obs != nil {
			obs(scope, bucket, key, refs)
		}
		if o.raw616 != nil {
			o.raw616(scope, bucket, key, nil, refs)
		}
	}
	mergeSteps''')
ch('type tierTargets struct{ want map[string]chunkWant }','''type tierTargets struct {
	want   map[string]chunkWant
	raw616 map[[32]byte]chunkWant
}''')
a=s.index('// dest is the tier a carried record')
s=s[:a]+'''// observer616 folds only canonical digest names into the binary policy
// table. The old observer kept noncanonical multipart strings separate:
// preserve their old reporting behavior rather than retargeting a record.
func (tt *tierTargets) observer616(rs tierResolver) rootObserver616 {
	return func(scope rootScope, bucket, key string, m *reachManifest, refs []chunkRef) {
		t := rs.resolve(scope, bucket, key)
		fold := func(w chunkWant, ok bool) chunkWant {
			if !ok {
				w.t = t
			}
			w.t = min(w.t, t)
			w.mask |= 1 << t
			return w
		}
		add := func(sum [32]byte) {
			w, ok := tt.raw616[sum]
			tt.raw616[sum] = fold(w, ok)
		}
		if m != nil {
			for i := range m.ends {
				add([32]byte(m.sums[i*32:i*32+32]))
			}
			return
		}
		for _, c := range refs {
			if sum, ok := hexDigest(c.SHA256); ok {
				add(sum)
			} else {
				if tt.want == nil {
					tt.want = make(map[string]chunkWant)
				}
				w, ok := tt.want[c.SHA256]
				tt.want[c.SHA256] = fold(w, ok)
			}
		}
	}
}

func (s *Store) tierPlacementScan616(tg *tierTargets, rs tierResolver) (reachabilityResult, error) {
	res, err := s.reachabilityScanOpts(reachOpts{raw616: tg.observer616(rs)})
	if err != nil {
		return res, err
	}
	res.materializeChunkMaps()
	return res, nil
}

'''+s[a:]
ch('''func (tt *tierTargets) of(sum [32]byte) (chunkWant, bool) {
	var hx''','''func (tt *tierTargets) of(sum [32]byte) (chunkWant, bool) {
	if tt.raw616 != nil {
		w, ok := tt.raw616[sum]
		return w, ok
	}
	var hx''')
ch('''	for sha, w := range tg.want {
		res.ChunksByTarget[w.t.String()]++
		res.LogicalBytesByTarget[w.t.String()] += rr.ChunkLength[sha]''','''	count := func(w chunkWant, n int64) {
		res.ChunksByTarget[w.t.String()]++
		res.LogicalBytesByTarget[w.t.String()] += n''')
ch('''		if w.mask>>(w.t+1) != 0 {
			res.ChunksPromotedBySharing++
		}
	}
}

// rebalance converges''','''		if w.mask>>(w.t+1) != 0 {
			res.ChunksPromotedBySharing++
		}
	}
	for sha, w := range tg.want {
		count(w, rr.ChunkLength[sha])
	}
	for sha, w := range tg.raw616 {
		n := int64(0)
		if rr.tbl != nil {
			if i := rr.tbl.find(sha); i >= 0 {
				n = rr.tbl.lens[i]
			}
		} else {
			n = rr.ChunkLength[hex.EncodeToString(sha[:])]
		}
		count(w, n)
	}
}

// rebalance converges''')
ch('''	tg := &tierTargets{want: map[string]chunkWant{}}
	rr, err := s.computeReachabilityObserved(false, tg.observer(pol.resolver()))''','''	tg := &tierTargets{raw616: map[[32]byte]chunkWant{}}
	rr, err := s.tierPlacementScan616(tg, pol.resolver())''')
pathlib.Path(sys.argv[2]).write_text(s)
