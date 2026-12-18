from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
a='''func (g *nsGen) decodeHistory(payload []byte) ([]*historyVersionEntry, error) {
	r := nsReader{b: payload, strs: g.strs}'''
b='''func (g *nsGen) decodeHistory(payload []byte) ([]*historyVersionEntry, error) {
	return g.decodeHistoryWithSpare(payload, 0)
}

func (g *nsGen) decodeHistoryWithSpare(payload []byte, spare int) ([]*historyVersionEntry, error) {
	r := nsReader{b: payload, strs: g.strs}'''
assert s.count(a)==1
s=s.replace(a,b)
i=s.index('func (g *nsGen) decodeHistoryWithSpare(')
j=s.index('func (r *nsReader) skipRef(',i)
t=s[i:j]; a='out := make([]*historyVersionEntry, 0, n)'
assert t.count(a)==1
s=s[:i]+t.replace(a,'out := make([]*historyVersionEntry, 0, int(n)+spare)')+s[j:]
i=s.index('func (s *Store) histPrepareCK(');j=s.index('// apply installs',i); t=s[i:j]
a='''	var err error
	if !ok {
		if prior, err = s.histFindCK(ck); err != nil {
			return nil, err
		}
	}'''
b='''	if !ok {
		rows, payload, disk, err := s.histSourceCK(ck)
		if err != nil {
			return nil, err
		}
		if disk {
			// One append is already known; reserve it on this private decode.
			rows, err = s.ns.hist.g.decodeHistoryWithSpare(payload, 1)
			if err != nil {
				return nil, s.ns.fail(err)
			}
		}
		prior = rows
	}'''
assert t.count(a)==1
p.write_text(s[:i]+t.replace(a,b)+s[j:])
