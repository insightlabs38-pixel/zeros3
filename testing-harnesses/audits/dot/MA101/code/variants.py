from pathlib import Path
import sys
src,dst,*fl=sys.argv[1:]
s=Path(src).read_text()
def replace(a,b,expected=1):
 global s
 assert s.count(a)==expected,(s.count(a),a)
 s=s.replace(a,b)
def within(start,end,fn):
 global s
 l=s.index(start); r=s.index(end,l+len(start));s=s[:l]+fn(s[l:r])+s[r:]
if 'linear' in fl:
 a='type repIXRefSpool struct {'
 b='// Port source: zeros3-z3/idxref/window.go'
 within(a,b,lambda x:x.replace('type repIXRefSpool struct {','''type repIXRefSpool struct {
	// Single-owner spool operations consume this header synchronously.
	header      [14]byte''').replace('var h [14]byte','h := s.header[:]'))
if 'sortscratch' in fl:
 a='func (s *repIXSortedRefSpool) flushRun() error {'
 b='type repIXrunHeap'
 within(a,b,lambda x: x.replace('for _, x := range s.index {\n\t\tvar h [30]byte','var h [30]byte\n\tfor _, x := range s.index {').replace('type repIXrunCursor struct {','type repIXrunCursor struct {\n\theader [30]byte').replace('func (c *repIXrunCursor) next() error {\n\tvar h [30]byte','func (c *repIXrunCursor) next() error {\n\th := c.header[:]'))
if 'typedsort' in fl:
 replace('''	sort.Slice(s.index, func(i, j int) bool {
		a, b := s.index[i], s.index[j]
		return a.pos < b.pos || a.pos == b.pos && (a.fileOff < b.fileOff || a.fileOff == b.fileOff && a.seq < b.seq)
	})''','''	slices.SortFunc(s.index, func(a, b repIXsortRef) int {
		if n := cmp.Compare(a.pos, b.pos); n != 0 { return n }
		if n := cmp.Compare(a.fileOff, b.fileOff); n != 0 { return n }
		return cmp.Compare(a.seq, b.seq)
	})''')
if 'dexout' in fl:
 a='func (oc *repDXstreamOffCoder) put('
 b='func (oc *repDXstreamOffCoder) get('
 within(a,b,lambda x:x.replace('put(kind repDXOffKind, pos int64)','put(dst []byte, kind repDXOffKind, pos int64)').replace('return nil, repDXbad','return dst, repDXbad').replace('AppendUvarint(nil,','AppendUvarint(dst,'))
 replace('''	if _, err := repDXwalkAtVisit(f, r, repDXWalkOpts{Offsets: true, Debug: true}, func(slot repDXSlot) error {
		s := &slot
		pos := int(s.Off) - repDXHeaderSize''','''	// A reference is consumed by the spool before the next visited slot.
	var refScratch [32 + 2*binary.MaxVarintLen64]byte
	if _, err := repDXwalkAtVisit(f, r, repDXWalkOpts{Offsets: true, Debug: true}, func(slot repDXSlot) error {
		s := &slot
		pos := int(s.Off) - repDXHeaderSize''')
 replace('b, err = oc.put(s.Kind, int64(s.Val))','b, err = oc.put(refScratch[:0], s.Kind, int64(s.Val))')
 replace('b, err = pi[s.Space].Put(nil, s.Val)','b, err = pi[s.Space].Put(refScratch[:0], s.Val)')
if 'clrout' in fl:
 a='func repCLEncodeAt('
 b='component := repIXPackComp'
 within(a,b,lambda x:x.replace('emit := func(s *repCLSlot, stream uint8, cls int, b []byte) {','''// Each emitted reference is written to the sorted spool synchronously.
	var refScratch [32 + binary.MaxVarintLen64]byte
	emit := func(s *repCLSlot, stream uint8, cls int, b []byte) {''').replace('c.Put(nil, s, s.Stream >= repCLStG1)','c.Put(refScratch[:0], s, s.Stream >= repCLStG1)').replace('b := binary.AppendUvarint(nil, v)','b := binary.AppendUvarint(refScratch[:0], v)').replace('sel := binary.AppendUvarint(nil,','sel := binary.AppendUvarint(refScratch[:0],').replace('emit(s, repCLStL, repCLClsLayout, binary.AppendUvarint(nil,','emit(s, repCLStL, repCLClsLayout, binary.AppendUvarint(refScratch[:0],'))
Path(dst).write_text(s)
