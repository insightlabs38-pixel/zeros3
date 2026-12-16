from pathlib import Path
import sys
a,b,c=map(Path,sys.argv[1:])
s=a.read_text()
def one(p,a,b):
    assert p.count(a)==1,(a,p.count(a))
    return p.replace(a,b)
def part(a,b,edit):
    global s
    i=s.index(a)
    j=s.index(b,i+len(a))
    pre=s[i:j]
    s=s[:i]+edit(pre)+s[j:]
    return pre
old=part('func (o *ncNumcoreObject) ReadRange(', '// ncNumcoreDecodeTokens',lambda p:one(p,
'''for k := range t.W {
			lo := t.Off + int64(k)*wb
			hi := lo + wb
			if hi > prev {
				hi = prev
			}
			if hi <= off || lo >= end {
				continue
			}
			ti, k := ti, k''',
'''// Only intersecting windows become decode jobs; a short final window is clipped below.
		first := max(off-t.Off, 0) / wb
		last := min(int64(len(t.W)), 1+(end-t.Off-1)/wb)
		for k := first; k < last; k++ {
			lo := t.Off + k*wb
			hi := min(lo+wb, prev)
			ti, k := ti, k'''))
s=one(s,'type ncNumcoreTDir struct {\n\tDT       ncNumcoreDType','''const ncNumcorePayloadStride = 64

type ncNumcoreTDir struct {
	DT       ncNumcoreDType
	pRestart int32 // one plus the first entry for this tensor in Object.payloadRestarts; zero for small tensors''')
s=one(s,'type ncNumcoreObject struct {','type ncNumcoreObject struct {\n payloadRestarts []int64 // computed from checked directory lengths; not serialized')
oldDec=part('func (s *ncNumcore_session) decodeWindow(', '// readRef reads',lambda p:one(p,
'''pos := t.pOff
	for i := int64(0); i < k; i++ {''',
'''pos, first := t.pOff, int64(0)
	if group := k / ncNumcorePayloadStride; group > 0 && t.pRestart != 0 {
		pos = o.payloadRestarts[int64(t.pRestart)-1+group-1]
		first = group * ncNumcorePayloadStride
	}
	for i := first; i < k; i++ {'''))
part('func ncNumcoreOpenObject(', 'func (wd *ncNumcoreWDir) valid(',lambda p:one(one(p,
'''t.W = make([]ncNumcoreWDir, nw)
		for k := range t.W {''',
'''t.W = make([]ncNumcoreWDir, nw)
		if nw > ncNumcorePayloadStride {
			// The bounded directory limits this index to well below MaxInt32.
			t.pRestart = int32(len(o.payloadRestarts) + 1)
		}
		for k := range t.W {'''),
'''if d.bad || wd.PLen > int64(dirOff)-pos || !wd.valid(t) {
				return nil, ncNumcoreErrFormat7
			}
			pos += wd.PLen''',
'''if d.bad || wd.PLen > int64(dirOff)-pos || !wd.valid(t) {
				return nil, ncNumcoreErrFormat7
			}
			if k > 0 && k % ncNumcorePayloadStride == 0 {
				o.payloadRestarts = append(o.payloadRestarts, pos)
			}
			pos += wd.PLen'''))
b.write_text(s)
# Old address-walk control for identical byte checks and explicitly normalized allocation/timing.
oldDec=oldDec.replace(' decodeWindow(', ' ma4210StockDecode(')
c.write_text('package main\nimport "context"\n'+oldDec)
