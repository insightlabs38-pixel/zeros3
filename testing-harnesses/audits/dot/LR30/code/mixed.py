"""Private research hook for a per-compressed-block explicit-unit choice."""
from pathlib import Path
import sys
a,b=sys.argv[1:]
s=Path(a).read_text()
def replace(a,b):
 global s
 assert s.count(a)==1,(s.count(a),a)
 s=s.replace(a,b)
replace('zstdExplicit bool // projection research can admit an explicit seekable decision stream',
'''zstdExplicit bool // projection research can admit an explicit seekable decision stream
	zstdChoose func(frame, block int) bool // nil leaves the ordinary constructor unchanged''')
sig='(man manifestV1, src io.ReaderAt, live func() bool, reserve uint64, seek bool, mem map[[32]byte][]byte, canon *repCanon, zstdExplicit bool)'
replace('func (s *Store) repConstructOpt'+sig+' (*repRoot, int, error) {','''func (s *Store) repConstructOpt'''+sig+''' (*repRoot, int, error) {
	return s.repConstructOptZstd(man, src, live, reserve, seek, mem, canon, zstdExplicit, nil)
}

// repConstructOptZstd is an experiment entry point; no wire or default policy change.
func (s *Store) repConstructOptZstd'''+sig[:-1]+''', choose func(frame, block int) bool) (*repRoot, int, error) {''')
replace('b.zstdExplicit = zstdExplicit','b.zstdExplicit, b.zstdChoose = zstdExplicit, choose')
replace('''	explicit := b.depth == 1 && b.zstdExplicit
	result, err := repZSParse(io.NewSectionReader(src, 0, size), sink, unitWriter, repZSOptions{repZSLimits: repZstdLimits(), NoSeqModel: explicit})''',
'''	explicit := b.depth == 1 && b.zstdExplicit
	var choose func(int, int) bool
	if b.depth == 1 {
		choose = b.zstdChoose
	}
	result, err := repZSParse(io.NewSectionReader(src, 0, size), sink, unitWriter, repZSOptions{repZSLimits: repZstdLimits(), NoSeqModel: explicit, chooseExplicit: choose})''')
replace('if explicit && len(data) >= zsUnitInline {','if (explicit || choose != nil) && len(data) >= zsUnitInline {')
replace('''	if explicit {
		metadata := int64(len(result.Raw) + len(sink.meta) + 20)''','''	if explicit || choose != nil {
		metadata := int64(len(result.Raw) + len(sink.meta) + 20)''')
replace('type repZSOptions struct {','''type repZSOptions struct {
	chooseExplicit func(frame, block int) bool // replace an accepted model unit, never its underlying stream''')
replace('noModel: opt.NoSeqModel, ckEvery:', 'noModel: opt.NoSeqModel, chooseExplicit: opt.chooseExplicit, ckEvery:')
replace('''	noModel bool
	ckEvery int''','''	noModel bool
	chooseExplicit func(frame, block int) bool
	ckEvery int''')
replace('''				unit = p.encodeUnit(&rec, trip, start, blockTotal)
			}''','''				unit = p.encodeUnit(&rec, trip, start, blockTotal)
				// Advance the encoder's model in ordinary order, even if
				// this block stores explicit triples in the existing format.
				if rec.Model && p.chooseExplicit != nil && p.chooseExplicit(fidx, len(f.Blocks)) {
					unit, rec.Model = repZSencodeTriples(trip), false
				}
			}''')
Path(b).write_text(s)
