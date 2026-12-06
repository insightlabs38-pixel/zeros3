from pathlib import Path
import sys
p=Path(sys.argv[1])
orig=(p/'base/zeros3.go').read_text()
a=orig.index('func repDXDecodeFrom(')
z=orig.index('\n// Port source',a)
func=orig[a:z]
walker='''func repDXwalkAtVisit(f *repDXFile, r io.ReaderAt, o repDXWalkOpts, visit func(repDXSlot) error, metadata bool) (*repDXWalked, error) {
	source := &repDXwalkSource{r: r, size: f.Size, lo: -1}
'''
if walker not in orig: raise ValueError('walker changed')
sourceWalk='''func repDXwalkAtVisit(f *repDXFile, r io.ReaderAt, o repDXWalkOpts, visit func(repDXSlot) error, metadata bool) (*repDXWalked, error) {
	return repDXwalkSourceVisit(f, &repDXwalkSource{r: r, size: f.Size, lo: -1}, o, visit, metadata)
}

// A replay owns the complete reconstructed buffer. Readers outside replay still
// use the ordinary bounded ReaderAt window and retain their exact read contract.
func repDXownedWalkSource(buf []byte) *repDXwalkSource {
	return &repDXwalkSource{size: int64(len(buf)), lo: 0, buf: buf}
}

func repDXwalkSourceVisit(f *repDXFile, source *repDXwalkSource, o repDXWalkOpts, visit func(repDXSlot) error, metadata bool) (*repDXWalked, error) {
'''
idx='''// repDXrestoreScan visits the original ordinals in increasing order. An empty
// mask uses the original scan; a bitmap only indexes already-validated slots.
type repDXrestoreScan struct {
	mask []uint32
	pos int
	bits uint32
}
func (s *repDXrestoreScan) next(limit int) int {
	if s.mask == nil {
		i := s.pos
		s.pos++
		return i
	}
	for s.bits == 0 {
		if s.pos == len(s.mask) {
			return limit
		}
		s.bits = s.mask[s.pos]
		s.pos++
	}
	i := 32*(s.pos-1) + bits.TrailingZeros32(s.bits)
	s.bits &= s.bits - 1
	return i
}
'''
slot='''slots := make([]repDXSlot, 0, slotCount)
	if _, err := repDXwalkAtVisit(f, bytes.NewReader(buf), repDXWalkOpts{Masked: true, Offsets: true, Debug: true}, func(s repDXSlot) error { slots = append(slots, s); return nil }, false); err != nil {'''
slotBits='''slots := make([]repDXSlot, 0, slotCount)
	var masks [repDXnumSpaces][]uint32
	if slotCount >= 4096 {
		stride := (slotCount+31)/32
		all := make([]uint32, stride*(int(repDXnumSpaces)-1))
		for sp := repDXSpString; sp < repDXnumSpaces; sp++ {
			i := (int(sp)-1)*stride
			masks[sp] = all[i:i+stride:i+stride]
		}
	}
	if _, err := repDXwalkAtVisit(f, bytes.NewReader(buf), repDXWalkOpts{Masked: true, Offsets: true, Debug: true}, func(s repDXSlot) error {
		i := len(slots)
		if m := masks[s.Space]; m != nil {
			m[i/32] |= uint32(1) << (i%32)
		}
		slots = append(slots, s)
		return nil
	}, false); err != nil {'''
for name in ['bits','owned','ownedbits']:
 s=func
 extra=''
 if 'bits' in name:
  assert slot in s
  s=s.replace(slot,slotBits)
  for sp in ['repDXSpOffset','sp']:
   import re
   pat=r'for i := range w\.Slots \{(\s+)s := &w\.Slots\[i\](\s+)if s\.Space != '+sp+r' \{'
   m=re.search(pat,s)
   assert m
   s=s[:m.start()]+f'for scan := (repDXrestoreScan{{mask: masks[{sp}]}}); ; {{'+m[1]+'i := scan.next(len(w.Slots))'+m[1]+'if i == len(w.Slots) { break }'+m[1]+'s := &w.Slots[i]'+m[2]+f'if scan.mask == nil && s.Space != {sp} {{'+s[m.end():]
  extra=idx
 if 'owned' in name:
  s=s.replace('repDXWalkAtVisit(f, bytes.NewReader(buf),','repDXwalkSourceVisit(f, repDXownedWalkSource(buf),')
  s=s.replace('func(repDXSlot) error { slotCount++; return nil })','func(repDXSlot) error { slotCount++; return nil }, true)')
  s=s.replace('repDXwalkAtVisit(f, bytes.NewReader(buf),','repDXwalkSourceVisit(f, repDXownedWalkSource(buf),')
  s=s.replace('&repDXwalkSource{r: bytes.NewReader(buf), size: size, lo: -1}', 'repDXownedWalkSource(buf)')
 t=orig[:a]+extra+s+orig[z:]
 if 'owned' in name:
  t=t.replace(walker,sourceWalk)
  needle='params := &repDXwalkSource{r: data.r, size: data.size, lo: -1}'
  assert t.count(needle)==1
  t=t.replace(needle,needle+'''
	if data.r == nil {
		params = repDXownedWalkSource(data.buf)
	}''')
 (p/name/'zeros3.go').write_text(t)
