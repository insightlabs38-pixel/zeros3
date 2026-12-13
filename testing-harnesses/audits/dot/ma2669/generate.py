from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def edit(s,a,b):
    assert s.count(a)==1,(a,s.count(a))
    return s.replace(a,b)
a=s.index('func (p *restorePrepared) commit(')
b=s.index('// restoreNamespaceConfig',a)
m=s[a:b]
m=edit(m,'delivered map[string]bool','delivered *restoreDeliveryWindow')
assert m.count('delivered[d.SHA256]')==2
m=m.replace('delivered[d.SHA256] = true','delivered.add(d.SHA256)')
m=m.replace('delivered[d.SHA256]','delivered.contains(d.SHA256)')
s=s[:a]+m+s[b:]
s=edit(s,'\tdelivered := map[string]bool{}\n\tfor k, st := range steps {','''	delivered := newRestoreDeliveryWindow(min(width, n))
	for k, st := range steps {
		delivered.begin(k)''')
i=s.index('// restoreStep is one entry')
s=s[:i]+'''// restoreDeliveryWindow tracks payload uploaded after the earliest in-flight
// plan could have negotiated. When entry k is committed, k-width finished
// before entry k was launched, so its uploads are already visible to k's
// negotiation. Do not retain the entire snapshot's distinct digests.
type restoreDeliveryWindow struct {
	have map[string]bool
	turn [][]string
	slot int
}

func newRestoreDeliveryWindow(width int) *restoreDeliveryWindow {
	return &restoreDeliveryWindow{have: make(map[string]bool), turn: make([][]string, width)}
}

func (w *restoreDeliveryWindow) begin(k int) {
	w.slot = k % len(w.turn)
	t := w.turn[w.slot]
	for _, sha := range t {
		delete(w.have, sha)
	}
	clear(t)
	w.turn[w.slot] = t[:0]
}

func (w *restoreDeliveryWindow) contains(sha string) bool {
	return w != nil && w.have[sha]
}

func (w *restoreDeliveryWindow) add(sha string) {
	if !w.have[sha] {
		w.have[sha] = true
		w.turn[w.slot] = append(w.turn[w.slot], sha)
	}
}

'''+s[i:]
Path(sys.argv[2]).write_text(s)
