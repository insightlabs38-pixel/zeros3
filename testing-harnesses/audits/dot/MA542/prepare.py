#!/usr/bin/env python3
"""Prototype caller-owned namespace entry for the hot HEAD serving path."""
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def once(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
once('''func (g *nsGen) decodeObject(payload []byte) (*objectEntry, error) {
	r := nsReader{b: payload, strs: g.strs}
	e := &objectEntry{contentType: r.ref()}
	flags := r.take(1)
	if r.err != nil {
		return nil, r.err
	}
	copy(e.manifestSHA256[:], r.take(sha256.Size))
	e.size = int64(r.uv())
	e.seq = r.uv()
	e.manifestUUID, e.etag = r.identity(flags[0])
	if r.err != nil || len(r.b) != 0 || e.size < 0 {
		return nil, errNSCorrupt
	}
	return e, nil
}''','''func (g *nsGen) decodeObject(payload []byte) (*objectEntry, error) {
	var e objectEntry
	if err := g.decodeObjectInto(payload, &e); err != nil {
		return nil, err
	}
	return &e, nil
}

// decodeObjectInto fills a caller-owned object entry. No page backing escapes.
func (g *nsGen) decodeObjectInto(payload []byte, e *objectEntry) error {
	r := nsReader{b: payload, strs: g.strs}
	e.contentType = r.ref()
	flags := r.take(1)
	if r.err != nil {
		return r.err
	}
	copy(e.manifestSHA256[:], r.take(sha256.Size))
	e.size = int64(r.uv())
	e.seq = r.uv()
	e.manifestUUID, e.etag = r.identity(flags[0])
	if r.err != nil || len(r.b) != 0 || e.size < 0 {
		return errNSCorrupt
	}
	return nil
}''')
once('''func (s *Store) lookupObject(bucket, key string) (*objectEntry, error) {
	ck := nsKey(bucket, key)''','''func (s *Store) lookupObject(bucket, key string) (*objectEntry, error) {
	return s.lookupObjectWithBuffer(bucket, key, nil)
}

// The destination is scratch for the immutable table hit only. An overlay
// hit retains its existing immutable entry, and errors do not expose dst.
func (s *Store) lookupObjectWithBuffer(bucket, key string, dst *objectEntry) (*objectEntry, error) {
	ck := nsKey(bucket, key)''')
once('''	if base != nil {
		var err error
		obj, err = objFromBase(base, ck)
		base.g.release()''','''	if base != nil {
		var err error
		if dst == nil {
			obj, err = objFromBase(base, ck)
		} else {
			var payload []byte
			payload, ok, err = base.get(ck)
			if err == nil && ok {
				err = base.g.decodeObjectInto(payload, dst)
				obj = dst
			}
		}
		base.g.release()''')
a=s.index("func (srv *Server) handleHeadObject(")
b=s.index("\nfunc ",a+1)
h=s[a:b]
f='entry, err := srv.store.lookupObject(bucket, key)'
assert h.count(f)==1
s=s[:a]+h.replace(f,'var slot objectEntry\n\tentry, err := srv.store.lookupObjectWithBuffer(bucket, key, &slot)')+s[b:]
p.write_text(s)
