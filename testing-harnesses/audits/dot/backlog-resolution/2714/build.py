from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
rep('''	expanded bool
}

// eachOwn calls f''','''	expanded bool
	objBinary bool // internal graph verdict: objSHA is 32 immutable digest bytes, not text
}

// objectDigest preserves the legacy string path and direct test/diagnostic
// verdict contract. Internal binary graph verdicts avoid a hex round trip.
func (m *reachManifest) objectDigest() ([32]byte,error) {
	if m.objBinary && len(m.objSHA)==32 {
		var d [32]byte
		copy(d[:],m.objSHA)
		return d,nil
	}
	return decodeHexSHA256(m.objSHA)
}
func (m *reachManifest) objectHex() string {
	if m.objBinary && len(m.objSHA)==32 {
		return hex.EncodeToString([]byte(m.objSHA))
	}
	return m.objSHA
}
func (m *reachManifest) objectMatches(sum [32]byte) bool {
	if m.objBinary && len(m.objSHA)==32 {
		d,_:=m.objectDigest()
		return d==sum
	}
	// Keep the legacy exact text comparison (including case).
	return hex.EncodeToString(sum[:])==m.objSHA
}

// eachOwn calls f''')
rep('''return hex.EncodeToString(r.obj[:]) == v.objSHA && r.size == v.total''','''return v.objectMatches(r.obj) && r.size == v.total''')
# All native uses of the verified object digest in graph/mark/deep paths.
s=s.replace('decodeHexSHA256(v.objSHA)','v.objectDigest()')
# avoid replacing helper's own fallback m.objSHA
s=s.replace('wantSum, herr := decodeHexSHA256(m.objSHA)','wantSum, herr := m.objectDigest()')
s=s.replace('ObjectSHA256: v.objSHA, TotalLength: v.total','ObjectSHA256: v.objectHex(), TotalLength: v.total')
rep('''func (s *Store) analyzeManifest(uuid string, sha [32]byte, h *packHandles, expand bool) *reachManifest {
	m := &reachManifest{expanded: expand}''','''func (s *Store) analyzeManifest(uuid string, sha [32]byte, h *packHandles, expand bool) *reachManifest {
	return s.analyzeManifestMode(uuid,sha,h,expand,false)
}
func (s *Store) analyzeManifestRaw(uuid string, sha [32]byte, h *packHandles, expand bool) *reachManifest {
	return s.analyzeManifestMode(uuid,sha,h,expand,true)
}
func (s *Store) analyzeManifestMode(uuid string, sha [32]byte, h *packHandles, expand, rawObject bool) *reachManifest {
	m := &reachManifest{expanded: expand}''')
rep('''		if obj != nil {
			var h [2 * sha256.Size]byte
			bm.ObjectSHA256 = string(hex.AppendEncode(h[:0], obj))
		}''','''		if obj != nil {
			if rawObject && len(obj)==sha256.Size {
				m.objSHA,m.objBinary=string(obj),true
			} else {
				var h [2 * sha256.Size]byte
				bm.ObjectSHA256 = string(hex.AppendEncode(h[:0], obj))
			}
		}''')
rep('''	m.total, m.objSHA = man.TotalLength, man.ObjectSHA256''','''	m.total=man.TotalLength
	if !m.objBinary { m.objSHA=man.ObjectSHA256 }''')
for a in ['changes[k].v = s.analyzeManifest(', 'jr[k].v = s.analyzeManifest(', 'aud[k].v = s.analyzeManifest(', 'ws[k].v = s.analyzeManifest(']:
 assert s.count(a)==1;s=s.replace(a,a.replace('analyzeManifest','analyzeManifestRaw'))
rep('''				verdicts[i-ub] = s.analyzeManifest(mans.id(i), mans.shas[i], h, expand)''','''				if o.graph!=nil && !o.deep && !o.keepManifests && o.cur==nil {
					verdicts[i-ub] = s.analyzeManifestRaw(mans.id(i), mans.shas[i], h, expand)
				} else {
					verdicts[i-ub] = s.analyzeManifest(mans.id(i), mans.shas[i], h, expand)
				}''')
p.write_text(s)
