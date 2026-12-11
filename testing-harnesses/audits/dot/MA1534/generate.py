from pathlib import Path
r=Path(__file__).resolve().parent
p=r/'src'/'zeros3.go'
s=p.read_text()
x='\tobs  rootObserver\n\t// cur, when set'
assert s.count(x)==1
s=s.replace(x,'''	obs  rootObserver
	// borrowed observes a verified root without converting its digests to
	// strings. It must not retain the manifest or refs past this call.
	borrowed func(rootScope, string, string, *reachManifest, []chunkRef)
	// cur, when set''')
a=s.index('func (s *Store) reachabilityScanOpts(')
b=s.index('\tmergeSteps :=',a)
t=s[a:b].replace('deep, obs := o.deep, o.obs','deep, obs := o.deep, o.obs\n\tobserved := obs != nil || o.borrowed != nil')
t=t.replace('if obs != nil { // newest retained version first','if observed { // newest retained version first')
assert t.count('if obs != nil {\n\t\tsort.Slice')==2
t=t.replace('if obs != nil {\n\t\tsort.Slice','if observed {\n\t\tsort.Slice')
x='''			if obs != nil {
				obs(scope, bucket, key, m.chunkRefs())
			}'''
assert t.count(x)==1
t=t.replace(x,x+'''
			if o.borrowed != nil {
				o.borrowed(scope, bucket, key, m, nil)
			}''')
x='''		if obs != nil {
			obs(scope, bucket, key, refs)
		}'''
assert t.count(x)==1
t=t.replace(x,x+'''
		if o.borrowed != nil {
			o.borrowed(scope, bucket, key, nil, refs)
		}''')
s=s[:a]+t+s[b:]
a=s.index('\trr, err := s.computeReachabilityObserved(false, func(scope',s.index('func (s *Store) remoteOffload('))
b=s.index('\tif err != nil {\n\t\treturn rep, err\n\t}\n\tif !rr.OK()',a)
s=s[:a]+'''	rr, err := s.reachabilityScanOpts(reachOpts{borrowed: func(scope rootScope, bucket, key string, m *reachManifest, chunks []chunkRef) {
		root := fmt.Sprint(scope) + "\\x00" + bucket + "\\x00" + key
		own := func(sum [32]byte) {
			loc, ok := st.lookup(sum)
			if !ok || st.packs[loc.pack].tier != tierCold {
				return
			}
			set := owners[loc.pack]
			if set == nil {
				set = map[string]struct{}{}
				owners[loc.pack] = set
			}
			if len(set) <= remoteCohortKeys {
				set[root] = struct{}{}
			}
		}
		if m != nil {
			for i := range m.ends {
				own([32]byte(m.sums[i*32:i*32+32]))
			}
			return
		}
		for _, c := range chunks {
			if sum, err := decodeHexSHA256(c.SHA256); err == nil {
				own(sum)
			}
		}
	}})
'''+s[b:]
b=s.index('// errOffloadShared',a)
t=s[a:b]
assert t.count('s.packUsages(rr.live())')==1
t=t.replace('s.packUsages(rr.live())','s.packUsagesLive(rr.liveSet())')
p.write_text(s[:a]+t+s[b:])
