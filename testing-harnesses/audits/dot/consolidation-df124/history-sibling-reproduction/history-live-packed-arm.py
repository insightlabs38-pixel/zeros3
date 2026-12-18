from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
def sub(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
sub('fn, "", false)', 'fn, "", nsHistoryRootScan)')
sub('''// scanNamespaceHistory validates each row's framing. The point path retains''','''type nsHistoryScanMode byte

const (
	nsHistoryRootScan nsHistoryScanMode = iota
	nsHistoryVersionPoint
	nsHistoryManifestPoint
)

// scanNamespaceHistory validates each row's framing. The point paths retain''')
sub('''wanted string, point bool) ([]byte, nsHistoryPointMatch, error) {
	var result nsHistoryPointMatch''','''wanted string, mode nsHistoryScanMode) ([]byte, nsHistoryPointMatch, error) {
	point := mode != nsHistoryRootScan
	var result nsHistoryPointMatch''')
sub('''		if flags&nsFlagVersionID != 0 {
			packed = flags&nsFlagIDUUID != 0
			if packed {
				version = r.take(16)
			} else {
				version = r.lenBytes()
			}
		}''','''		if flags&nsFlagVersionID != 0 {
			explicitPacked := flags&nsFlagIDUUID != 0
			var explicit []byte
			if explicitPacked {
				explicit = r.take(16)
			} else {
				explicit = r.lenBytes()
			}
			if mode == nsHistoryVersionPoint {
				packed, version = explicitPacked, explicit
			}
		}''')
sub('nil, id, true)', 'nil, id, nsHistoryVersionPoint)')
i=s.index('func (s *Store) repManifestLive(');j=s.index('// authCommitHook',i); t=s[i:j]
a='''	list, err := s.histFind(bucket, key)
	if err != nil {
		return true
	}
	for _, h := range list {'''
b='''	list, payload, disk, err := s.histSourceCK(nsKey(bucket, key))
	if err != nil {
		return true
	}
	if disk {
		var scratch [36]byte
		_, match, err := scanNamespaceHistory(payload, scratch[:0], s.ns.hist.g.strs, nil, uuid, nsHistoryManifestPoint)
		if err != nil {
			s.ns.fail(err)
			return true // unreadable counts as live
		}
		return match.raw != nil
	}
	for _, h := range list {'''
assert t.count(a)==1
p.write_text(s[:i]+t.replace(a,b)+s[j:])
