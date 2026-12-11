from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def rep(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
rep('\tcur      []byte\n\tscratch  multipartReadScratch\n}', '\tcur      []byte\n}')
rep('''type assemblePiece struct {
	sum  [32]byte''','''type assemblePiece struct {
	// Private until the consumer releases this ring slot.
	scratch multipartReadScratch
	sum  [32]byte''')
rep('func (s *Store) readAssemblePiece(p *assemblePiece, h *packHandles) {','func (s *Store) readAssemblePiece(p *assemblePiece, h *packHandles, scratch *multipartReadScratch) {')
rep('\tp.data, p.err = s.casReadH(p.sum, nil, h)','\tscratch.want = p.n\n\tp.data, p.err = s.casReadScratch(p.sum, nil, h, scratch)')
rep('''func (s *Store) runPrefix(up *multipartUpload, pf *mpPrefix, next *multipartPart, gen int, state []byte) {
	h := &packHandles{fds: &s.fds}''','''func (s *Store) runPrefix(up *multipartUpload, pf *mpPrefix, next *multipartPart, gen int, state []byte) {
	h := &packHandles{fds: &s.fds}
	var scratch multipartReadScratch''')
a=s.index('func (s *Store) runPrefix(');b=s.index('\n// holdPrefix',a)
q=s[a:b]
old='\t\t\tdata, err := s.casReadH(digest, nil, h)'
assert q.count(old)==1
q=q.replace(old,'\t\t\tscratch.want = ref.Length\n\t\t\tdata, err := s.casReadScratch(digest, nil, h, &scratch)')
s=s[:a]+q+s[b:]
rep('\tinline := &packHandles{fds: &s.fds}\n\tdefer inline.close()','\tinline := &packHandles{fds: &s.fds}\n\tdefer inline.close()\n\tvar inlineScratch multipartReadScratch')
rep('s.readAssemblePiece(p, h)','s.readAssemblePiece(p, h, &p.scratch)')
rep('s.readAssemblePiece(p, inline)','s.readAssemblePiece(p, inline, &inlineScratch)')
rep('// Scratch is supplied only by the multipart reader, which consumes a\n// chunk before asking for the next one.', '// Scratch is supplied only by multipart work with a private slot. Its\n// previous payload must be fully consumed before the next read.')
p.write_text(s)
