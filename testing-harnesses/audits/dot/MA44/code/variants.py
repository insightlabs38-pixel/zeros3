"""Separate authority metadata work; retain record bytes and exact read checks."""
from pathlib import Path
import sys
src,mode,dst=sys.argv[1:]
s=Path(src).read_text()
def local(begin,end,fn):
 global s
 a=s.index(begin); b=s.index(end,a)
 s=s[:a]+fn(s[a:b])+s[b:]
def x(p,a,b):
 assert p.count(a)==1,(p.count(a),a)
 return p.replace(a,b)
if mode in ('encode','combined'):
 def encode(p):
  p=x(p,'b := append([]byte(authMagic), authRecVersion, r.Form, r.Depth)','''var rb []byte
	if r.Form == authFormRep {
		if r.Root == nil { return nil, errAuthCorrupt }
		var err error
		rb, err = r.Root.marshal()
		if err != nil { return nil, err }
	}
	width := func(u uint64) int { return max(1, (bits.Len64(u)+6)/7) }
	size := len(authMagic)+3+32+width(uint64(r.Size))+width(r.Gen)+1+len(r.Sketch)*8+1+width(uint64(len(r.Pieces)))+4
	for _, v := range r.Bases { size += 32+width(uint64(v.Size)) }
	for _, v := range r.Pieces { size += 32+width(uint64(v.Len)) }
	if r.Form == authFormRep { size += width(uint64(len(rb)))+len(rb) }
	b := make([]byte, 0, size)
	b = append(b, authMagic...)
	b = append(b, authRecVersion, r.Form, r.Depth)''')
  return x(p,'''	if r.Form == authFormRep {
		if r.Root == nil {
			return nil, errAuthCorrupt
		}
		rb, err := r.Root.marshal()
		if err != nil {
			return nil, err
		}
		b = binary.AppendUvarint(b, uint64(len(rb)))''','''	if r.Form == authFormRep {
		b = binary.AppendUvarint(b, uint64(len(rb)))''')
 local('func (r *authRecord) marshal(', 'func unmarshalAuthRecord(',encode)
if mode in ('decode','combined'):
 def decode(p):
  p=x(p,'for i := 0; i < ns; i++ {','if ns != 0 { r.Sketch = make([]uint64,0,ns) }\n\tfor i := 0; i < ns; i++ {')
  p=x(p,'for i := 0; i < nb; i++ {','if nb != 0 { r.Bases = make([]xdBaseRef,0,nb) }\n\tfor i := 0; i < nb; i++ {')
  p=x(p,'var psum int64','''if np > 128 {
		// Large reservations require seeing each valid piece length first.
		// Do not turn a short or malformed record into eager large allocation.
		q := pos
		for range np {
			if len(body)-q < 33 { return nil, errAuthCorrupt }
			q += 32
			l, w := binary.Uvarint(body[q:])
			if w <= 0 || l < 1 || l > maxPackedChunkBytes { return nil, errAuthCorrupt }
			q += w
		}
	}
	if np != 0 { r.Pieces = make([]authPiece,0,np) }
	var psum int64''')
  return p
 local('func unmarshalAuthRecord(', '// ---- store-level state', decode)
if mode=='decode-bounded':
 def bounded(p):
  return x(p,'var psum int64','''// The body has already proved a lower bound of 33 bytes per piece.
	// Cap speculative reserve to the smaller of the actual count and 1024.
	if np != 0 { r.Pieces = make([]authPiece,0,min(np,1024)) }
	var psum int64''')
 local('func unmarshalAuthRecord(', '// ---- store-level state',bounded)
if mode in ('path','combined'):
 s=x(s,'return filepath.Join(s.authShardDir(sha), hex.EncodeToString(sha[:])+".body")','''var h [69]byte
	hex.Encode(h[:64], sha[:])
	copy(h[64:], ".body")
	return filepath.Join(s.authDir(), string(h[:2]), string(h[:]))''')
if mode in ('same','combined'):
 s=x(s,'func authSameRecord(a, b *authRecord) bool {','''func authSameRecord(a, b *authRecord) bool {
	if a.SHA != b.SHA || a.Size != b.Size || a.Gen != b.Gen || a.Form != b.Form || a.Depth != b.Depth {
		return false
	}''')
if mode in ('dict','combined'):
 def dictionary(p):
  p=x(p,'''	var out []byte
	for _, s := range segs {
		at := len(out)
		out = append(out, make([]byte, s.n)...)
		if n, err := d.bases[s.base].ReadAt(out[at:], s.off); int64(n) != s.n {''','''	var total int64
	for _, s := range segs { total += s.n }
	out := make([]byte,total)
	var at int64
	for _, s := range segs {
		if n, err := d.bases[s.base].ReadAt(out[at:at+s.n], s.off); int64(n) != s.n {''')
  return x(p,'''			return nil, err
		}
	}
	d.c.st.dicts.Add(1)''','''			return nil, err
		}
		at += s.n
	}
	d.c.st.dicts.Add(1)''')
 local('func (d *authDeltaBody) dict(', 'func (d *authDeltaBody) ReadAt(',dictionary)
if mode in ('enum','combined'):
 local('func (s *Store) authFiles(', '// authLegacyFiles lists', lambda p:x(p,'files, err := s.authLegacyFiles()','files, err := s.authLegacyFilesUnsorted()'))
 s=x(s,'func (s *Store) authLegacyFiles() ([][32]byte, error) {','''func (s *Store) authLegacyFiles() ([][32]byte, error) {
	out, err := s.authLegacyFilesUnsorted()
	if err == nil {
		slices.SortFunc(out, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
	}
	return out, err
}

func (s *Store) authLegacyFilesUnsorted() ([][32]byte, error) {''')
 local('func (s *Store) authLegacyFilesUnsorted(', '// ensureAuthFormat',lambda p:x(p,'\tslices.SortFunc(out, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })\n',''))
if mode not in {'encode','decode','decode-bounded','path','same','dict','enum','combined'}: raise ValueError(mode)
Path(dst).write_text(s)
