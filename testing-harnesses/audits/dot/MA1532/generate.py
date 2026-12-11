from pathlib import Path
root=Path(__file__).resolve().parent
code=(root.parent/'ma1529'/'generate.py').read_text()
exec(compile(code,'MA1529/generate.py','exec'),{"__file__":str(root/'generate.py')})
p=root/'src'/'zeros3.go'
s=p.read_text()
x='\tobs  rootObserver\n\t// cur, when set'
assert s.count(x)==1
s=s.replace(x,'''	obs  rootObserver
	// borrowed observes verified root digests from their existing view.
	// It must not retain the manifest or refs beyond the callback.
	borrowed func(rootScope, string, string, *reachManifest, []chunkRef)
	// cur, when set''')
a=s.index('func (s *Store) reachabilityScanOpts(')
b=s.index('\tmergeSteps :=',a)
t=s[a:b]
t=t.replace('deep, obs := o.deep, o.obs','deep, obs := o.deep, o.obs\n\tobserved := obs != nil || o.borrowed != nil')
t=t.replace('if obs != nil { // newest retained version first','if observed { // newest retained version first')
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
a=s.index('var ma1529BinaryUsage bool')
s=s[:a]+'var ma1532Borrowed bool\n\n'+s[a:]
a=s.index('\tobserve := func(scope rootScope, bucket, key string, chunks []chunkRef) {',a)
b=s.index('\tvar rr reachabilityResult',a)
x=s[a:b]
s=s[:b]+'''	bborrow := func(scope rootScope, bucket, key string, m *reachManifest, chunks []chunkRef) {
		if m == nil {
			observe(scope, bucket, key, chunks)
			return
		}
		root := fmt.Sprint(scope) + "\\x00" + bucket + "\\x00" + key
		for row := range m.ends {
			i := row * 32
			loc, ok := st.lookup([32]byte(m.sums[i:i+32]))
			if !ok || st.packs[loc.pack].tier != tierCold {
				continue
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
	}
'''+s[b:]
a=s.index('\tif ma1529BinaryUsage {',b)
s=s[:a]+s[a:].replace('''	if ma1529BinaryUsage {
		rr, err = s.reachabilityScan(false, observe)''','''	if ma1532Borrowed {
		rr, err = s.reachabilityScanOpts(reachOpts{borrowed: bborrow})
	} else if ma1529BinaryUsage {
		rr, err = s.reachabilityScan(false, observe)''',1)
p.write_text(s)
