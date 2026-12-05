"""Independent xdelta trial-work ablations; selected wire modes must match."""
from pathlib import Path
import sys
src,mode,dst=sys.argv[1:]
s=Path(src).read_text()
def repl(a,b):
 global s
 assert s.count(a)==1,(s.count(a),a)
 s=s.replace(a,b)
if mode in ('flag','combined'):
 repl('''		if ops := xdDemote(f.ops, tgt, f.tpos); demote && ops != nil {
			if p := xdResidProgram(ops, at, size); p != nil {
				if z := xdDeflate(p, 6); len(z) < len(best) {
					mode, best = xdModeResid|xdModeSplit|xdModeShift|xdModeDeflate, z
				}
			}
		}''','''		if demote {
			if ops := xdDemote(f.ops, tgt, f.tpos); ops != nil {
				if p := xdResidProgram(ops, at, size); p != nil {
					if z := xdDeflate(p, 6); len(z) < len(best) {
						mode, best = xdModeResid|xdModeSplit|xdModeShift|xdModeDeflate, z
					}
				}
			}
		}''')
if mode in ('demote','combined'):
 # Avoid materializing the whole candidate unless its exact existing first
 # demotion predicate finds a changed diagonal. Keep the owner/merge logic.
 repl('''func xdDemote(ops []xdOp, tgt []byte, tpos int64) []xdOp {
	var out []xdOp''','''func xdDemote(ops []xdOp, tgt []byte, tpos int64) []xdOp {
	base, diag := -1, int64(0)
	for _, o := range ops {
		if o.base >= 0 {
			d := o.off-o.tpos
			if o.n < xdDemoteBelow && base >= 0 && (o.base != base || d != diag) {
				return xdDemoteCandidate(ops, tgt, tpos)
			}
			base, diag = o.base, d
		}
	}
	return nil
}

func xdDemoteCandidate(ops []xdOp, tgt []byte, tpos int64) []xdOp {
	out := make([]xdOp, 0, len(ops))''')
if mode in ('dict-cap','combined'):
 repl('''		var dict []byte
		for _, s := range segs {
			dict = append(dict, srcs[s.base][s.off:s.off+s.n]...)
		}
		for _, k := range try''','''		nDict := int64(0)
		for _, s := range segs { nDict += s.n }
		dict := make([]byte, 0, nDict)
		for _, s := range segs {
			dict = append(dict, srcs[s.base][s.off:s.off+s.n]...)
		}
		for _, k := range try''')
if mode in ('dict-writer','combined'):
 repl('''		for _, k := range try {
			z := xdDeflateDict(progs[k].prog, dict)
			if len(desc)+len(z) < len(best) {''','''		var out bytes.Buffer
		w, _ := flate.NewWriterDict(&out, 6, dict)
		for j, k := range try {
			if j != 0 {
				out.Reset()
				w.Reset(&out) // same immutable dictionary for this candidate
			}
			_, _ = w.Write(progs[k].prog)
			_ = w.Close()
			z := out.Bytes()
			if len(desc)+len(z) < len(best) {''')
if mode in ('dict-index','combined'):
 # Literal grams are seeded into pos before scanning any base. A gram
 # deleted when common cannot be reintroduced during the base scan.
 repl('common     map[uint64]bool\n','')
 repl('pos: map[uint64][]uint32{}, common: map[uint64]bool{}','pos: map[uint64][]uint32{}')
 repl('if !ok || x.common[g] {','if !ok {')
 repl('x.common[g], x.pos[g] = true, nil','delete(x.pos, g)')
 repl('if ok && p-q <= xdDictMax || x.common[g] || len(x.pos[g]) == 0 {','if ok && p-q <= xdDictMax || len(x.pos[g]) == 0 {')
if mode not in {'flag','demote','dict-cap','dict-writer','dict-index','combined'}: raise ValueError(mode)
Path(dst).write_text(s)
