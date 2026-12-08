from pathlib import Path
from sys import argv
p = Path(argv[1])
s = p.read_text()
def replace(old, new):
    global s
    assert s.count(old) == 1, old
    s = s.replace(old, new)

replace('''		if part, ok := m.span(i, sum, lo, hi); ok {
			return part, nil
		}
		data, err := m.chunk(i, sum, chunkStart)''','''		part, ok, initial := m.span(i, sum, lo, hi)
		if ok {
			return part, nil
		}
		data, err := m.chunk(i, sum, chunkStart, initial)''')
replace('func (m *manifestReader) chunk(i int, sum [32]byte, chunkStart int64) ([]byte, error) {',
        'func (m *manifestReader) chunk(i int, sum [32]byte, chunkStart int64, initial *packState) ([]byte, error) {')
replace('		if m.planRun(i, sum, chunkStart) {\n			m.prefetchRemote(i)',
        '		if m.planRunInitial(i, sum, chunkStart, initial) {\n			m.prefetchRemote(i)')
a = s.index('// span serves [lo, hi) of chunk i')
b = s.index('// primary is the packed record', a)
section = s[a:b]
start = section.index('func (m *manifestReader) span')
tail = section.index('	if _, ok := m.cc.get')
section = section[:start] + '''// initial preserves the original lookup snapshot when creation of a pack run
// can wait until there is a verified-cache miss.
func (m *manifestReader) span(i int, sum [32]byte, lo, hi int64) (part []byte, ok bool, initial *packState) {
	length := m.m.length(i)
	if lo == 0 && hi == length || m.qh < len(m.q) {
		return nil, false, nil
	}
	var st *packState
	if m.pr != nil {
		st = m.pr.st
	} else {
		st = m.s.packSnap()
		if len(st.packs) == 0 {
			return nil, false, nil
		}
		// Before the final chunk, even a cache hit must keep this pack
		// snapshot available to the next chunk of the same request.
		if m.offset <= m.rng.end {
			m.pr = newPackRunReader(st, m.s.packTrace, &m.s.fds)
		}
	}
	if loc, found := packPrimary(m.s, st, m.bad, sum, length); !found || !st.spanReadable(loc) {
		if m.pr == nil {
			return nil, false, st
		}
		return nil, false, nil
	}
	if m.pr == nil {
		m.pr = newPackRunReader(st, m.s.packTrace, &m.s.fds)
	}
''' + section[tail:].replace('return nil, false', 'return nil, false, nil').replace('return data[lo-at : hi-at], true', 'return data[lo-at : hi-at], true, nil')
s = s[:a] + section + s[b:]
replace('''func (m *manifestReader) planRun(i int, sum [32]byte, chunkStart int64) bool {
	if m.pr == nil {
		st := m.s.packSnap()''','''func (m *manifestReader) planRun(i int, sum [32]byte, chunkStart int64) bool {
	return m.planRunInitial(i, sum, chunkStart, nil)
}

func (m *manifestReader) planRunInitial(i int, sum [32]byte, chunkStart int64, st *packState) bool {
	if m.pr == nil {
		if st == nil {
			st = m.s.packSnap()
		}''')
Path(argv[2]).write_text(s)
