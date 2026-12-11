from pathlib import Path
r=Path(__file__).resolve().parent
p=r/'src'/'zeros3.go'
s=p.read_text()
a=s.index('func (r *remoteStore) getInto(')
b=s.index('// stream reads a whole object',a)
t=s[a:b]
x='''		var got int64
		for i, d := range dst {'''
assert t.count(x)==1
t=t.replace(x,'''		var body io.Reader = resp.Body
		if ma1541Progress != nil && n >= 256<<10 {
			m := &ma1541TransferReader{base: body}
			defer m.flush()
			body = m
		}
		var got int64
		for i, d := range dst {''')
assert t.count('io.ReadFull(resp.Body, into)')==1
t=t.replace('io.ReadFull(resp.Body, into)','io.ReadFull(body, into)')
x='''		r.stats.GetBytes.Add(n)
		got = n'''
assert t.count(x)==1
t=t.replace(x,'''		r.stats.GetBytes.Add(n)
		if ma1541Progress != nil && n < 256<<10 {
			ma1541Progress(n)
		}
		got = n''')
pre='''// Test-only read-progress meter: no control or policy consumes it.
var ma1541Progress func(int64)
type ma1541TransferReader struct {
	base io.Reader
	pending int64
}
func (m *ma1541TransferReader) flush() {
	if m.pending != 0 {
		ma1541Progress(m.pending)
		m.pending = 0
	}
}
func (m *ma1541TransferReader) Read(p []byte) (int, error) {
	n, err := m.base.Read(p)
	m.pending += int64(n)
	if m.pending >= 256<<10 {
		m.flush()
	}
	return n, err
}

'''
p.write_text(s[:a]+pre+t+s[b:])
