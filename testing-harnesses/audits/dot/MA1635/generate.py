from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def replace(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
replace('type assemblePiece struct {\n','var ma1635Experiment atomic.Bool\n\ntype assemblePiece struct {\n scratch multipartReadScratch\n')
replace('\tp.data, p.err = s.casReadH(p.sum, nil, h)', '''	if ma1635Experiment.Load() {
		p.scratch.want = p.n
		p.data, p.err = s.casReadScratch(p.sum, nil, h, &p.scratch)
	} else {
		p.data, p.err = s.casReadH(p.sum, nil, h)
	}''')
replace('''func (s *Store) runPrefix(up *multipartUpload, pf *mpPrefix, next *multipartPart, gen int, state []byte) {
	h := &packHandles{fds: &s.fds}''','''func (s *Store) runPrefix(up *multipartUpload, pf *mpPrefix, next *multipartPart, gen int, state []byte) {
	h := &packHandles{fds: &s.fds}
	var scratch multipartReadScratch''')
a=s.index('func (s *Store) runPrefix(')
b=s.index('\n// holdPrefix',a)
t=s[a:b]
old='\t\t\tdata, err := s.casReadH(digest, nil, h)'
assert t.count(old)==1
t=t.replace(old,'''			var data []byte
			if ma1635Experiment.Load() {
				scratch.want = ref.Length
				data, err = s.casReadScratch(digest, nil, h, &scratch)
			} else {
				data, err = s.casReadH(digest, nil, h)
			}''')
s=s[:a]+t+s[b:]
p.write_text(s)
