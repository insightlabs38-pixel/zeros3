#!/usr/bin/env python3
"""Avoid reconstructing validated keys just to count buckets/parse payloads."""
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('// row decodes the row at pos into key')
b=s.index('// restartKey is the full key',a)
old=s[a:b]
v=old[old.index('func (p nsPage) row'):].replace('row(pos int, key []byte) (next int, k, payload []byte, err error)', 'rowParts(pos, prevLen int) (next, sharedLen int, suffix, payload []byte, err error)').replace('return 0, nil, nil, errNSCorrupt','return 0, 0, nil, nil, errNSCorrupt').replace('shared > uint64(len(key))','shared > uint64(prevLen)')
q='''	k = append(key[:shared], b[hdr:hdr+int(unshared)]...)
	end := hdr + int(unshared) + int(plen)
	return pos + end, k, b[hdr+int(unshared) : end], nil'''
r='''	at := hdr + int(unshared)
	end := at + int(plen)
	return pos + end, int(shared), b[hdr:at], b[at:end], nil'''
assert v.count(q)==1
v=v.replace(q,r)
s=s[:a]+'''// rowParts decodes the bounded framing and aliases the suffix and payload.
'''+v+'''// row decodes the row at pos into key (extending key[:shared]) and its payload.
func (p nsPage) row(pos int, key []byte) (next int, k, payload []byte, err error) {
	next, shared, suffix, payload, err := p.rowParts(pos, len(key))
	if err != nil {
		return 0, nil, nil, err
	}
	return next, append(key[:shared], suffix...), payload, nil
}

'''+s[b:]
a=s.index('func nsCheckRows(')
b=s.index('\n// nsPage is a parsed page',a)
s=s[:a]+'''func nsCheckRows(b []byte, hist bool, strs []string, scratch *[]byte, buckets map[string]int) (int, error) {
	p, _ := nsParsePage(b)
	prevLen := 0
	bucket := ""
	n := 0
	for pos := 0; pos < len(p.rows); n++ {
		next, shared, suffix, payload, err := p.rowParts(pos, prevLen)
		if err != nil {
			return n, err
		}
		pos, prevLen = next, shared+len(suffix)
		if hist {
			*scratch, err = historyRoots(payload, *scratch, strs, func([]byte, [32]byte) {})
		} else {
			// A shared prefix beyond the bucket separator already
			// determines the bucket. Otherwise inspect only the suffix
			// needed for the bucket, not the object-key bytes.
			if shared <= len(bucket) {
				j := bytes.IndexByte(suffix, 0)
				if j < 0 {
					return n, errNSCorrupt
				}
				if len(bucket) != shared+j || !bytes.Equal(suffix[:j], []byte(bucket[shared:])) {
					bucket = bucket[:shared] + string(suffix[:j])
				}
			}
			*scratch, _, err = objectRoot(payload, (*scratch)[:0], strs)
			buckets[bucket]++
		}
		if err != nil {
			return n, err
		}
	}
	return n, nil
}
'''+s[b:]
p.write_text(s)
