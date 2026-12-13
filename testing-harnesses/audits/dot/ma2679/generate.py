from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (im *bundleImporter) record(')
b=s.index('func (im *bundleImporter) setPayload',a)
stock=s[a:b]
c=s.index('func (s *Store) importBundle(r io.Reader)')
d=s.index('// commitStagedManifests',c)
stock_import=s[c:d].replace('func (s *Store) importBundle(', 'func (s *Store) ma2679StockImport(').replace('record: im.record,','record: im.ma2679StockRecord,')
Path(sys.argv[3]).write_text('package main\nimport ("fmt";"io";"os";"slices")\n'+stock.replace('func (im *bundleImporter) record(', 'func (im *bundleImporter) ma2679StockRecord(')+stock_import)
def edit(t,a,b):
    assert t.count(a)==1,(a,t.count(a))
    return t.replace(a,b)
m=edit(stock,'''		d := slices.Clone(data)
		if err := im.proofs().submit(func(p *importProofs, h *packHandles) error {
			if _, rerr := s.casReadH''','''		pr := im.proofs()
		d := pr.cloneRepairInput(data)
		if err := pr.submit(func(p *importProofs, h *packHandles) error {
			defer p.releaseRepairInput(d)
			if _, rerr := s.casReadH''')
m=edit(m,'''		}); err != nil {
			return err''','''		}); err != nil {
			pr.releaseRepairInput(d)
			return err''')
s=s[:a]+m+s[b:]
s=edit(s,'type importProofs struct {','''type importProofs struct {
	repairInputs chan []byte // private to one import; bounded warm copies''')
s=edit(s,'const importProofWorkers = 4','''const importProofWorkers = 4

// The bundle reader reuses its record slots. Keep an independent copy
// available for repair, but reuse the proof queue's bounded buffers.
func (p *importProofs) cloneRepairInput(data []byte) []byte {
	if p.repairInputs == nil {
		p.repairInputs = make(chan []byte, importProofWorkers)
	}
	var dst []byte
	select {
	case dst = <-p.repairInputs:
	default:
	}
	if cap(dst) < len(data) {
		dst = make([]byte, len(data))
	}
	dst = dst[:len(data)]
	copy(dst, data)
	return dst
}

func (p *importProofs) releaseRepairInput(data []byte) {
	select {
	case p.repairInputs <- data[:0]:
	default:
	}
}''')
Path(sys.argv[2]).write_text(s)
