from pathlib import Path
root=Path('variants')
base=(root/'stock'/'zeros3.go').read_text()

def reader(s):
    before='''	pos := v.start
	var rec []byte
	for _, t := range trip {
		rec = m.encodeOne(rec[:0], v, pos, t)
		back, _, err := m.decodeOne(bytes.NewReader(rec), v, pos)'''
    after='''	pos := v.start
	var rec []byte
	var verify bytes.Reader
	for _, t := range trip {
		rec = m.encodeOne(rec[:0], v, pos, t)
		// The just-written record remains owned and unchanged until its
		// verification returns. The checker itself can be reused per block.
		verify.Reset(rec)
		back, _, err := m.decodeOne(&verify, v, pos)'''
    assert s.count(before)==1
    return s.replace(before,after)
def prefix(s):
    a=s.index('func (m *repZSmatchModel) walk(');z=s.index('func repZSlce(',a)
    t=s[a:z]
    before='''		if repZSlce(v.buf[src-v.base:], cur) >= repZSminMatch && fn(src) {
			return
		}'''
    after='''		prev := v.buf[src-v.base:]
		var eligible bool
		if repZSminMatch == 4 {
			// walk needs only a four-byte predicate; the callback still
			// computes full match length when the selected rank requires it.
			eligible = binary.LittleEndian.Uint32(prev) == binary.LittleEndian.Uint32(cur)
		} else {
			eligible = repZSlce(prev, cur) >= repZSminMatch
		}
		if eligible && fn(src) {
			return
		}'''
    assert t.count(before)==1
    return s[:a]+t.replace(before,after)+s[z:]
for v,s in (('reader',reader(base)),('prefix',prefix(base)),('both',prefix(reader(base)))):
    (root/v/'zeros3.go').write_text(s)
