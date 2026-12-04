import difflib
from pathlib import Path
import sys

base = Path(sys.argv[1]).read_text()
p = Path(sys.argv[2]); p.mkdir(parents=True,exist_ok=True)

def replace(a,b,c):
    assert a.count(b)==1,b
    return a.replace(b,c)

def scope(a, start, stop, b, c):
    i=a.index(start); j=a.index(stop,i+len(start))
    return a[:i]+replace(a[i:j],b,c)+a[j:]

def put(n,x):
    (p/(n+'.patch')).write_text(''.join(difflib.unified_diff(base.splitlines(keepends=True),x.splitlines(keepends=True),'a/zeros3.go','b/zeros3.go')))

x=base
for start, end in [('func (t *digestTable) put(', '// add records'),('func (t *digestTable) add(', 'func (t *digestTable) grow(')]:
    x=scope(x,start,end,'''	if 2*(len(t.keys)+1) > len(t.slots) {
		t.grow()
	}
''','')
    x=scope(x,start,end,'''		if p == 0 {
			t.keys''','''		if p == 0 {
			// The probe just proved absence. A duplicate must never grow
			// the table simply because its current load is one half.
			if 2*(len(t.keys)+1) > len(t.slots) {
				t.grow()
				h = t.hash(&sum) & t.mask
				for t.slots[h] != 0 {
					h = (h + 1) & t.mask
				}
			}
			t.keys''')
put('digestgrowth',x)

x=scope(base,'func (s *Store) checkChunksParallel(', '// materializeChunkMaps', '''	order := make([]uint32, n)
	for i := range order {
		order[i] = uint32(i)
	}
	if deep && n > 1 {
		type pos''','''	var order []uint32
	if deep && n > 1 {
		order = make([]uint32, n)
		for i := range order {
			order[i] = uint32(i)
		}
		type pos''')
x=scope(x,'func (s *Store) checkChunksParallel(', '// materializeChunkMaps', '''			i := order[k]
			if kind''','''			i := uint32(k)
			if order != nil {
				i = order[k]
			}
			if kind''')
put('naturalorder',x)

x=scope(base,'func (store *Store) gcOffline(', '// 13c.', '''		unreachableChunkPaths = append(unreachableChunkPaths, path)''','''		if apply {
			unreachableChunkPaths = append(unreachableChunkPaths, path)
		}''')
x=scope(x,'func (store *Store) gcOffline(', '// 13c.', '''		unreachableManifestPaths = append(unreachableManifestPaths, path)''','''		if apply {
			unreachableManifestPaths = append(unreachableManifestPaths, path)
		}''')
put('drypaths',x)

x=replace(base,'''	want := func(scope rootScope, bucket, key string, m *reachManifest, refs []chunkRef, direct bool) {
		add := func(sum [32]byte, length int64) {
			tbl.put(sum, length)
			if direct && res.directChunks != nil {
				res.directChunks.put(sum, length)
			}
		}''','''	add := func(sum [32]byte, length int64, direct bool) {
		tbl.put(sum, length)
		if direct && res.directChunks != nil {
			res.directChunks.put(sum, length)
		}
	}
	want := func(scope rootScope, bucket, key string, m *reachManifest, refs []chunkRef, direct bool) {''')
x=replace(x,'add([32]byte(m.sums[i*32:i*32+32]), m.ends[i]-prev)','add([32]byte(m.sums[i*32:i*32+32]), m.ends[i]-prev, direct)')
x=replace(x,'add(d, c.Length)','add(d, c.Length, direct)')
x=replace(x,'''					subject := fmt.Sprintf("multipart:%s/part%d", up.uploadID, p.partNumber)
					valid := p.chunks[:0:0]
					for i, c := range p.chunks {
						if _, herr := decodeHexSHA256(c.SHA256); herr != nil {
							res.addIssue("invalid", subject, fmt.Sprintf("part chunk %d has a malformed sha256: %s", i, c.SHA256))
							continue
						}
						valid = append(valid, c)
					}
					want(scopeMultipart, up.bucket, up.key, nil, valid, true)''','''					// Fold validated digests directly into the live sets. An
					// observer still owns a separate ordered slice, as before.
					valid := p.chunks[:0:0]
					if obs != nil && len(p.chunks) > 0 {
						valid = make([]chunkRef, 0, len(p.chunks))
					}
					var subject string
					for i, c := range p.chunks {
						d, herr := decodeHexSHA256(c.SHA256)
						if herr != nil {
							if subject == "" {
								subject = fmt.Sprintf("multipart:%s/part%d", up.uploadID, p.partNumber)
							}
							res.addIssue("invalid", subject, fmt.Sprintf("part chunk %d has a malformed sha256: %s", i, c.SHA256))
							continue
						}
						add(d, c.Length, true)
						if obs != nil {
							valid = append(valid, c)
						}
					}
					if obs != nil {
						obs(scopeMultipart, up.bucket, up.key, valid)
					}''')
put('partrefs',x)

x=scope(base,'func (s *Store) verifyWholeObjects(', '// 13b.', '''	bad := make([]bool, rr.tbl.len())
	for _, i := range rr.invalidChunks {
		bad[i] = true
	}''','''	var bad []bool
	if len(rr.invalidChunks) != 0 {
		bad = make([]bool, rr.tbl.len())
		for _, i := range rr.invalidChunks {
			bad[i] = true
		}
	}''')
x=scope(x,'func (s *Store) verifyWholeObjects(', '// 13b.', '''			subject := "manifest " + id
			add := func(kind, detail string) {
				found[k] = append(found[k], VerifyIssue{Kind: kind, Subject: subject, Detail: detail})
			}''','''			add := func(kind, detail string) {
				found[k] = append(found[k], VerifyIssue{Kind: kind, Subject: "manifest " + id, Detail: detail})
			}''')
x=scope(x,'func (s *Store) verifyWholeObjects(', '// 13b.', 'idx < 0 || bad[idx]','idx < 0 || bad != nil && bad[idx]')
put('verifyhealthy',x)

x=scope(base,'func (s *Store) reachabilityScanOpts(', '// chunkFailure', '''			subject := "snapshot:" + snap.SnapshotID + ":" + se.Key
			sum, herr := decodeHexSHA256(se.ManifestSHA256)
			if herr != nil {
				issues''','''			sum, herr := decodeHexSHA256(se.ManifestSHA256)
			if herr != nil {
				subject := "snapshot:" + snap.SnapshotID + ":" + se.Key
				issues''')
x=scope(x,'func (s *Store) reachabilityScanOpts(', '// chunkFailure', '''				subject := st.subject()
				var cachedSHA''','''				var cachedSHA''')
x=scope(x,'func (s *Store) reachabilityScanOpts(', '// chunkFailure', '''					for _, iss := range v.issues {
						res.addIssue(iss.Kind, subject, iss.Detail)
					}''','''					if len(v.issues) > 0 {
						subject := st.subject()
						for _, iss := range v.issues {
							res.addIssue(iss.Kind, subject, iss.Detail)
						}
					}''')
x=scope(x,'func (s *Store) reachabilityScanOpts(', '// chunkFailure', '''res.addIssue("corrupt", subject, "manifest file sha256 does not match this root's recorded reference")''','''res.addIssue("corrupt", st.subject(), "manifest file sha256 does not match this root's recorded reference")''')
put('subjects',x)
